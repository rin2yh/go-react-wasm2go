package p14

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p13"
	"unsafe"
)

func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Ci, b, Cj, Ck, f, c, cP, Cl, Cm, Cn, ha, Co, hb, Cp, cQ, hc int32
	var hd, Cq, Cr, Cs, he, Ct, hf, Cu, cR, hg, hh, Cv, Cw, Cx, hi, Cy int32
	var hj, Cz, cS, hk, hl, CA, CB, CC, hm, CD, hn, CE, cT, ho, hp, CF int32
	var CG, CH, CI, CJ, CK, by, bk, CL, hq, bz, bA, hr, CM, CN, cU, CO int32
	var CP, CQ, CR, hs, ht, hu, CS, CT, hv, hw, hx, CU, CV, hy, hz, hA int32
	var CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, hB, C6, cV, hC, hD, C7 int32
	var hE, C8, cW, hF, hG, C9, hH, Da, cX, hI, hJ, Db, hK, Dc, cY, hL int32
	var hM, Dd, hN, De, cZ, hO, hP, Df, hQ, Dg, c0, hR, hS, Dh, hT, Di int32
	var c1, hU, hV, Dj, Dk, Dl, Dm, hW, Dn, c2, hX, hY, Do, hZ, Dp, c3 int32
	var h0, h1, Dq, h2, Dr, c4, h3, h4, Ds, h5, Dt, c5, h6, h7, Du, h8 int32
	var Dv, c6, h9, ia, Dw, ib, Dx, c7, ic, id, Dy, ie, Dz, c8, ig, ih int32
	var DA, DB, ii, ij, ik, c9, bB, DC, DD, DE, i, bC, il, DF, DG, DH int32
	var DI, DJ, im, DK, da, in, io, DL, ip, DM, db, iq, ir, DN, is, DO int32
	var dc, it, iu, DP, iv, DQ, dd, iw, ix, DR, iy, DS, de, iz, iA, DT int32
	var iB, DU, df, iC, iD, DV, DW, DX, DY, iE, iF, iG, dg, iH, iI, DZ int32
	var D0, iJ, D1, D2, iK, iL, D3, D4, iM, D5, D6, iN, iO, D7, D8, D9 int32
	var Ea, dh, Eb, Ec, Ed, Ee, Ef, iP, iQ, iR, Eg, Eh, g, Ei, Ej, aX int32
	var bD, bE, Ek, bl, bF, bG, El, bm, iS, di, Em, En, Eo, Ep, iT, iU int32
	var Eq, iV, dj, bH, bI, Er, Es, iW, iX, Et, iY, dk, bJ, bK, bn, Eu int32
	var Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, iZ, i0, EF, i1, EG, dl int32
	var i2, i3, EH, i4, EI, dm, i5, i6, EJ, i7, EK, dn, i8, i9, EL, ja int32
	var EM, do, jb, jc, EN, jd, EO, dp, je, jf, EP, jg, EQ, dq, jh, ji int32
	var ER, jj, ES, dr, jk, jl, ET, EU, EV, EW, EX, jm, jn, EY, jo, EZ int32
	var ds, jp, jq, E0, jr, E1, dt, js, jt, E2, ju, E3, du, jv, jw, E4 int32
	var jx, E5, dv, jy, jz, E6, jA, E7, dw, jB, jC, E8, jD, E9, dx, jE int32
	var jF, Fa, jG, Fb, dy, jH, jI, Fc, Fd, Fe, Ff, jJ, jK, jL, dz, bL int32
	var Fg, Fh, Fi, j, bM, jM, Fj, Fk, Fl, Fm, Fn, Fo, jN, jO, Fp, jP int32
	var Fq, dA, jQ, jR, Fr, jS, Fs, dB, jT, jU, Ft, jV, Fu, dC, jW, jX int32
	var Fv, jY, Fw, dD, jZ, j0, Fx, j1, Fy, dE, j2, j3, Fz, j4, FA, dF int32
	var j5, j6, FB, j7, j8, FC, FD, j9, ka, kb, FE, FF, kc, kd, ke, dG int32
	var bN, FG, FH, FI, FJ, bo, FK, kf, bO, kg, dH, kh, FL, FM, FN, ki int32
	var kj, dI, bP, FO, FP, FQ, FR, aY, kk, FS, bQ, kl, km, FT, FU, kn int32
	var ko, dJ, bR, FV, FW, FX, FY, aZ, kp, FZ, bS, kq, dK, kr, ks, kt int32
	var dL, bT, F0, F1, F2, bp, bU, ku, F3, kv, F4, F5, F6, kw, kx, dM int32
	var bV, F7, F8, F9, Ga, a0, ky, Gb, bW, kz, kA, Gc, Gd, kB, kC, dN int32
	var bX, Ge, Gf, Gg, Gh, a1, kD, Gi, bY, kE, dO, kF, kG, kH, dP, bZ int32
	var Gj, Gk, Gl, bq, b0, kI, Gm, kJ, kK, kL, k, kM, Gn, Go, b1, Gp int32
	var kN, Gq, Gr, kO, av, kP, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, GF, kQ, kR, kS, dQ, b2, GG, GH, GI, a2, b3, kT, GJ int32
	var GK, GL, GM, GN, GO, GP, GQ, dR, kU, dS, GR, GS, GT, kV, kW, kX int32
	var dT, kY, GU, GV, kZ, dU, k0, GW, GX, GY, dV, k1, GZ, G1, k2, dW int32
	var k3, G2, G3, G4, dX, k4, G5, G6, k5, dY, k6, G7, G8, G9, dZ, Ha int32
	var Hb, Hc, Hd, br, He, Hf, Hg, Hh, Hi, k7, k8, k9, Hj, Hk, h, Hl int32
	var Hm, a3, b4, b5, Hn, b6, d0, Ho, Hp, Hq, Hr, la, lb, Hs, lc, d1 int32
	var b7, b8, Ht, Hu, ld, le, Hv, lf, d2, b9, ca, Hw, Hx, lg, lh, Hy int32
	var li, d3, cb, cc, lj, lk, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI int32
	var HJ, HK, ll, lm, HL, ln, HM, d4, lo, lp, HN, lq, HO, d5, lr, ls int32
	var HP, lt, HQ, d6, lu, lv, HR, lw, HS, d7, lx, ly, HT, lz, HU, d8 int32
	var lA, lB, HV, lC, HW, d9, lD, lE, HX, lF, HY, ea, lG, lH, HZ, H0 int32
	var H1, H2, H3, H4, lI, lJ, H5, lK, H6, eb, lL, lM, H7, lN, H8, ec int32
	var lO, lP, H9, lQ, Ia, ed, lR, lS, Ib, lT, Ic, ee, lU, lV, Id, lW int32
	var Ie, ef, lX, lY, If, lZ, Ig, eg, l4, l5, Ih, l6, Ii, eh, l7, l8 int32
	var Ij, Ik, Il, Im, l9, ma, mb, ei, cd, In, Io, Ip, l, ce, mc, Iq int32
	var Ir, Is, It, Iu, Iv, md, me, Iw, mf, Ix, ej, mg, mh, Iy, mi, Iz int32
	var ek, mj, mk, IA, ml, IB, el, mm, mn, IC, mo, ID, em, mp, mq, IE int32
	var mr, IF, en, ms, mt, IG, mu, IH, eo, mv, mw, II, mx, my, IJ, IK int32
	var IL, IM, IN, IO, IP, IQ, mz, mA, IR, mB, IS, ep, mC, mD, IT, mE int32
	var IU, eq, mF, mG, IV, mH, IW, er, mI, mJ, IX, mK, IY, es, mL, mM int32
	var IZ, mN, I0, et, mO, mP, I1, I2, I3, mQ, mR, I4, mS, I5, eu, mT int32
	var mU, I6, mV, I7, ev, mW, mX, I8, mY, I9, ew, mZ, m0, Ja, m1, Jb int32
	var ex, m2, m3, Jc, m4, Jd, ey, m5, m6, Je, Jf, m7, m8, m9, ez, cf int32
	var Jg, Jh, Ji, aw, a4, na, Jj, Jk, Jl, Jm, nb, nc, Jn, nd, Jo, eA int32
	var ne, nf, Jp, ng, Jq, eB, nh, ni, Jr, nj, Js, eC, nk, nl, Jt, nm int32
	var Ju, eD, nn, no, Jv, np, nq, Jw, Jx, nr, Jy, ns, nt, nu, eE, cg int32
	var Jz, JA, JB, JC, bs, JD, nv, ch, nw, eF, nx, JE, JF, JG, ny, nz int32
	var eG, ci, JH, JI, JJ, JK, a5, nA, JL, cj, nB, nC, JM, JN, nD, nE int32
	var eH, ck, JO, JP, JQ, JR, a6, nF, JS, cl, nG, eI, nH, nI, nJ, eJ int32
	var cm, JT, JU, JV, bt, cn, nK, JW, nL, JX, JY, JZ, nM, nN, eK, co int32
	var J0, J1, J2, J3, a7, nO, J4, cp, nP, nQ, J5, J6, nR, nS, eL, cq int32
	var J7, J8, J9, Ka, a8, nT, Kb, cr, nU, eM, nV, nW, nX, eN, cs, Kc int32
	var Kd, Ke, bu, ct, nY, Kf, nZ, n0, n1, n, Kg, n2, Kh, Ki, cu, Kj int32
	var n3, Kk, Kl, n4, ax, n5, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv int32
	var Kw, Kx, Ky, Kz, KA, n6, n7, n8, eO, cv, KB, KC, KD, a9, cw, n9 int32
	var KE, KF, KG, KH, KI, KJ, KK, KL, cx, eP, KM, KN, KO, oa, ob, oc int32
	var KP, od, oe, KQ, KR, KS, of, og, oh, KT, oi, oj, KU, KV, KW, cy int32
	var ok, ol, KX, om, KY, KZ, K0, K1, K2, K3, K4, K5, K6, K7, eQ, K8 int32
	var K9, La, Lb, Lc, eR, bv, on, Ld, Le, Lf, Lg, Lh, Li, oo, Lj, op int32
	var oq, Lk, Ll, Lm, Ln, Lo, Lp int32
	var d, Lq, Lr, Ls, Lt, or, os, Lu, Lv, ot, ou, ov, ow, ox, oy, eS int64
	var Lw, Lx, Ly, Lz, LA, LB, LC, LD, oz, oA, LE, LF, oB, oC, oD, oE int64
	var oF, oG, eT, LG, LH, LI, LJ, LK, LL, LM, LN, oH, oI, oJ, LO, LP int64
	var oK, oL, oM, oN, oO, eU, LQ, LR, LS, LT, LU, LV, LW, LX, oP, oQ int64
	var LY, LZ, oR, oS, oT, oU, oV, oW, eV, L0, L2, L3, L5, L9, Ma, Mb int64
	var oX, cz, Mc, oY, oZ, Md, Me, Mf, Mg, Mh, o0, Mi, o1, o2, Mj, Mk int64
	var Ml, Mm, o3, o4, Mn, Mo, Mp, Mq, o5, o6, o7, Mr, Ms, Mt, Mu, Mv int64
	var Mw, eW, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, eX, MH, MI, o8 int64
	var MJ, MK, ML, o9, MM, MN, MO, pa, MP, MQ, MR, MS, MT, pb, MU, MV int64
	var MW, pc, MX, MY, MZ, pd, M0, M1, pe, pf, M2, M3, M4, M5, pg, ph int64
	var M6, M7, pi, M8, M9, pj, pk, Na, Nb, Nc, Nd, pl, Ne, pm, Nf, Ng int64
	var Nh, pn, po, pp, pq, pr, eY, Ni, Nj, ps, pt, pu, pv, pw, eZ, Nk int64
	var Nl, px, py, pz, pA, pB, e0, Nm, Nn, pC, pD, pE, pF, pG, e1, No int64
	var Np, pH, pI, pJ, pK, pL, e2, Nq, Nr, pM, pN, pO, pP, pQ, e3, Ns int64
	var Nt, pR, pS, pT, pU, pV, e4, Nu, Nv, Nw, Nx, Ny, Nz, pW, pX, NA int64
	var NB, NC, ND, pY, NE, NF, pZ, NG, NH, p0, p1, p2, p3, p4, e5, NI int64
	var NJ, p5, p6, p7, p8, p9, e6, NK, NL, qa, qb, qc, qd, qe, e7, NM int64
	var NN, qf, qg, qh, qi, qj, e8, NO, NP, qk, ql, qm, qn, qo, e9, NQ int64
	var NR, qp, qq, qr, qs, qt, fa, NS, NT, qu, qv, qw, qx, qy, fb, NU int64
	var NV, NW, NX, NY, NZ, N0, N1, N2, N3, qz, N4, N5, N6, N7, N8, N9 int64
	var Oa, Ob, Oc, Od, Oe, Of, Og, Oh, qA, Oi, Oj, Ok, Ol, Om, On, Oo int64
	var Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, OA, qB, qC, qD, OB int64
	var OC, OD, OE, qE, OF, OG, qF, qG, qH, qI, qJ, fc, OH, OI, qK, qL int64
	var qM, qN, qO, fd, OJ, OK, qP, qQ, qR, qS, qT, fe, OL, OM, qU, qV int64
	var qW, qX, qY, ff, ON, OO, qZ, q0, q1, q2, q3, fg, OP, OQ, q4, q5 int64
	var q6, q7, q8, fh, OR, OS, OT, OU, OV, OW, OX, OY, q9, ra, rb, OZ int64
	var O0, O1, O2, O3, O4, rc, rd, O5, O6, O7, O8, re, rf, O9, Pa, Pb int64
	var Pc, rg, Pd, rh, ri, Pe, Pf, Pg, Ph, rj, rk, Pi, Pj, Pk, Pl, fi int64
	var Pm, rl, Pn, Po, Pp, Pq, Pr, rm, Ps, Pt, Pu, Pv, Pw, rn, Px, ro int64
	var fj, rp, rq, Py, Pz, PA, PB, rr, rs, rt, PC, PD, PE, PF, PG, PH int64
	var PI, PJ, PK, ru, PL, PM, rv, rw, rx, ry, rz, PN, PO, PP, PQ, PR int64
	var PS, PT, PU, PV, PW, PX, PY, rA, rB, PZ, P0, P1, P2, P3, P4, P5 int64
	var P6, P7, P8, P9, Qa, Qb, Qc, rC, rD, Qd, Qe, rE, Qf, Qg, Qh, Qi int64
	var Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, rF, Qw, Qx int64
	var Qy, Qz, QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN int64
	var QO, QP, QQ, QR, QS, rG, QT, rH, QU, QV, rI, rJ, rK, rL, QW, QX int64
	var rM, rN, rO, QY, QZ, Q0, rP, Q1, Q2, rQ, rR, rS, rT, Q3, Q4, rU int64
	var rV, rW, rX, Q5, Q6, Q7, Q8, Q9, Ra, rY, rZ, Rb, Rc, Rd, Re, r0 int64
	var r1, r2, r3, r4, r5, r6, r7, r8, fk, r9, sa, sb, sc, sd, fl, se int64
	var sf, sg, sh, si, fm, sj, sk, sl, sm, sn, fn, so, sp, sq, fo, sr int64
	var ss, st, fp, su, sv, sw, sx, sy, fq, Rf, Rg, Rh, Ri, Rj, Rk, Rl int64
	var Rm, sz, sA, sB, sC, Rn, Ro, sD, sE, sF, Rp, Rq, sG, Rr, Rs, sH int64
	var sI, Rt, Ru, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, fr, sS, sT, sU int64
	var sV, sW, fs, sX, sY, sZ, s0, s1, ft, s2, s3, s4, s5, s6, fu, s7 int64
	var s8, s9, fv, ta, tb, tc, fw, td, te, tf, tg, th, fx, Rv, Rw, Rx int64
	var Ry, Rz, RA, RB, RC, RD, RE, ti, tj, tk, tl, RF, RG, RH, RI, RJ int64
	var RK, tm, tn, RL, RM, RN, RO, to, RP, RQ, RR, RS, RT, RU, RV, RW int64
	var RX, RY, RZ, R0, R1, R2, tp, R3, R4, R5, R6, R7, R8, R9, Sa, Sb int64
	var Sc, Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Sl, fy, fz, tq, tr, ts, tt int64
	var tu, Sm, Sn, So, Sp, Sq, Sr, tv, tw, Ss, St, tx, Su, fA, ty, tz int64
	var tA, tB, tC, tD, tE, tF, fB, tG, tH, tI, tJ, tK, fC, tL, tM, tN int64
	var tO, tP, fD, tQ, tR, tS, fE, tT, tU, tV, fF, tW, tX, tY, tZ, t0 int64
	var fG, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH, SI, t1 int64
	var SJ, SK, t2, SL, SM, SN, SO, SP, SQ, SR, SS, t3, ST, SU, SV, SW int64
	var fH, SX, SY, t4, t5, t6, t7, SZ, S0, S1, S2, t8, S3, S4, S5, S6 int64
	var S7, S8, S9, Ta, Tb, Tc, Td, t9, Te, Tf, Tg, Th, Ti, Tj, Tk, ua int64
	var ub, uc, ud, ue, Tl, Tm, Tn, To, uf, Tp, Tq, Tr, Ts, Tt, Tu, Tv int64
	var Tw, Tx, Ty, Tz, ug, TA, TB, TC, TD, TE, TF, TG, uh, TH, TI, TJ int64
	var TK, TL, TM, ui, TN, TO, TP, TQ, TR, TS, uj, TT, TU, TV, TW, TX int64
	var TY, TZ, T0, uk, T1, T2, T3, T4, T5, T6, T7, T8, ul, T9, Ua, Ub int64
	var Uc, Ud, um, Ue, Uf, un, uo, Ug, Uh, Ui, Uj, Uk, Ul, up, Um, Un int64
	var Uo, uq, Up, Uq, ur, us, ut, uu, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy int64
	var Uz, UA, UB, UC, UD, UE, uv, uw, UF, UG, UH, UI, UJ, UK, UL, UM int64
	var UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX, UY, ux, UZ, U0, U1 int64
	var U2, U3, U4, U5, U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, fI, fJ int64
	var fK, fL, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, fM, fN, fO, fP int64
	var Vq, Vr, Vs, Vt, fQ, uy, uz, uA, cA, Vu, Vv, Vw, uB, Vx, Vy, Vz int64
	var uC, uD, uE, VA, VB, VC, VD, uF, uG, VE, VF, VG, VH, VI, VJ, VK int64
	var uH, uI, VL, VM, VN, VO, uJ, uK, VP, VQ, VR, VS, VT, VU, VV, uL int64
	var uM, VW, VX, VY, VZ, uN, uO, V0, V1, V2, V3, V4, uP, V5, uQ, V6 int64
	var V7, V8, V9, uR, Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, uS, uT, uU, uV int64
	var Wi, Wj, Wk, Wl, uW, uX, uY, uZ, u0, Wm, Wn, Wo, Wp, Wq, Wr, Ws int64
	var Wt, u1, Wu, Wv, u2, u3, u4, u5, u6, Ww, Wx, Wy, Wz, WA, WB, WC int64
	var WD, u7, WE, WF, u8, u9, WG, WH, WI, WJ, va, WK, WL, WM, WN, WO int64
	var bw, WP, WQ, WR, WS, WT, vb, WU, WV, WW, WX, WY, WZ, W0, W1, W2 int64
	var W3, W4, W5, W6, W7, W8, W9, Xa, vc, Xb, Xc, Xd, Xe, Xf, Xg, Xh int64
	var Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, vd, Xs, Xt, Xu, Xv, Xw int64
	var Xx, Xy, Xz, XA, XB, XC, XD, XE, XF, XG, XH, XI, XJ, XK, XL, XM int64
	var XN, XO, fR, XP, XQ, XR, ve, XS, vf, XT, XU, vg, vh, vi, vj, XV int64
	var XW, vk, vl, XX, XY, vm, XZ, X0, vn, vo, X1, X2, X3, X4, X5, X6 int64
	var vp, X7, X8, vq, X9, Ya, vr, vs, Yb, Yc, vt, vu, vv, vw, vx, vy int64
	var vz, vA, fS, vB, vC, vD, vE, vF, fT, vG, vH, vI, vJ, vK, fU, vL int64
	var vM, vN, vO, vP, fV, vQ, vR, vS, fW, vT, vU, vV, fX, vW, vX, vY int64
	var vZ, v0, fY, Yd, Ye, Yf, Yg, Yh, Yi, v1, v2, v3, v4, Yj, Yk, v5 int64
	var v6, Yl, Ym, v7, Yn, Yo, v8, Yp, Yq, v9, wa, Yr, Ys, wb, wc, wd int64
	var we, wf, wg, wh, wi, fZ, wj, wk, wl, wm, wn, f0, wo, wp, wq, wr int64
	var ws, f1, wt, wu, wv, ww, wx, f2, wy, wz, wA, f3, wB, wC, wD, f4 int64
	var wE, wF, wG, wH, wI, f5, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC int64
	var wJ, wK, YD, YE, YF, YG, YH, YI, wL, wM, YJ, YK, wN, YL, YM, YN int64
	var YO, YP, YQ, YR, YS, YT, YU, YV, YW, YX, YY, wO, YZ, Y0, Y1, Y2 int64
	var Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, wP int64
	var wQ, Zi, Zj, wR, wS, wT, Zk, Zl, Zm, Zn, Zo, Zp, wU, wV, Zq, Zr int64
	var wW, Zs, f6, wX, wY, wZ, w0, w1, w2, w3, w4, f7, w5, w6, w7, w8 int64
	var w9, f8, xa, xb, xc, xd, xe, f9, xf, xg, xh, ga, xi, xj, xk, gb int64
	var xl, xm, xn, xo, xp, gc, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC int64
	var ZD, ZE, ZF, ZG, ZH, ZI, xq, ZJ, ZK, xr, xs, xt, xu, ZL, ZM, xv int64
	var xw, xx, ZN, ZO, ZP, xy, ZQ, ZR, xz, xA, xB, xC, ZS, ZT, gd, ZU int64
	var xD, xE, xF, xG, xH, xI, xJ, xK, ge, xL, xM, xN, xO, xP, gf, xQ int64
	var xR, xS, xT, xU, gg, xV, xW, xX, gh, xY, xZ, x0, gi, ZV, ZW, ZX int64
	var ZY, ZZ, Z0, Z1, Z2, x1, x2, x3, x4, Z3, Z4, gj, Z5, x5, x6, x7 int64
	var x8, x9, ya, yb, gk, yc, yd, ye, yf, yg, gl, yh, yi, yj, yk, yl int64
	var gm, ym, yn, yo, gn, yp, yq, yr, gp, Z6, Z7, Z8, Z9, aaa, aab, aac int64
	var aad, aae, aaf, aag, aah, ys, aai, aaj, aak, aal, aam, aan, aao, aap, aaq, aar int64
	var yt, aas, aat, aau, aav, aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG int64
	var aaH, aaI, aaJ, aaK, gq, gr, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD int64
	var yE, gs, yF, yG, yH, yI, yJ, gt, yK, yL, yM, gu, yN, yO, yP, gv int64
	var aaL, aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0 int64
	var aa1, aa2, aa3, aa4, aa5, aa6, yQ, aa7, aa8, aa9, yR, yS, yT, yU, yV, aba int64
	var abb, abc, abd, yW, abe, abf, abg, abh, abi, abj, abk, abl, abm, abn, abo, yX int64
	var abp, abq, abr, abs, abt, abu, abv, yY, yZ, y0, y1, y2, abw, abx, aby, abz int64
	var y3, abA, abB, abC, abD, abE, abF, abG, abH, abI, abJ, abK, y4, abL, abM, abN int64
	var abO, abP, abQ, abR, y5, abS, abT, abU, abV, abW, abX, y6, abY, abZ, ab0, y7 int64
	var ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, y8, ab9, aca, acb, acc, acd, ace, acf int64
	var acg, ach, aci, y9, acj, ack, acl, acm, acn, za, aco, acp, zb, zc, zd, ze int64
	var acq, acr, acs, act, acu, acv, zf, acw, acx, zg, zh, acy, acz, acA, acB, acC int64
	var acD, acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS int64
	var acT, acU, acV, acW, acX, acY, acZ, ac0, ac1, ac2, ac3, zi, ac4, ac5, ac6, ac7 int64
	var ac8, ac9, ada, adb, adc, add, ade, adf, adg, adh, adi, adj, adk, gw, gx, zj int64
	var zk, adl, adm, adn, ado, adp, adq, adr, ads, gy, gz, gA, gB, adt, adu, adv int64
	var adw, adx, ady, adz, adA, ba, gC, gD, zl, cB, adB, adC, adD, zm, cC, adE int64
	var adF, zn, adG, adH, zo, zp, gE, zq, zr, zs, adI, adJ, adK, adL, adM, zt int64
	var adN, adO, zu, zv, gF, zw, zx, zy, adP, adQ, adR, adS, adT, adU, zz, adV int64
	var adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, zA, cD, ad6, ad7, ad8, ad9 int64
	var aea, zB, gG, zC, zD, aeb, aec, aed, aee, cE, aef, aeg, aeh, aei, zE, zF int64
	var zG, zH, zI, zJ, aej, aek, ael, aem, aen, aeo, aep, ay, cF, aeq, aer, aes int64
	var aet, aeu, aev, aew, zK, cG, aex, zL, gH, aey, aez, aeA, zM, aeB, aeC, zN int64
	var zO, zP, aeD, aeE, aeF, aeG, zQ, aeH, zR, zS, aeI, aeJ int64
	var aeK, e, zT, zU, o, p, q, r, aeL, aeM, aeN, aeO, aeP, aeQ, gI, cH float64
	var aeR, cI, gJ, aeS, aeT, aeU, aeV, gK, zV, aeW, aeX, bb, zW, gL, zX, zY float64
	var bc, zZ, gM, z0, bd, z1, gN, z2, z3, z4, z5, z6, z7, aeY, aeZ, az float64
	var ae0, z8, aA, ae1, z9, aB, ae2, Aa, aC, ae3, Ab, aD, ae4, Ac, aE, ae5 float64
	var Ad, aF, ae6, Ae, ae7, ae8, aG, ae9, Af, aH, afa, Ag, aI, afb, Ah, aJ float64
	var afc, Ai, aK, afd, Aj, aL, afe, Ak, aM, aff, Al, afg, afh, afi, afj, aN float64
	var afk, Am, aO, afl, An, aP, afm, Ao, aQ, afn, Ap, aR, afo, Aq, aS, afp float64
	var Ar, afq, afr, afs, be, As, gO, At, Au, Av, Aw, Ax, aft, Ay, Az, AA float64
	var AB, afu, afv, afw, AC, afx, AD, afy, aT, AE, gP, AF, AG, afz, afA, AH float64
	var AI, gQ, gR, gS, gT, AJ, afB, afC, afD, gU, AK, afE, afF, afG, afH, afI float64
	var AL, AM, afJ, afK, afL, AN, AO, afM, afN, AP, AQ, AR, AS, AT, s, t float64
	var N, O, P, Q, R, u, v, S, T, U, V, W, afO, afP, afQ, w float64
	var x, y, X, Y, Z, afR, afS, AU, AV, bf, AW, gV, AX, AY, afT, AZ float64
	var A0, afU, afV, A1, afW, A2, afX, afY, A3, A4, afZ, af0, af1, af2, af3, af4 float64
	var af5, af6, af7, A5, A6, A7, A8, af8, af9, A9, aga, agb, bg, Ba, gW, Bb float64
	var Bc, agc, agd, cJ, Bd, gX, Be, age, gY, agf, cK, Bf, gZ, Bg, agg, g0 float64
	var agh, cL, Bh, g1, Bi, agi, g2, agj, agk, agl, agm, Bj, agn, ago, Bk, agp float64
	var aU, Bl, g3, Bm, Bn, agq, agr, bh, Bo, g4, g5, ags, agt, agu, agv, agw float64
	var Bp, Bq, agx, agy, agz, Br, Bs, agA, agB, agC, Bt, Bu, agD, agE, agF, Bv float64
	var Bw, agG, agH, Bx, By, Bz, BA, BB, BC, BD, BE, BF, z, A, aa, ab float64
	var ac, ad, ae, af, BG, BH, B, C, ag, ah, ai, aj, agI, agJ, agK, D float64
	var E, F, ak, al, am, agL, agM, BI, BJ, BK, BL, BM, BN, G, H, an float64
	var ao, ap, I, J, aq, ar, as, agN, agO, K, L, at, au, agP, agQ, BO float64
	var BP, agR, agS, BQ, agT, agU, BR, BS, agV, agW, agX, agY, agZ, ag0, ag1, ag2 float64
	var BT, BU, BV, BW, BX, ag3, ag4, bi, BY, g6, BZ, B0, ag5, aV, B1, g7 float64
	var B2, B3, cM, B4, ag6, ag7, ag8, bj, B5, g8, B6, B7, ag9, aW, B8, g9 float64
	var B9, Ca, cN, Cb, aha, ahb, ahc, ahd, bx, cO, Cc, Cd, ahe, ahf, Ce, ahg float64
	var ahh, ahi, Cf, ahj, Cg, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, Ch, aht float64
	var ahu, ahv float64
	_ = KX
	Ci = m.G0
	b = Ci - 13408
	m.G0 = b
	if 33030144 <= uint32(b+11328) {
		goto al
	}
	Cj = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(Cj-(b+11328)) < 131073 {
		goto al
	}
	Fn1427(m, b+11328)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
al:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d
	f = *(*int32)(unsafe.Add(a, _consts[132]))
	c = f + l1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	aeK = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aeK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = base.I64_extend_i32_u(cP) & 255
	e = base.F64_convert_i32_u(l1)
	if 1 < uint32((cP+-1)&255) {
		goto fe
	}
	zT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	zU = float64(0)
	if base.F64_gt(zT, zU)|base.F64_lt(zT, zU) == 1 {
		goto am
	}
i:
	Mb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Mb
	aeL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aeL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	oX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	aeM = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aeM
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = cz
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Mc
	Fn2475(m, b+11280, b+7872, b+7856)
	a = m.M
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
	aeN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = aeN
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = uint8(oY)
	if uint32(base.I32_wrap_i64(oY)) < 3 {
		goto ff
	}
	Fn3723(m, l1)
	a = m.M
ff:
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	if CH != 1 {
		goto fg
	}
	aeO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	if base.F64_eq(aeO, float64(0)) != 0 {
		goto j
	}
fg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	oZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = oZ
	Md = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Md != oZ {
		goto fh
	}
	aeP = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(aeP, float64(0)) != 0 {
		goto an
	}
j:
	O1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O1
	afs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = afs
	DX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = uint8(DX)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = 0
	Fn3723(m, l1)
	a = m.M
	O2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if O2 == 1 {
		iE = l3
		goto fi
	}
	O3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = O4
	Fn1523(m, b+13392, b+6576)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	iE = b + 13392
fi:
	be = *(*float64)(unsafe.Add(a, uint32(iE)))
	if base.F64_lt(base.F64_abs(be), float64(9.223372036854776e+18)) == 0 {
		goto fj
	}
	iG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
fk:
	if iG&127 == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4000)))
	Au = *(*float64)(unsafe.Add(a, uint32(c)+3992))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Au
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = Au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(dg)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = uint8(dg)
	if uint32(dg) < 3 {
		goto fl
	}
	Fn3723(m, l1)
	a = m.M
fl:
	Av = *(*float64)(unsafe.Add(a, uint32(c)+3960))
	rc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3968)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Av
	iH = c + 3968
	iI = c + 3960
	rd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rd
	if rc != rd {
		goto fm
	}
	if base.F64_ge(Av, float64(0)) != 0 {
		goto ap
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	iK = iH
	iL = iI
fn:
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(iK))))
	aft = *(*float64)(unsafe.Add(a, uint32(iL)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = rg
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Pd
	Ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Ay
	ri = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ri
	if rh != ri {
		goto fo
	}
	if base.F64_ge(Ay, float64(0)) != 0 {
		goto aq
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	iN = c + 4208
	iO = c + 4200
fp:
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(iN))))
	AB = *(*float64)(unsafe.Add(a, uint32(iO)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = fi
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = Pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	rl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rl
	if fi != rl {
		goto fq
	}
	if base.F64_ge(AB, float64(0)) != 0 {
		goto ar
	}
fr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	rm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rm
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Ps != rm {
		goto fs
	}
	afu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_ge(afu, float64(0)) != 0 {
		goto as
	}
ft:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ro
	afv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = afv
	dh = b + 11312
	fj = ro
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fj
	afw = *(*float64)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = afw
	AC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = AC
	rq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rq
	if rp != rq {
		goto fu
	}
	if base.F64_ge(AC, float64(0)) != 0 {
		goto au
	}
fv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	ru = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ru
	AD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = AD
	if ru == 1 {
		aT = AD
		goto fw
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = PM
	Fn1523(m, b+13392, b+6256)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	afy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aT = afy
fw:
	if base.F64_lt(base.F64_abs(aT), float64(9.223372036854776e+18)) == 0 {
		goto fx
	}
	iQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
fy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	iR = iQ & 127
	if iR != 0 {
		goto fz
	}
	AG = float64(0)
fA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = AG
	if iR == 0 {
		goto fB
	}
	rv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = rv
	rw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = rv
	Fn537(m, b+13392, l1, b+6240)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	rx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	ry = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ry
	afz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = afz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	afA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = afA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rz
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = PN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = rz
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = PQ
	Fn539(m, b+13392, l1, b+6224, b+6208, b+6192)
	a = m.M
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = PS
fB:
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = PU
fC:
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = PX
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = PY
	AH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = AH
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.I64_extend_i32_u(g)
	AI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	rA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = AI
	rB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rB
	if rA != rB {
		goto fD
	}
	aX = base.F64_gt(AI, float64(0))
fE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))))
	gR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(bE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(bD) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gQ
	if bE != 1 {
		goto fF
	}
	bl = base.B2i32(bD&255 == 1) & base.F64_eq(gR, gQ)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = base.F64_convert_i32_s(bl)
	gS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))))
	gT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(bF) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gS
	if bG != 1 {
		goto fG
	}
	bm = base.B2i32(bF&255 == 1) & base.F64_eq(gT, gS)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_s(bm)
	AJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = AJ
	Qb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4000)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Qb
	afB = *(*float64)(unsafe.Add(a, uint32(c)+3992))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = afB
	Qc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4032)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qc
	afC = *(*float64)(unsafe.Add(a, uint32(c)+4024))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = afC
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	rC = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.I64_extend_i32_u(iS) & rC
	afD = *(*float64)(unsafe.Add(a, uint32(c)+4040))
	rD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4048)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = afD
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	gU = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(di) & rC
	if 1 < uint32((di+-1)&255) {
		goto fH
	}
	AK = float64(0)
	if base.F64_gt(gU, AK)|base.F64_lt(gU, AK) == 1 {
		goto av
	}
c:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = uint8(dR)
	fQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = fQ
	*(*uint8)(unsafe.Add(a, uint32(c)+3968)) = uint8(dR)
	uy = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(c)+3960)) = uy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4024)) = fQ
	uz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = uz
	af8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	kU = 7
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(af8))+4032)) = uint8(kU)
	af9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Fn3723(m, base.I32_trunc_sat_f64_u(af9))
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+4048)) = uint8(kU)
	*(*int64)(unsafe.Add(a, uint32(c)+4040)) = fQ
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = uint8(dR)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = uz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	A9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A9
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = A9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(dS)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = uint8(dS)
	if uint32(dS) < 3 {
		goto fI
	}
	Fn3723(m, l1)
	a = m.M
fI:
	GR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = uint8(GR)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	uA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	aga = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uA
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cA
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Vu
	Fn2475(m, b+13392, b+3968, b+3952)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Vw
	agb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = agb
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = uint8(uB)
	if uint32(base.I32_wrap_i64(uB)) < 3 {
		goto ao
	}
	Fn3723(m, l1)
	a = m.M
ao:
	Vx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Vx == 1 {
		kV = l3
		goto fJ
	}
	Vy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Vz
	Fn1523(m, b+13392, b+3936)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	kV = b + 13392
fJ:
	bg = *(*float64)(unsafe.Add(a, uint32(kV)))
	if base.F64_lt(base.F64_abs(bg), float64(9.223372036854776e+18)) == 0 {
		goto fK
	}
	kX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
fL:
	if kX&4194048 == 0 {
		goto aw
	}
	uC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = uC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))))
	Bc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Bc
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = Bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.I64_extend_i32_u(dT)
	agc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(agc))+uint32(_consts[150]))) = uint8(dT)
	if uint32(dT) < 3 {
		goto fM
	}
	agd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Fn3723(m, base.I32_trunc_sat_f64_u(agd))
	a = m.M
fM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	uD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = cJ
	uE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = uE
	if uD != uE {
		goto fN
	}
	kY = 1
	if base.F64_ge(cJ, float64(0)) != 0 {
		dU = kY
		gX = cJ
		goto ax
	}
	dV = kY
	gY = cJ
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.I64_extend_i32_u(dV) & 255
fO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = VK
	cK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	uH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = cK
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = uI
	if uH != uI {
		goto fP
	}
	k1 = 1
	if base.F64_ge(cK, float64(0)) != 0 {
		dW = k1
		gZ = cK
		goto az
	}
	dX = k1
	g0 = cK
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(dX) & 255
fQ:
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = VV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	cL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	uL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = cL
	uM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = uM
	if uL != uM {
		goto fR
	}
	k4 = 1
	if base.F64_ge(cL, float64(0)) != 0 {
		dY = k4
		g1 = cL
		goto aB
	}
	dZ = k4
	g2 = cL
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.I64_extend_i32_u(dZ) & 255
fS:
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uP
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = V5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	uQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uQ
	if uP != uQ {
		goto fT
	}
	agk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.F64_ge(agk, float64(0)) == 0 {
		goto aD
	}
	br = b + 11184
o:
	uS = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uS
	Bj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	uU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Bj
	uV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = uV
	if uU != uV {
		goto fU
	}
	if base.F64_ge(Bj, float64(0)) != 0 {
		goto aE
	}
fV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	u1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u1
	Bk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bk
	if u1 == 1 {
		aU = Bk
		goto fW
	}
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Wv
	Fn1523(m, b+13392, b+3552)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	agp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aU = agp
fW:
	if base.F64_lt(base.F64_abs(aU), float64(9.223372036854776e+18)) == 0 {
		goto fX
	}
	k8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
fY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	k9 = k8 & 4194048
	if k9 != 0 {
		goto fZ
	}
	Bn = float64(0)
f0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Bn
	if k9 == 0 {
		goto f1
	}
	u2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = u2
	u3 = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u2
	Fn537(m, b+13392, l1, b+3536)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	u4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = u4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	u5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = u4
	agq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = agq
	u6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	agr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = agr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = u5
	Ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = Ww
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = u6
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = Wz
	Fn539(m, b+13392, l1, b+3520, b+3504, b+3488)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = WB
f1:
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = WD
f2:
	u7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = u7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))))
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u7
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = WF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.I64_extend_i32_u(h)
	Bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	u8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = u8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Bo
	u9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = u9
	if u8 != u9 {
		goto f3
	}
	a3 = base.F64_gt(Bo, float64(0))
f4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	va = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(a3)
	g4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))))
	g5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(b5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(b4) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = g4
	if b5 != 1 {
		goto f5
	}
	b6 = base.B2i32(b4&255 != 1) | base.F64_ne(g5, g4)
p:
	ags = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	WO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	bw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bw
	agt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	WP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = WO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ags
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = WP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = agt
	agu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	WQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = WQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = agu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	agv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	WR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = WR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = agv
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	agw = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = agw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.I64_extend_i32_u(d0) & 255
	if 1 < uint32((d0+-1)&255) {
		goto f6
	}
	Bp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	Bq = float64(0)
	if base.F64_gt(Bp, Bq)|base.F64_lt(Bp, Bq) == 1 {
		goto aF
	}
q:
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = uint8(cx)
	gC = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = gC
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	BX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = BX
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = BX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.I64_extend_i32_u(eP)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))) = uint8(eP)
	if uint32(eP) < 3 {
		goto f7
	}
	Fn3723(m, l1)
	a = m.M
f7:
	gD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	KM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = uint8(KM)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = e
	zl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	ag3 = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ag3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = zl
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = zl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cB
	adB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = adB
	Fn2475(m, b+13392, b+672, b+656)
	a = m.M
	KN = m.ExcPending
	if KN != 0 {
		goto a
	}
	adC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = adD
	ag4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))) = ag4
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = uint8(zm)
	if uint32(base.I32_wrap_i64(zm)) < 3 {
		goto aw
	}
	Fn3723(m, l1)
	a = m.M
aw:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cC == 1 {
		oa = l3
		goto f8
	}
	adE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = adE
	adF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = adF
	Fn1523(m, b+13392, b+640)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	oa = b + 13392
f8:
	bi = *(*float64)(unsafe.Add(a, uint32(oa)))
	if base.F64_lt(base.F64_abs(bi), float64(9.223372036854776e+18)) == 0 {
		goto f9
	}
	oc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
ga:
	if oc&62914560 == 0 {
		cM = float64(0)
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	zn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zn
	B0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B0
	if zn == 1 {
		aV = B0
		goto gc
	}
	adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = adG
	adH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = adH
	Fn1523(m, b+13392, b+624)
	a = m.M
	KP = m.ExcPending
	if KP != 0 {
		goto a
	}
	ag5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aV = ag5
gc:
	if base.F64_lt(base.F64_abs(aV), float64(9.223372036854776e+18)) == 0 {
		goto gd
	}
	oe = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ge:
	if oe&62914560 != 0 {
		goto gf
	}
	B3 = float64(0)
gg:
	cM = B3
gb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cM
	B4 = float64(0)
	if base.F64_gt(cM, B4)|base.F64_lt(cM, B4) != 1 {
		goto gh
	}
	zo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = zo
	zp = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = zo
	Fn537(m, b+13392, l1, b+608)
	a = m.M
	KQ = m.ExcPending
	if KQ != 0 {
		goto a
	}
	gE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	zq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zq
	ag6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ag6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	zr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zr
	ag7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ag7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	zs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	ag8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zs
	adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = adI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = zq
	adJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = adJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = zr
	adK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = adK
	Fn539(m, b+13392, l1, b+592, b+576, b+560)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
gh:
	if cC == 1 {
		of = l3
		goto gi
	}
	adL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = adM
	Fn1523(m, b+13392, b+544)
	a = m.M
	KS = m.ExcPending
	if KS != 0 {
		goto a
	}
	of = b + 13392
gi:
	bj = *(*float64)(unsafe.Add(a, uint32(of)))
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto gj
	}
	oh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
gk:
	if oh&2080374784 == 0 {
		cN = float64(0)
		goto gl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	zt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zt
	B7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B7
	if zt == 1 {
		aW = B7
		goto gm
	}
	adN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = adO
	Fn1523(m, b+13392, b+528)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	ag9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aW = ag9
gm:
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto gn
	}
	oj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
gp:
	if oj&2080374784 != 0 {
		goto gq
	}
	Ca = float64(0)
gr:
	cN = Ca
gl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cN
	Cb = float64(0)
	if base.F64_gt(cN, Cb)|base.F64_lt(cN, Cb) != 1 {
		goto gs
	}
	zu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = zu
	zv = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = zv
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = zv
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = zu
	Fn537(m, b+13392, l1, b+512)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	gF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	zw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zw
	aha = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	zx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zx
	ahb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ahb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	zy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	ahc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ahc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zy
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = adP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = zw
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = adQ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = zx
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = adR
	Fn539(m, b+13392, l1, b+496, b+480, b+464)
	a = m.M
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
gs:
	adS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = adS
	adT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = adT
	Fn3806(m, b+13392, b+448, 148488, 1220192)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	adU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ahd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ahd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adU
	bx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(cy)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = bx
	cO = *(*float64)(unsafe.Add(a, uint32(l0)))
	zz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if zz != 1 {
		goto gt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	ok = base.B2i32(cy != 1) | base.F64_ne(cO, bx)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(ok)
	if ok != 0 {
		goto f
	}
r:
	ad9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aea
	Fn3806(m, b+13392, b+320, 148464, 1220336)
	a = m.M
	K1 = m.ExcPending
	if K1 != 0 {
		goto a
	}
	Ce = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zB
	*(*float64)(unsafe.Add(a, uint32(l0))) = Ce
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if base.I32_wrap_i64(zB) != 7 {
		goto gu
	}
	if base.I32_trunc_sat_f64_u(Ce) == 0 {
		goto gv
	}
gu:
	if gG == 0 {
		goto gw
	}
	zC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = zC
	zD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = zD
	aeb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aec
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aeb
	Fn1559(m, b+13392, b+304, 148464, b+288, 1220408, 1)
	a = m.M
	K2 = m.ExcPending
	if K2 != 0 {
		goto a
	}
	aed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aee
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = cE
	aef = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aeg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	Fn2475(m, b+13392, b+272, b+256)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
gv:
	K4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = uint8(K4)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = 0
	Fn252(m, b+13392, l1)
	a = m.M
	K5 = m.ExcPending
	if K5 != 0 {
		goto a
	}
	ahg = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = uint8(gG)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = ahg
	if uint32(base.I32_wrap_i64(gG)) < 3 {
		goto gx
	}
	Fn3723(m, l1)
	a = m.M
gx:
	aeh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aei
	Fn3806(m, b+13392, b+240, 91560, 1225448)
	a = m.M
	K6 = m.ExcPending
	if K6 != 0 {
		goto a
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = zF
	zG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = zG
	zH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = zH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = zG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = zH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zE
	Fn1154(m, l0, l1, b+224, b+208)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
	ahh = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = ahh
	zI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))) = uint8(zI)
	if uint32(base.I32_wrap_i64(zI)) < 3 {
		goto gy
	}
	Fn3723(m, l1)
	a = m.M
gy:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = uint8(cC)
	ahi = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = ahi
	if uint32(base.I32_wrap_i64(cC)) < 3 {
		goto gz
	}
	Fn3723(m, l1)
	a = m.M
gz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))))
	Cf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cf
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = Cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(eQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = uint8(eQ)
	if uint32(eQ) < 3 {
		goto gA
	}
	Fn3723(m, l1)
	a = m.M
gA:
	K8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = uint8(K8)
	zJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = zJ
	Fn3723(m, l1)
	a = m.M
	K9 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = uint8(K9)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = zJ
	aej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aej
	aek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ael
	aem = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aem
	Fn224(m, b+13392, b+192, b+176)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	aen = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aeo
	ahj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = ahj
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[243]))) = uint8(aep)
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if uint32(Lb) < 3 {
		goto gB
	}
	Fn3723(m, l1)
	a = m.M
gB:
	Lc = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = uint8(Lc)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))))
	Cg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cg
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[248]))) = Cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(eR)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))) = uint8(eR)
	if uint32(eR) < 3 {
		goto gC
	}
	Fn3723(m, l1)
	a = m.M
gC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[250]))) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = ay
	cF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cF
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[252]))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[253]))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[255]))) = ay
	ahk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ahk))+uint32(_consts[256]))) = ay
	ahl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ahl))+uint32(_consts[257]))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[259]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[260]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cF
	ahm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	on = 7
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ahm))+uint32(_consts[261]))) = uint8(on)
	ahn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Fn3723(m, base.I32_trunc_sat_f64_u(ahn))
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3808)) = uint8(on)
	*(*int64)(unsafe.Add(a, uint32(c)+3800)) = ay
	Fn3723(m, l1)
	a = m.M
	Ld = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = uint8(Ld)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = ay
	aeq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aet
	Fn649(m, b+13392, l1, b+160, b+144)
	a = m.M
	Le = m.ExcPending
	if Le != 0 {
		goto a
	}
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aev
	aho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[264]))) = aho
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = uint8(aew)
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if uint32(Lf) < 3 {
		goto gD
	}
	Fn3723(m, l1)
	a = m.M
gD:
	Fn972(m, b+13392, l1)
	a = m.M
	Lg = m.ExcPending
	if Lg != 0 {
		goto a
	}
	zK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))))
	ahp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ahp
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aex
	Fn2475(m, l2, b+128, b+112)
	a = m.M
	Lh = m.ExcPending
	if Lh != 0 {
		goto a
	}
	zL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = zL
	ahq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ahq
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gH == 1 {
		oo = l2
		zM = zL
		goto gE
	}
	aey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aez
	Fn1523(m, b+13392, b+96)
	a = m.M
	Li = m.ExcPending
	if Li != 0 {
		goto a
	}
	aeA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	oo = b + 13392
	zM = aeA
gE:
	ahr = *(*float64)(unsafe.Add(a, uint32(oo)))
	if zM == 1 {
		op = b + 11312
		goto gF
	}
	aeB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aeB
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aeC
	Fn1523(m, b+13376, b+80)
	a = m.M
	Lj = m.ExcPending
	if Lj != 0 {
		goto a
	}
	op = b + 13376
gF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	ahs = *(*float64)(unsafe.Add(a, uint32(op)))
	oq = base.F64_gt(base.F64_sub(ahr, ahs), float64(1000))
	if oq != 0 {
		goto gG
	}
	Ch = float64(0)
gH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ch
	if oq == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	zN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = zN
	aht = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aht
	if zN == 0 {
		goto gI
	}
	zO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = zO
	zP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = zP
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aeE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = zO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = zP
	Fn1559(m, b+13392, b+64, 85928, b+48, 1226096, 1)
	a = m.M
	Lk = m.ExcPending
	if Lk != 0 {
		goto a
	}
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aeF
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aeG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	ahu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))) = ahu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = uint8(gH)
	if uint32(base.I32_wrap_i64(gH)) < 3 {
		goto aG
	}
	Fn3723(m, l1)
	a = m.M
aG:
	zQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))))
	ahv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ahv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = zQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = zQ
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aeH
	Fn3806(m, b+13392, b+32, 141792, 1226168)
	a = m.M
	Ll = m.ExcPending
	if Ll != 0 {
		goto a
	}
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = zS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = zR
	aeI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aeJ
	Fn2475(m, b+13392, b+16, b)
	a = m.M
	Lm = m.ExcPending
	if Lm == 0 {
		m.G0 = b + 13408
		return
	}
a:
	return
am:
	Ls = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = Lt
	Fn3806(m, b+11296, b+8192, 84560, 1214144)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = or
	Fn3806(m, b+11264, b+8176, 135360, 1214216)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Lv
	ot = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = ot
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = -536561674213856
	ou = 4569063951553953530
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = -536561674195896
	o = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = o
	ov = base.I64_extend_i32_u(ha)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ov
	switch ha + -1 {
	case 0:
		goto gJ
	default:
	case 3:
		goto gK
	}
gL:
	eS = ov<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = eS
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = Lz
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = LB
	Fn2513(m, b+13392, b+8160, b+8144, b+8128, 6, b+10208)
	a = m.M
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	LC = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = LC
	LD = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = LD
	Fn3806(m, b+11200, b+8112, 84560, 1214288)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = oz
	Fn3806(m, b+11168, b+8096, 135360, 1214360)
	a = m.M
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = LF
	oB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = oB
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = -536561674215240
	oC = 4569063951553953530
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = -536561674195872
	p = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = p
	oD = base.I64_extend_i32_u(he)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oD
	switch he + -1 {
	case 0:
		goto gM
	default:
	case 3:
		goto gN
	}
gO:
	eT = oD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = eT
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = LH
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = LL
	Fn2513(m, b+13392, b+8080, b+8064, b+8048, 6, b+10144)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	LM = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = LM
	LN = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = LN
	Fn3806(m, b+11104, b+8032, 84560, 1214432)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = oH
	Fn3806(m, b+11072, b+8016, 135360, 1214504)
	a = m.M
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	oJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = oJ
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = LP
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = -536561674268432
	oK = 4569063951553953530
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = -536561674195848
	q = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	oL = base.I64_extend_i32_u(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = oL
	switch hi + -1 {
	case 0:
		goto gP
	default:
	case 3:
		goto gQ
	}
gR:
	eU = oL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = eU
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = LV
	Fn2513(m, b+13392, b+8000, b+7984, b+7968, 6, b+10080)
	a = m.M
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	LW = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = LW
	LX = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = LX
	Fn3806(m, b+11008, b+7952, 84560, 1214576)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = oP
	Fn3806(m, b+10976, b+7936, 135360, 1214648)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = LZ
	oR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = oR
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = -536561674195808
	oS = 4569063951553953530
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = -536561674195824
	r = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = r
	oT = base.I64_extend_i32_u(hm)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oT
	switch hm + -1 {
	case 0:
		goto gS
	default:
	case 3:
		goto gT
	}
gU:
	eV = oT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = eV
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = L2
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = L5
	L9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = L9
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = Ma
	Fn2513(m, b+13392, b+7920, b+7904, b+7888, 6, b+10016)
	a = m.M
	CF = m.ExcPending
	if CF != 0 {
		goto a
	}
	goto i
fe:
	if cP&255 == 0 {
		goto i
	}
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = Lr
	Cl = Fn3680(m, b+8208)
	a = m.M
	if Cl == 0 {
		goto i
	}
	goto am
gK:
	if base.F64_ge(o, float64(0)) == 0 {
		goto gV
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto gL
	}
gV:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	hd = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
gW:
	eS = base.I64_extend_i32_u(hd) | -2212217395085312
	goto aH
gJ:
	ow = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ow) {
		goto gX
	}
	ox = ow
gY:
	eS = ox
	goto aH
gX:
	ox = 9221120237041090560
	goto gY
aL:
	Co = 0
	hb = Fn3674(m, Co, 4)
	a = m.M
	Cp = *(*int32)(unsafe.Add(a, _consts[132]))
	cQ = hb + Cp
	oy = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = oy
	*(*int32)(unsafe.Add(a, uint32(cQ))) = base.F64_lt(o, float64(0))
	if uint64(oy) < 4294967296 {
		goto gZ
	}
	hc = 2
g0:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = hc
	hd = hb
	goto gW
gZ:
	hc = 1
	goto g0
gN:
	if base.F64_ge(p, float64(0)) == 0 {
		goto g1
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto gO
	}
g1:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aM
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aM
	}
	hh = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
g2:
	eT = base.I64_extend_i32_u(hh) | -2212217395085312
	goto aI
gM:
	oE = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(oE) {
		goto g3
	}
	oF = oE
g4:
	eT = oF
	goto aI
g3:
	oF = 9221120237041090560
	goto g4
aM:
	Ct = 0
	hf = Fn3674(m, Ct, 4)
	a = m.M
	Cu = *(*int32)(unsafe.Add(a, _consts[132]))
	cR = hf + Cu
	oG = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = oG
	*(*int32)(unsafe.Add(a, uint32(cR))) = base.F64_lt(p, float64(0))
	if uint64(oG) < 4294967296 {
		goto g5
	}
	hg = 2
g6:
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = hg
	hh = hf
	goto g2
g5:
	hg = 1
	goto g6
gQ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto g7
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto gR
	}
g7:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	hl = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
g8:
	eU = base.I64_extend_i32_u(hl) | -2212217395085312
	goto aJ
gP:
	oM = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(oM) {
		goto g9
	}
	oN = oM
ha:
	eU = oN
	goto aJ
g9:
	oN = 9221120237041090560
	goto ha
aN:
	Cy = 0
	hj = Fn3674(m, Cy, 4)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, _consts[132]))
	cS = hj + Cz
	oO = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(q, float64(0))
	if uint64(oO) < 4294967296 {
		goto hb
	}
	hk = 2
hc:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = hk
	hl = hj
	goto g8
hb:
	hk = 1
	goto hc
gT:
	if base.F64_ge(r, float64(0)) == 0 {
		goto hd
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto gU
	}
hd:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto aO
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto aO
	}
	hp = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
he:
	eV = base.I64_extend_i32_u(hp) | -2212217395085312
	goto aK
gS:
	oU = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(oU) {
		goto hf
	}
	oV = oU
hg:
	eV = oV
	goto aK
hf:
	oV = 9221120237041090560
	goto hg
aO:
	CD = 0
	hn = Fn3674(m, CD, 4)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, _consts[132]))
	cT = hn + CE
	oW = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = oW
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.F64_lt(r, float64(0))
	if uint64(oW) < 4294967296 {
		goto hh
	}
	ho = 2
hi:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = ho
	hp = hn
	goto he
hh:
	ho = 1
	goto hi
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	o0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	aeQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aeQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = o0
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = Mi
	Fn537(m, b+13392, l1, b+7808)
	a = m.M
	CK = m.ExcPending
	if CK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	o1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = o1
	gI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[354])))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[355]))))
	cH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))))
	o2 = base.I64_extend_i32_u(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = o2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(by) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gI
	if bk != 1 {
		goto hj
	}
	if by&255 != 1 {
		goto g
	}
	if base.F64_ne(cH, gI) != 0 {
		goto g
	}
d:
	o5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	o6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o6
	aeS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aeS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	o7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o7
	aeT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aeT
	Mr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = o6
	Mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = Mw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = Mu
	Fn1280(m, b+13392, l1, b+7728, b+7712, b+7696, b+7680)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
b:
	q9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = q9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	ra = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ra
	afq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	rb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	afr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = afr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rb
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = OZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = rb
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = O0
	Fn889(m, b+13392, l1, b+6608, b+6592)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	goto j
fh:
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Mh
	CI = Fn3800(m, b+7840, b+7824)
	a = m.M
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	if CI != -1 {
		goto j
	}
	goto an
e:
	eW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	Mx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eW
	aeU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	My = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eW
	aeV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Mx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aeU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = My
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aeV
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	gK = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(cU) & 255
	if 1 < uint32((cU+-1)&255) {
		goto hk
	}
	zV = float64(0)
	if base.F64_gt(gK, zV)|base.F64_lt(gK, zV) == 1 {
		goto aP
	}
	goto b
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	o4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o4
	gJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[369]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = o3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(bA) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gJ
	if bz&255 != 1 {
		goto hl
	}
	if bA&255 != 1 {
		goto e
	}
	if base.F64_ne(cI, gJ) != 0 {
		goto e
	}
	goto d
g:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))))
	aeR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	bz = hq
	cI = aeR
	o3 = base.I64_extend_i32_u(hq) & 255
	goto aQ
hj:
	if bk&127 != 67 {
		goto hm
	}
	if by&127 == 67 {
		goto hn
	}
hm:
	if bk != by&255 {
		bz = bk
		cI = cH
		o3 = o2
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(cH) != base.I32_trunc_sat_f64_u(gI) {
		goto g
	}
	goto d
hn:
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = Mm
	CL = Fn3787(m, b+7792, b+7776)
	a = m.M
	if CL != 0 {
		goto d
	}
	goto g
hl:
	if bz&127 != 67 {
		goto ho
	}
	if bA&127 == 67 {
		goto hp
	}
ho:
	hr = 255
	if bz&hr != bA&hr {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cI) == base.I32_trunc_sat_f64_u(gJ) {
		goto d
	}
	goto e
hp:
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Mq
	CM = Fn3787(m, b+7760, b+7744)
	a = m.M
	if CM == 0 {
		goto e
	}
	goto d
aP:
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if MB != 1 {
		goto aR
	}
	MC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if MC != 1 {
		goto aR
	}
	aeW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	aeX = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_le(aeW, aeX) == 0 {
		goto aS
	}
	goto b
hk:
	if cU&255 == 0 {
		goto b
	}
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = MA
	CO = Fn3680(m, b+7664)
	a = m.M
	if CO == 0 {
		goto b
	}
	goto aP
aS:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eX == 1 {
		hs = l3
		goto hq
	}
	MH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = MI
	Fn1523(m, b+13392, b+7616)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	hs = b + 13392
hq:
	bb = *(*float64)(unsafe.Add(a, uint32(hs)))
	if base.F64_lt(base.F64_abs(bb), float64(9.223372036854776e+18)) == 0 {
		goto hr
	}
	hu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
hs:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = base.F64_convert_i32_u(hu & 738197653)
	o8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = o8
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = ML
	CS = Fn3804(m, b+7600, b+7584)
	a = m.M
	if CS != 0 {
		goto ht
	}
	zY = float64(155632)
hu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = zY
	o9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o9
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = MM
	if eX == 1 {
		hv = l3
		goto hv
	}
	MN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = MO
	Fn1523(m, b+13392, b+7568)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	hv = b + 13392
hv:
	bc = *(*float64)(unsafe.Add(a, uint32(hv)))
	if base.F64_lt(base.F64_abs(bc), float64(9.223372036854776e+18)) == 0 {
		goto hw
	}
	hx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
hx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = base.F64_convert_i32_u(hx & 536870912)
	pa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = pa
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = MR
	CU = Fn3804(m, b+7552, b+7536)
	a = m.M
	if CU == 0 {
		goto hy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4684701287093108736
hz:
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = MZ
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if 1 < uint64(pd+-1) {
		goto hA
	}
	z4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	z5 = float64(0)
	if base.F64_gt(z4, z5)|base.F64_lt(z4, z5) == 1 {
		goto aT
	}
aU:
	Oz = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = Oz
	OA = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = OA
	Fn3806(m, b+11248, b+6784, 84560, 1215728)
	a = m.M
	DH = m.ExcPending
	if DH != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = qB
	Fn3806(m, b+11216, b+6768, 135360, 1215800)
	a = m.M
	DI = m.ExcPending
	if DI != 0 {
		goto a
	}
	qD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = OC
	OD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = OD
	afi = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = afi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	OE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	afj = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = afj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = OE
	qE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = qE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = OG
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	qG = qF + -1
	if 3 < uint64(qG) {
		goto aV
	}
	switch base.I32_wrap_i64(qG) {
	default:
	case 1, 2:
		goto aV
	case 3:
		goto hB
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	if 18444492273895866367 < uint64(qH) {
		goto hC
	}
	qI = qH
hD:
	fc = qI
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = fc
	OH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = OI
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	qL = qK + -1
	if 3 < uint64(qL) {
		goto aX
	}
	switch base.I32_wrap_i64(qL) {
	default:
	case 1, 2:
		goto aX
	case 3:
		goto hE
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	if 18444492273895866367 < uint64(qM) {
		goto hF
	}
	qN = qM
hG:
	fd = qN
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = fd
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = OK
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	qQ = qP + -1
	if 3 < uint64(qQ) {
		goto aZ
	}
	switch base.I32_wrap_i64(qQ) {
	default:
	case 1, 2:
		goto aZ
	case 3:
		goto hH
	}
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	if 18444492273895866367 < uint64(qR) {
		goto hI
	}
	qS = qR
hJ:
	fe = qS
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = fe
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = OM
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	qV = qU + -1
	if 3 < uint64(qV) {
		goto a1
	}
	switch base.I32_wrap_i64(qV) {
	default:
	case 1, 2:
		goto a1
	case 3:
		goto hK
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if 18444492273895866367 < uint64(qW) {
		goto hL
	}
	qX = qW
hM:
	ff = qX
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = ff
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = OO
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	q0 = qZ + -1
	if 3 < uint64(q0) {
		goto a3
	}
	switch base.I32_wrap_i64(q0) {
	default:
	case 1, 2:
		goto a3
	case 3:
		goto hN
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	if 18444492273895866367 < uint64(q1) {
		goto hO
	}
	q2 = q1
hP:
	fg = q2
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = fg
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = OQ
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	q5 = q4 + -1
	if 3 < uint64(q5) {
		goto a5
	}
	switch base.I32_wrap_i64(q5) {
	default:
	case 1, 2:
		goto a5
	case 3:
		goto hQ
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	if 18444492273895866367 < uint64(q6) {
		goto hR
	}
	q7 = q6
hS:
	fh = q7
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = fh
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = OW
	Fn2513(m, b+13392, b+6656, b+6640, b+6624, 6, b+9712)
	a = m.M
	DV = m.ExcPending
	if DV != 0 {
		goto a
	}
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = OY
	goto b
aR:
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = MG
	CP = Fn3800(m, b+7648, b+7632)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	if CP < 1 {
		goto b
	}
	goto aS
hr:
	if 9218868437227405311 < base.I64_reinterpret_f64(bb)&9223372036854775807 {
		ht = 0
		goto hT
	}
	zW = float64(4.294967296e+09)
	gL = base.F64_copysign(base.F64_sub(bb, base.F64_mul(base.F64_trunc(base.F64_mul(bb, float64(2.3283064365386963e-10))), zW)), bb)
	if base.F64_lt(gL, float64(0)) != 0 {
		goto hU
	}
	zX = gL
hV:
	ht = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zX))
hT:
	hu = ht
	goto hs
hU:
	zX = base.F64_add(gL, zW)
	goto hV
ht:
	zY = float64(158920)
	goto hu
hw:
	if 9218868437227405311 < base.I64_reinterpret_f64(bc)&9223372036854775807 {
		hw = 0
		goto hW
	}
	zZ = float64(4.294967296e+09)
	gM = base.F64_copysign(base.F64_sub(bc, base.F64_mul(base.F64_trunc(base.F64_mul(bc, float64(2.3283064365386963e-10))), zZ)), bc)
	if base.F64_lt(gM, float64(0)) != 0 {
		goto hX
	}
	z0 = gM
hY:
	hw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z0))
hW:
	hx = hw
	goto hx
hX:
	z0 = base.F64_add(gM, zZ)
	goto hY
hy:
	if eX == 1 {
		hy = l3
		goto hZ
	}
	MS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = MT
	Fn1523(m, b+13392, b+7520)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	hy = b + 13392
hZ:
	bd = *(*float64)(unsafe.Add(a, uint32(hy)))
	if base.F64_lt(base.F64_abs(bd), float64(9.223372036854776e+18)) == 0 {
		goto h0
	}
	hA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
h1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = base.F64_convert_i32_u(hA & 201326741)
	pb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = pb
	MU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = MW
	CW = Fn3804(m, b+7504, b+7488)
	a = m.M
	if CW != 0 {
		goto h2
	}
	z3 = float64(158992)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = z3
	pc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pc
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = MX
	goto hz
h0:
	if 9218868437227405311 < base.I64_reinterpret_f64(bd)&9223372036854775807 {
		hz = 0
		goto h4
	}
	z1 = float64(4.294967296e+09)
	gN = base.F64_copysign(base.F64_sub(bd, base.F64_mul(base.F64_trunc(base.F64_mul(bd, float64(2.3283064365386963e-10))), z1)), bd)
	if base.F64_lt(gN, float64(0)) != 0 {
		goto h5
	}
	z2 = gN
h6:
	hz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z2))
h4:
	hA = hz
	goto h1
h5:
	z2 = base.F64_add(gN, z1)
	goto h6
h2:
	z3 = float64(158960)
	goto h3
aT:
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = pe
	Fn3806(m, b+11232, b+7456, 145608, 1215296)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = M3
	M4 = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = M4
	M5 = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = M5
	Fn3806(m, b+13392, b+7440, 84560, 1215368)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = pg
	Fn3806(m, b+11184, b+7424, 135360, 1215440)
	a = m.M
	C0 = m.ExcPending
	if C0 != 0 {
		goto a
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if C1 != 6 {
		goto h7
	}
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = M7
	Fn1927(m, b+9936, b+7216)
	a = m.M
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	if 1 < uint64(pi+-1) {
		goto h8
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	z7 = float64(0)
	if base.F64_gt(z6, z7)|base.F64_lt(z6, z7) == 1 {
		goto a7
	}
a8:
	N2 = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = N2
	N3 = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = N3
	Fn3806(m, b+11136, b+6992, 84560, 1215656)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	qz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = qz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	N4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = N4
	afg = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = afg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	N5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = N5
	afh = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = afh
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[448])))
	ij = 72
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ii<<1)+uint32(_consts[449]))))
	c9 = ii * 12
	bB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[450])))
	DC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[451])))
	if uint32(DC) <= uint32(bB) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[450]))) = bB + ik
	DD = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(DD+int32(uint32(bB)>>4)))) = uint8(ij)
	i = bB
ia:
	bC = f + i
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = i + 16
	il = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = il
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = N7
	Fn3768(m, i, il, b+6976)
	a = m.M
	N8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = N9
	Fn3768(m, i, 1, b+6960)
	a = m.M
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = Ob
	Fn3768(m, i, 2, b+6944)
	a = m.M
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Od
	Fn3768(m, i, 3, b+6928)
	a = m.M
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = Of
	Fn3768(m, i, 4, b+6912)
	a = m.M
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Oh
	Fn3768(m, i, 5, b+6896)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = base.F64_convert_i32_u(i)
	qA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = qA
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Om
	Fn1776(m, b+13392, b+6880, b+6864, b+6848)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Oo
ib:
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Oq
ic:
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = Ow
	Fn2464(m, b+13392, b+6832, b+6816, b+6800)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ox
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Oy
	goto b
hA:
	if pd == 0 {
		goto aU
	}
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = M1
	CX = Fn3680(m, b+7472)
	a = m.M
	if CX == 0 {
		goto aU
	}
	goto aT
h7:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = pW
	Fn3806(m, b+10944, b+7408, 86128, 1677104)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = NB
	NC = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = NC
	ND = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = ND
	Fn3806(m, b+10768, b+7392, 84560, 1677176)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	pY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e
	NE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = NE
	ae7 = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ae7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e
	NF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = NF
	ae8 = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ae8
	pZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = pZ
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = NH
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	p1 = p0 + -1
	if 3 < uint64(p1) {
		goto a9
	}
	switch base.I32_wrap_i64(p1) {
	default:
	case 1, 2:
		goto a9
	case 3:
		goto id
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	if 18444492273895866367 < uint64(p2) {
		goto ie
	}
	p3 = p2
ig:
	e5 = p3
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = e5
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = NJ
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	p6 = p5 + -1
	if 3 < uint64(p6) {
		goto bb
	}
	switch base.I32_wrap_i64(p6) {
	default:
	case 1, 2:
		goto bb
	case 3:
		goto ih
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	if 18444492273895866367 < uint64(p7) {
		goto ii
	}
	p8 = p7
ij:
	e6 = p8
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = e6
	NK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = NL
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	qb = qa + -1
	if 3 < uint64(qb) {
		goto bd
	}
	switch base.I32_wrap_i64(qb) {
	default:
	case 1, 2:
		goto bd
	case 3:
		goto ik
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	if 18444492273895866367 < uint64(qc) {
		goto il
	}
	qd = qc
im:
	e7 = qd
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = e7
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = NN
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	qg = qf + -1
	if 3 < uint64(qg) {
		goto bf
	}
	switch base.I32_wrap_i64(qg) {
	default:
	case 1, 2:
		goto bf
	case 3:
		goto in
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	if 18444492273895866367 < uint64(qh) {
		goto io
	}
	qi = qh
ip:
	e8 = qi
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = e8
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = NP
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	ql = qk + -1
	if 3 < uint64(ql) {
		goto bh
	}
	switch base.I32_wrap_i64(ql) {
	default:
	case 1, 2:
		goto bh
	case 3:
		goto iq
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	if 18444492273895866367 < uint64(qm) {
		goto ir
	}
	qn = qm
is:
	e9 = qn
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = e9
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = NR
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	qq = qp + -1
	if 3 < uint64(qq) {
		goto bj
	}
	switch base.I32_wrap_i64(qq) {
	default:
	case 1, 2:
		goto bj
	case 3:
		goto it
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	if 18444492273895866367 < uint64(qr) {
		goto iu
	}
	qs = qr
iv:
	fa = qs
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = fa
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = NT
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	qv = qu + -1
	if 3 < uint64(qv) {
		goto bl
	}
	switch base.I32_wrap_i64(qv) {
	default:
	case 1, 2:
		goto bl
	case 3:
		goto iw
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	if 18444492273895866367 < uint64(qw) {
		goto ix
	}
	qx = qw
iy:
	fb = qx
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = fb
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = NZ
	Fn2513(m, b+13392, b+7264, b+7248, b+7232, 7, b+9776)
	a = m.M
	DA = m.ExcPending
	if DA != 0 {
		goto a
	}
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = N1
	goto ic
a7:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = pj
	Fn3806(m, b+11120, b+7184, 86128, 1215512)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Nb
	Nc = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = Nc
	Nd = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = Nd
	Fn3806(m, b+11088, b+7168, 84560, 1215584)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
	pl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	Ne = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pl
	aeY = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	pm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ne
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aeY
	Nf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	aeZ = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aeZ
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = Nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Nf
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	po = pn + -1
	if 3 < uint64(po) {
		goto bn
	}
	switch base.I32_wrap_i64(po) {
	default:
	case 1, 2:
		goto bn
	case 3:
		goto iz
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	if 18444492273895866367 < uint64(pp) {
		goto iA
	}
	pq = pp
iB:
	eY = pq
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = eY
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Nj
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	pt = ps + -1
	if 3 < uint64(pt) {
		goto bp
	}
	switch base.I32_wrap_i64(pt) {
	default:
	case 1, 2:
		goto bp
	case 3:
		goto iC
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	if 18444492273895866367 < uint64(pu) {
		goto iD
	}
	pv = pu
iE:
	eZ = pv
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = eZ
	Nk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Nl
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	py = px + -1
	if 3 < uint64(py) {
		goto br
	}
	switch base.I32_wrap_i64(py) {
	default:
	case 1, 2:
		goto br
	case 3:
		goto iF
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522])))
	if 18444492273895866367 < uint64(pz) {
		goto iG
	}
	pA = pz
iH:
	e0 = pA
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = e0
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = Nn
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526])))
	pD = pC + -1
	if 3 < uint64(pD) {
		goto bt
	}
	switch base.I32_wrap_i64(pD) {
	default:
	case 1, 2:
		goto bt
	case 3:
		goto iI
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525])))
	if 18444492273895866367 < uint64(pE) {
		goto iJ
	}
	pF = pE
iK:
	e1 = pF
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = e1
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = Np
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	pI = pH + -1
	if 3 < uint64(pI) {
		goto bv
	}
	switch base.I32_wrap_i64(pI) {
	default:
	case 1, 2:
		goto bv
	case 3:
		goto iL
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	if 18444492273895866367 < uint64(pJ) {
		goto iM
	}
	pK = pJ
iN:
	e2 = pK
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = e2
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = Nr
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532])))
	pN = pM + -1
	if 3 < uint64(pN) {
		goto bx
	}
	switch base.I32_wrap_i64(pN) {
	default:
	case 1, 2:
		goto bx
	case 3:
		goto iO
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	if 18444492273895866367 < uint64(pO) {
		goto iP
	}
	pP = pO
iQ:
	e3 = pP
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = e3
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Nt
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	pS = pR + -1
	if 3 < uint64(pS) {
		goto bz
	}
	switch base.I32_wrap_i64(pS) {
	default:
	case 1, 2:
		goto bz
	case 3:
		goto iR
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	if 18444492273895866367 < uint64(pT) {
		goto iS
	}
	pU = pT
iT:
	e4 = pU
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = e4
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Nz
	Fn2513(m, b+11152, b+7040, b+7024, b+7008, 7, b+9864)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	goto ib
h8:
	if pi == 0 {
		goto a8
	}
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = M9
	C2 = Fn3680(m, b+7200)
	a = m.M
	if C2 == 0 {
		goto a8
	}
	goto a7
bB:
	eY = pn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z8)) | -2251799813685248
	goto bo
bn:
	ae0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	z8 = ae0
	goto bB
iz:
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	if base.F64_ge(az, float64(0)) == 0 {
		goto iU
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		z8 = az
		goto bB
	}
iU:
	if base.F64_ge(az, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(az, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	hD = base.I32_trunc_sat_f64_u(base.F64_add(az, float64(-2.251799813685248e+15)))
iV:
	eY = base.I64_extend_i32_u(hD) | -2212217395085312
	goto bo
iA:
	pq = 9221120237041090560
	goto iB
bC:
	C5 = 0
	hB = Fn3674(m, C5, 4)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, _consts[132]))
	cV = hB + C6
	pr = base.I64_trunc_sat_f64_u(base.F64_abs(az))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = pr
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.F64_lt(az, float64(0))
	if uint64(pr) < 4294967296 {
		goto iW
	}
	hC = 2
iX:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = hC
	hD = hB
	goto iV
iW:
	hC = 1
	goto iX
bD:
	eZ = ps<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z9)) | -2251799813685248
	goto bq
bp:
	ae1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	z9 = ae1
	goto bD
iC:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	if base.F64_ge(aA, float64(0)) == 0 {
		goto iY
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) != 0 {
		z9 = aA
		goto bD
	}
iY:
	if base.F64_ge(aA, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(aA, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	hG = base.I32_trunc_sat_f64_u(base.F64_add(aA, float64(-2.251799813685248e+15)))
iZ:
	eZ = base.I64_extend_i32_u(hG) | -2212217395085312
	goto bq
iD:
	pv = 9221120237041090560
	goto iE
bE:
	C7 = 0
	hE = Fn3674(m, C7, 4)
	a = m.M
	C8 = *(*int32)(unsafe.Add(a, _consts[132]))
	cW = hE + C8
	pw = base.I64_trunc_sat_f64_u(base.F64_abs(aA))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.F64_lt(aA, float64(0))
	if uint64(pw) < 4294967296 {
		goto i0
	}
	hF = 2
i1:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = hF
	hG = hE
	goto iZ
i0:
	hF = 1
	goto i1
bF:
	e0 = px<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Aa)) | -2251799813685248
	goto bs
br:
	ae2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[522])))
	Aa = ae2
	goto bF
iF:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[522])))
	if base.F64_ge(aB, float64(0)) == 0 {
		goto i2
	}
	if base.F64_lt(aB, float64(4.294967296e+09)) != 0 {
		Aa = aB
		goto bF
	}
i2:
	if base.F64_ge(aB, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(aB, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	hJ = base.I32_trunc_sat_f64_u(base.F64_add(aB, float64(-2.251799813685248e+15)))
i3:
	e0 = base.I64_extend_i32_u(hJ) | -2212217395085312
	goto bs
iG:
	pA = 9221120237041090560
	goto iH
bG:
	C9 = 0
	hH = Fn3674(m, C9, 4)
	a = m.M
	Da = *(*int32)(unsafe.Add(a, _consts[132]))
	cX = hH + Da
	pB = base.I64_trunc_sat_f64_u(base.F64_abs(aB))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = pB
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.F64_lt(aB, float64(0))
	if uint64(pB) < 4294967296 {
		goto i4
	}
	hI = 2
i5:
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = hI
	hJ = hH
	goto i3
i4:
	hI = 1
	goto i5
bH:
	e1 = pC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ab)) | -2251799813685248
	goto bu
bt:
	ae3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[525])))
	Ab = ae3
	goto bH
iI:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[525])))
	if base.F64_ge(aC, float64(0)) == 0 {
		goto i6
	}
	if base.F64_lt(aC, float64(4.294967296e+09)) != 0 {
		Ab = aC
		goto bH
	}
i6:
	if base.F64_ge(aC, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(aC, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	hM = base.I32_trunc_sat_f64_u(base.F64_add(aC, float64(-2.251799813685248e+15)))
i7:
	e1 = base.I64_extend_i32_u(hM) | -2212217395085312
	goto bu
iJ:
	pF = 9221120237041090560
	goto iK
bI:
	Db = 0
	hK = Fn3674(m, Db, 4)
	a = m.M
	Dc = *(*int32)(unsafe.Add(a, _consts[132]))
	cY = hK + Dc
	pG = base.I64_trunc_sat_f64_u(base.F64_abs(aC))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = pG
	*(*int32)(unsafe.Add(a, uint32(cY))) = base.F64_lt(aC, float64(0))
	if uint64(pG) < 4294967296 {
		goto i8
	}
	hL = 2
i9:
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = hL
	hM = hK
	goto i7
i8:
	hL = 1
	goto i9
bJ:
	e2 = pH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ac)) | -2251799813685248
	goto bw
bv:
	ae4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	Ac = ae4
	goto bJ
iL:
	aD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	if base.F64_ge(aD, float64(0)) == 0 {
		goto ja
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) != 0 {
		Ac = aD
		goto bJ
	}
ja:
	if base.F64_ge(aD, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(aD, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	hP = base.I32_trunc_sat_f64_u(base.F64_add(aD, float64(-2.251799813685248e+15)))
jb:
	e2 = base.I64_extend_i32_u(hP) | -2212217395085312
	goto bw
iM:
	pK = 9221120237041090560
	goto iN
bK:
	Dd = 0
	hN = Fn3674(m, Dd, 4)
	a = m.M
	De = *(*int32)(unsafe.Add(a, _consts[132]))
	cZ = hN + De
	pL = base.I64_trunc_sat_f64_u(base.F64_abs(aD))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = pL
	*(*int32)(unsafe.Add(a, uint32(cZ))) = base.F64_lt(aD, float64(0))
	if uint64(pL) < 4294967296 {
		goto jc
	}
	hO = 2
jd:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = hO
	hP = hN
	goto jb
jc:
	hO = 1
	goto jd
bL:
	e3 = pM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ad)) | -2251799813685248
	goto by
bx:
	ae5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	Ad = ae5
	goto bL
iO:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	if base.F64_ge(aE, float64(0)) == 0 {
		goto je
	}
	if base.F64_lt(aE, float64(4.294967296e+09)) != 0 {
		Ad = aE
		goto bL
	}
je:
	if base.F64_ge(aE, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(aE, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	hS = base.I32_trunc_sat_f64_u(base.F64_add(aE, float64(-2.251799813685248e+15)))
jf:
	e3 = base.I64_extend_i32_u(hS) | -2212217395085312
	goto by
iP:
	pP = 9221120237041090560
	goto iQ
bM:
	Df = 0
	hQ = Fn3674(m, Df, 4)
	a = m.M
	Dg = *(*int32)(unsafe.Add(a, _consts[132]))
	c0 = hQ + Dg
	pQ = base.I64_trunc_sat_f64_u(base.F64_abs(aE))
	*(*int64)(unsafe.Add(a, uint32(c0)+8)) = pQ
	*(*int32)(unsafe.Add(a, uint32(c0))) = base.F64_lt(aE, float64(0))
	if uint64(pQ) < 4294967296 {
		goto jg
	}
	hR = 2
jh:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = hR
	hS = hQ
	goto jf
jg:
	hR = 1
	goto jh
bN:
	e4 = pR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ae)) | -2251799813685248
	goto bA
bz:
	ae6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	Ae = ae6
	goto bN
iR:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	if base.F64_ge(aF, float64(0)) == 0 {
		goto ji
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) != 0 {
		Ae = aF
		goto bN
	}
ji:
	if base.F64_ge(aF, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(aF, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	hV = base.I32_trunc_sat_f64_u(base.F64_add(aF, float64(-2.251799813685248e+15)))
jj:
	e4 = base.I64_extend_i32_u(hV) | -2212217395085312
	goto bA
iS:
	pU = 9221120237041090560
	goto iT
bO:
	Dh = 0
	hT = Fn3674(m, Dh, 4)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, _consts[132]))
	c1 = hT + Di
	pV = base.I64_trunc_sat_f64_u(base.F64_abs(aF))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = pV
	*(*int32)(unsafe.Add(a, uint32(c1))) = base.F64_lt(aF, float64(0))
	if uint64(pV) < 4294967296 {
		goto jk
	}
	hU = 2
jl:
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = hU
	hV = hT
	goto jj
jk:
	hU = 1
	goto jl
bP:
	e5 = p0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Af)) | -2251799813685248
	goto ba
a9:
	ae9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	Af = ae9
	goto bP
id:
	aG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	if base.F64_ge(aG, float64(0)) == 0 {
		goto jm
	}
	if base.F64_lt(aG, float64(4.294967296e+09)) != 0 {
		Af = aG
		goto bP
	}
jm:
	if base.F64_ge(aG, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(aG, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	hY = base.I32_trunc_sat_f64_u(base.F64_add(aG, float64(-2.251799813685248e+15)))
jn:
	e5 = base.I64_extend_i32_u(hY) | -2212217395085312
	goto ba
ie:
	p3 = 9221120237041090560
	goto ig
bQ:
	Dm = 0
	hW = Fn3674(m, Dm, 4)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, _consts[132]))
	c2 = hW + Dn
	p4 = base.I64_trunc_sat_f64_u(base.F64_abs(aG))
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = p4
	*(*int32)(unsafe.Add(a, uint32(c2))) = base.F64_lt(aG, float64(0))
	if uint64(p4) < 4294967296 {
		goto jo
	}
	hX = 2
jp:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = hX
	hY = hW
	goto jn
jo:
	hX = 1
	goto jp
bR:
	e6 = p5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ag)) | -2251799813685248
	goto bc
bb:
	afa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	Ag = afa
	goto bR
ih:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto jq
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) != 0 {
		Ag = aH
		goto bR
	}
jq:
	if base.F64_ge(aH, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(aH, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	h1 = base.I32_trunc_sat_f64_u(base.F64_add(aH, float64(-2.251799813685248e+15)))
jr:
	e6 = base.I64_extend_i32_u(h1) | -2212217395085312
	goto bc
ii:
	p8 = 9221120237041090560
	goto ij
bS:
	Do = 0
	hZ = Fn3674(m, Do, 4)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, _consts[132]))
	c3 = hZ + Dp
	p9 = base.I64_trunc_sat_f64_u(base.F64_abs(aH))
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = p9
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.F64_lt(aH, float64(0))
	if uint64(p9) < 4294967296 {
		goto js
	}
	h0 = 2
jt:
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = h0
	h1 = hZ
	goto jr
js:
	h0 = 1
	goto jt
bT:
	e7 = qa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ah)) | -2251799813685248
	goto be
bd:
	afb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	Ah = afb
	goto bT
ik:
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto ju
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		Ah = aI
		goto bT
	}
ju:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	h4 = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
jv:
	e7 = base.I64_extend_i32_u(h4) | -2212217395085312
	goto be
il:
	qd = 9221120237041090560
	goto im
bU:
	Dq = 0
	h2 = Fn3674(m, Dq, 4)
	a = m.M
	Dr = *(*int32)(unsafe.Add(a, _consts[132]))
	c4 = h2 + Dr
	qe = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = qe
	*(*int32)(unsafe.Add(a, uint32(c4))) = base.F64_lt(aI, float64(0))
	if uint64(qe) < 4294967296 {
		goto jw
	}
	h3 = 2
jx:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = h3
	h4 = h2
	goto jv
jw:
	h3 = 1
	goto jx
bV:
	e8 = qf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ai)) | -2251799813685248
	goto bg
bf:
	afc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	Ai = afc
	goto bV
in:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto jy
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		Ai = aJ
		goto bV
	}
jy:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto bW
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto bW
	}
	h7 = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
jz:
	e8 = base.I64_extend_i32_u(h7) | -2212217395085312
	goto bg
io:
	qi = 9221120237041090560
	goto ip
bW:
	Ds = 0
	h5 = Fn3674(m, Ds, 4)
	a = m.M
	Dt = *(*int32)(unsafe.Add(a, _consts[132]))
	c5 = h5 + Dt
	qj = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = qj
	*(*int32)(unsafe.Add(a, uint32(c5))) = base.F64_lt(aJ, float64(0))
	if uint64(qj) < 4294967296 {
		goto jA
	}
	h6 = 2
jB:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = h6
	h7 = h5
	goto jz
jA:
	h6 = 1
	goto jB
bX:
	e9 = qk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Aj)) | -2251799813685248
	goto bi
bh:
	afd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	Aj = afd
	goto bX
iq:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	if base.F64_ge(aK, float64(0)) == 0 {
		goto jC
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		Aj = aK
		goto bX
	}
jC:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto bY
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto bY
	}
	ia = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
jD:
	e9 = base.I64_extend_i32_u(ia) | -2212217395085312
	goto bi
ir:
	qn = 9221120237041090560
	goto is
bY:
	Du = 0
	h8 = Fn3674(m, Du, 4)
	a = m.M
	Dv = *(*int32)(unsafe.Add(a, _consts[132]))
	c6 = h8 + Dv
	qo = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = qo
	*(*int32)(unsafe.Add(a, uint32(c6))) = base.F64_lt(aK, float64(0))
	if uint64(qo) < 4294967296 {
		goto jE
	}
	h9 = 2
jF:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = h9
	ia = h8
	goto jD
jE:
	h9 = 1
	goto jF
bZ:
	fa = qp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ak)) | -2251799813685248
	goto bk
bj:
	afe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	Ak = afe
	goto bZ
it:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	if base.F64_ge(aL, float64(0)) == 0 {
		goto jG
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		Ak = aL
		goto bZ
	}
jG:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto b0
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto b0
	}
	id = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
jH:
	fa = base.I64_extend_i32_u(id) | -2212217395085312
	goto bk
iu:
	qs = 9221120237041090560
	goto iv
b0:
	Dw = 0
	ib = Fn3674(m, Dw, 4)
	a = m.M
	Dx = *(*int32)(unsafe.Add(a, _consts[132]))
	c7 = ib + Dx
	qt = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = qt
	*(*int32)(unsafe.Add(a, uint32(c7))) = base.F64_lt(aL, float64(0))
	if uint64(qt) < 4294967296 {
		goto jI
	}
	ic = 2
jJ:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = ic
	id = ib
	goto jH
jI:
	ic = 1
	goto jJ
b1:
	fb = qu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Al)) | -2251799813685248
	goto bm
bl:
	aff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	Al = aff
	goto b1
iw:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	if base.F64_ge(aM, float64(0)) == 0 {
		goto jK
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		Al = aM
		goto b1
	}
jK:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto b2
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto b2
	}
	ih = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
jL:
	fb = base.I64_extend_i32_u(ih) | -2212217395085312
	goto bm
ix:
	qx = 9221120237041090560
	goto iy
b2:
	Dy = 0
	ie = Fn3674(m, Dy, 4)
	a = m.M
	Dz = *(*int32)(unsafe.Add(a, _consts[132]))
	c8 = ie + Dz
	qy = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = qy
	*(*int32)(unsafe.Add(a, uint32(c8))) = base.F64_lt(aM, float64(0))
	if uint64(qy) < 4294967296 {
		goto jM
	}
	ig = 2
jN:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = ig
	ih = ie
	goto jL
jM:
	ig = 1
	goto jN
h9:
	DE = Fn3696(m, ik, ij)
	a = m.M
	i = DE
	goto ia
b3:
	fc = qF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Am)) | -2251799813685248
	goto aW
aV:
	afk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	Am = afk
	goto b3
hB:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	if base.F64_ge(aN, float64(0)) == 0 {
		goto jO
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		Am = aN
		goto b3
	}
jO:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto b4
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto b4
	}
	io = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
jP:
	fc = base.I64_extend_i32_u(io) | -2212217395085312
	goto aW
hC:
	qI = 9221120237041090560
	goto hD
b4:
	DJ = 0
	im = Fn3674(m, DJ, 4)
	a = m.M
	DK = *(*int32)(unsafe.Add(a, _consts[132]))
	da = im + DK
	qJ = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = qJ
	*(*int32)(unsafe.Add(a, uint32(da))) = base.F64_lt(aN, float64(0))
	if uint64(qJ) < 4294967296 {
		goto jQ
	}
	in = 2
jR:
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = in
	io = im
	goto jP
jQ:
	in = 1
	goto jR
b5:
	fd = qK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(An)) | -2251799813685248
	goto aY
aX:
	afl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	An = afl
	goto b5
hE:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	if base.F64_ge(aO, float64(0)) == 0 {
		goto jS
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		An = aO
		goto b5
	}
jS:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto b6
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto b6
	}
	ir = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
jT:
	fd = base.I64_extend_i32_u(ir) | -2212217395085312
	goto aY
hF:
	qN = 9221120237041090560
	goto hG
b6:
	DL = 0
	ip = Fn3674(m, DL, 4)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[132]))
	db = ip + DM
	qO = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = qO
	*(*int32)(unsafe.Add(a, uint32(db))) = base.F64_lt(aO, float64(0))
	if uint64(qO) < 4294967296 {
		goto jU
	}
	iq = 2
jV:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = iq
	ir = ip
	goto jT
jU:
	iq = 1
	goto jV
b7:
	fe = qP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ao)) | -2251799813685248
	goto a0
aZ:
	afm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	Ao = afm
	goto b7
hH:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	if base.F64_ge(aP, float64(0)) == 0 {
		goto jW
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		Ao = aP
		goto b7
	}
jW:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto b8
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto b8
	}
	iu = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
jX:
	fe = base.I64_extend_i32_u(iu) | -2212217395085312
	goto a0
hI:
	qS = 9221120237041090560
	goto hJ
b8:
	DN = 0
	is = Fn3674(m, DN, 4)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, _consts[132]))
	dc = is + DO
	qT = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = qT
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(aP, float64(0))
	if uint64(qT) < 4294967296 {
		goto jY
	}
	it = 2
jZ:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = it
	iu = is
	goto jX
jY:
	it = 1
	goto jZ
b9:
	ff = qU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ap)) | -2251799813685248
	goto a2
a1:
	afn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	Ap = afn
	goto b9
hK:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto j0
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		Ap = aQ
		goto b9
	}
j0:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto ca
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto ca
	}
	ix = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
j1:
	ff = base.I64_extend_i32_u(ix) | -2212217395085312
	goto a2
hL:
	qX = 9221120237041090560
	goto hM
ca:
	DP = 0
	iv = Fn3674(m, DP, 4)
	a = m.M
	DQ = *(*int32)(unsafe.Add(a, _consts[132]))
	dd = iv + DQ
	qY = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = qY
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(aQ, float64(0))
	if uint64(qY) < 4294967296 {
		goto j2
	}
	iw = 2
j3:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = iw
	ix = iv
	goto j1
j2:
	iw = 1
	goto j3
cb:
	fg = qZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Aq)) | -2251799813685248
	goto a4
a3:
	afo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	Aq = afo
	goto cb
hN:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	if base.F64_ge(aR, float64(0)) == 0 {
		goto j4
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		Aq = aR
		goto cb
	}
j4:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto cc
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto cc
	}
	iA = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
j5:
	fg = base.I64_extend_i32_u(iA) | -2212217395085312
	goto a4
hO:
	q2 = 9221120237041090560
	goto hP
cc:
	DR = 0
	iy = Fn3674(m, DR, 4)
	a = m.M
	DS = *(*int32)(unsafe.Add(a, _consts[132]))
	de = iy + DS
	q3 = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = q3
	*(*int32)(unsafe.Add(a, uint32(de))) = base.F64_lt(aR, float64(0))
	if uint64(q3) < 4294967296 {
		goto j6
	}
	iz = 2
j7:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = iz
	iA = iy
	goto j5
j6:
	iz = 1
	goto j7
cd:
	fh = q4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ar)) | -2251799813685248
	goto a6
a5:
	afp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	Ar = afp
	goto cd
hQ:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	if base.F64_ge(aS, float64(0)) == 0 {
		goto j8
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		Ar = aS
		goto cd
	}
j8:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto ce
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto ce
	}
	iD = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
j9:
	fh = base.I64_extend_i32_u(iD) | -2212217395085312
	goto a6
hR:
	q7 = 9221120237041090560
	goto hS
ce:
	DT = 0
	iB = Fn3674(m, DT, 4)
	a = m.M
	DU = *(*int32)(unsafe.Add(a, _consts[132]))
	df = iB + DU
	q8 = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = q8
	*(*int32)(unsafe.Add(a, uint32(df))) = base.F64_lt(aS, float64(0))
	if uint64(q8) < 4294967296 {
		goto ka
	}
	iC = 2
kb:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = iC
	iD = iB
	goto j9
ka:
	iC = 1
	goto kb
fj:
	if 9218868437227405311 < base.I64_reinterpret_f64(be)&9223372036854775807 {
		iF = 0
		goto kc
	}
	As = float64(4.294967296e+09)
	gO = base.F64_copysign(base.F64_sub(be, base.F64_mul(base.F64_trunc(base.F64_mul(be, float64(2.3283064365386963e-10))), As)), be)
	if base.F64_lt(gO, float64(0)) != 0 {
		goto kd
	}
	At = gO
ke:
	iF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(At))
kc:
	iG = iF
	goto fk
kd:
	At = base.F64_add(gO, As)
	goto ke
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	re = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = re
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = re
	Aw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	Ax = *(*float64)(unsafe.Add(a, uint32(iI)))
	rf = int64(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(iJ) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Aw
	if rf != 1 {
		goto cf
	}
	if iJ&255 != 1 {
		goto cf
	}
	if base.F64_lt(Ax, Aw) == 0 {
		goto k
	}
kf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	iK = c + 9120
	iL = c + 9112
	goto fn
fm:
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = O8
	DZ = Fn3800(m, b+6560, b+6544)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	if 0 < DZ {
		goto k
	}
	goto ap
cf:
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = Pc
	D1 = Fn3800(m, b+6528, b+6512)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	if D1 != -1 {
		goto k
	}
	goto kf
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	rj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rj
	Az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	AA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	rk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = rk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = AA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(iM) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Az
	if rk != 1 {
		goto cg
	}
	if iM&255 != 1 {
		goto cg
	}
	if base.F64_lt(AA, Az) == 0 {
		goto l
	}
kg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	iN = c + 9120
	iO = c + 9112
	goto fp
fo:
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Ph
	D3 = Fn3800(m, b+6496, b+6480)
	a = m.M
	D4 = m.ExcPending
	if D4 != 0 {
		goto a
	}
	if 0 < D3 {
		goto l
	}
	goto aq
cg:
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Pl
	D5 = Fn3800(m, b+6464, b+6448)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	if D5 != -1 {
		goto l
	}
	goto kg
ar:
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	dh = b + 10912
	fj = Pr
	goto at
fq:
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Pq
	D7 = Fn3800(m, b+6432, b+6416)
	a = m.M
	D8 = m.ExcPending
	if D8 != 0 {
		goto a
	}
	if 0 < D7 {
		goto fr
	}
	goto ar
as:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rn
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Px
	dh = b + 11312
	fj = rn
	goto at
fs:
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = Pw
	D9 = Fn3800(m, b+6400, b+6384)
	a = m.M
	Ea = m.ExcPending
	if Ea != 0 {
		goto a
	}
	if 0 < D9 {
		goto ft
	}
	goto as
au:
	rr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = rr
	rs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = rs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = rs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = rr
	Fn537(m, b+13392, l1, b+6336)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	afx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = afx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = rt
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = PI
	Fn971(m, b+13392, l1, b+6320, b+6304, b+6288, b+6272)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = PJ
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = PK
	goto fC
fu:
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = PB
	Eb = Fn3800(m, b+6368, b+6352)
	a = m.M
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	if 0 < Eb {
		goto fv
	}
	goto au
fx:
	if 9218868437227405311 < base.I64_reinterpret_f64(aT)&9223372036854775807 {
		iP = 0
		goto kh
	}
	AE = float64(4.294967296e+09)
	gP = base.F64_copysign(base.F64_sub(aT, base.F64_mul(base.F64_trunc(base.F64_mul(aT, float64(2.3283064365386963e-10))), AE)), aT)
	if base.F64_lt(gP, float64(0)) != 0 {
		goto ki
	}
	AF = gP
kj:
	iP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AF))
kh:
	iQ = iP
	goto fy
ki:
	AF = base.F64_add(gP, AE)
	goto kj
fz:
	AG = float64(1)
	goto fA
fD:
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = PZ
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = P2
	Ei = Fn3800(m, b+6176, b+6160)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	aX = base.B2i32(Ei == -1)
	goto fE
fF:
	if bE&127 != 67 {
		goto kk
	}
	if bD&127 == 67 {
		P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = P3
		P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = P4
		P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = P5
		P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = P6
		Ek = Fn3787(m, b+6144, b+6128)
		a = m.M
		bl = Ek
		goto m
	}
kk:
	if bE != bD&255 {
		bl = 0
		goto m
	}
	bl = base.B2i32(base.I32_trunc_sat_f64_u(gR) == base.I32_trunc_sat_f64_u(gQ))
	goto m
fG:
	if bG&127 != 67 {
		goto kl
	}
	if bF&127 == 67 {
		P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = P7
		P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = P8
		P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = P9
		Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = Qa
		El = Fn3787(m, b+6112, b+6096)
		a = m.M
		bm = El
		goto n
	}
kl:
	if bG != bF&255 {
		bm = 0
		goto n
	}
	bm = base.B2i32(base.I32_trunc_sat_f64_u(gT) == base.I32_trunc_sat_f64_u(gS))
	goto n
av:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+2984)) = 4684078963511787520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	afE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	En = 195
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(afE))+2992)) = uint8(En)
	afF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Fn3723(m, base.I32_trunc_sat_f64_u(afF))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	rE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rE
	Qf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Qf != rE {
		goto km
	}
	afG = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(afG, float64(0)) != 0 {
		goto ch
	}
	dj = b + 10896
	bH = l0
ci:
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(bH))) = Qt
	bI = dj
cj:
	Qu = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	rF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rF
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if Qw != rF {
		goto kn
	}
	afJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if base.F64_gt(afJ, float64(0)) != 0 {
		goto ck
	}
	dk = l0
	bJ = b + 10848
cl:
	QJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = QK
	bK = dk
cm:
	QL = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = QM
	bn = base.I32_trunc_sat_f64_u(AH)
	if g != 7 {
		goto ko
	}
	if bn == 0 {
		goto h
	}
ko:
	QN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if QN != 1 {
		goto cn
	}
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if QO != 1 {
		goto cn
	}
	afM = *(*float64)(unsafe.Add(a, uint32(l0)))
	afN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if base.F64_gt(afM, afN) != 0 {
		goto co
	}
h:
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if SD != 1 {
		goto cp
	}
	SE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if SE != 1 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	afR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	afS = *(*float64)(unsafe.Add(a, uint32(l0)))
	j7 = base.F64_gt(afR, afS)
	if j7 != 0 {
		goto kp
	}
	AU = float64(0)
kq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AU
	if j7 != 0 {
		goto cq
	}
	goto c
fH:
	if di&255 == 0 {
		goto c
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = Qe
	Em = Fn3680(m, b+6080)
	a = m.M
	if Em == 0 {
		goto c
	}
	goto av
ch:
	Qk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Qk != 1 {
		goto cr
	}
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Ql != 1 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	afH = *(*float64)(unsafe.Add(a, uint32(l0)))
	afI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	iT = base.F64_gt(afH, afI)
	if iT != 0 {
		goto kr
	}
	AL = float64(0)
ks:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AL
	if iT != 0 {
		goto cs
	}
	bI = b + 11296
	goto cj
km:
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = Qj
	Eo = Fn3800(m, b+6064, b+6048)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
	if Eo == -1 {
		goto ch
	}
	dj = b + 10896
	bH = l0
	goto ci
cs:
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qr
	iV = b + 11296
	dj = iV
	bH = iV
	goto ci
cr:
	Qm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = Qp
	iU = Fn3800(m, b+6032, b+6016)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	if iU == 1 {
		goto kt
	}
	AM = float64(0)
ku:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AM
	if iU == 1 {
		goto cs
	}
	bI = b + 11296
	goto cj
kr:
	AL = float64(1)
	goto ks
kt:
	AM = float64(1)
	goto ku
ck:
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if QB != 1 {
		goto ct
	}
	QC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if QC != 1 {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	afK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	afL = *(*float64)(unsafe.Add(a, uint32(l0)))
	iW = base.F64_gt(afK, afL)
	if iW != 0 {
		goto kv
	}
	AN = float64(0)
kw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AN
	if iW != 0 {
		goto cu
	}
	bK = b + 11296
	goto cm
kn:
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = QA
	Er = Fn3800(m, b+6000, b+5984)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	if Er == -1 {
		goto ck
	}
	dk = l0
	bJ = b + 10848
	goto cl
cu:
	QH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = QI
	iY = b + 11296
	dk = iY
	bJ = iY
	goto cl
ct:
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = QG
	iX = Fn3800(m, b+5968, b+5952)
	a = m.M
	Et = m.ExcPending
	if Et != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	if iX == 1 {
		goto kx
	}
	AO = float64(0)
ky:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AO
	if iX == 1 {
		goto cu
	}
	bK = b + 11296
	goto cm
kv:
	AN = float64(1)
	goto kw
kx:
	AO = float64(1)
	goto ky
co:
	if aX != 0 {
		goto kz
	}
	AP = float64(159080)
kA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AP
	rG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = rG
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = QT
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 1 < uint64(rH+-1) {
		goto kB
	}
	AQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	AR = float64(0)
	if base.F64_gt(AQ, AR)|base.F64_lt(AQ, AR) == 1 {
		goto cv
	}
cw:
	Sk = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = Sk
	Sl = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Sl
	Fn3806(m, b+13392, b+5248, 84560, 1217456)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = fy
	Fn3806(m, b+13392, b+5232, 135360, 1217528)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tq
	if aX == 0 {
		goto kC
	}
	ts = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4684706509773340672
	fA = ts
	w = float64(159096)
kD:
	ty = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ty
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ty
	x = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	tz = base.I64_extend_i32_u(jN)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tz
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	tA = base.I64_extend_i32_u(jO)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = tA
	tB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = tB
	tC = fA + -1
	if 3 < uint64(tC) {
		goto s
	}
	switch base.I32_wrap_i64(tC) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto kE
	}
	tD = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(tD) {
		goto kF
	}
	tE = tD
kG:
	fB = tE
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = fB
	X = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	tH = tG + -1
	if 3 < uint64(tH) {
		goto t
	}
	switch base.I32_wrap_i64(tH) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto kH
	}
	tI = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(tI) {
		goto kI
	}
	tJ = tI
kJ:
	fC = tJ
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = fC
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	tL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	tM = tL + -1
	if 3 < uint64(tM) {
		goto u
	}
	switch base.I32_wrap_i64(tM) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto kK
	}
	tN = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(tN) {
		goto kL
	}
	tO = tN
kM:
	fD = tO
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = fD
	switch jN + -1 {
	case 0:
		goto kN
	default:
	case 3:
		goto kO
	}
kP:
	fE = tz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = fE
	switch jO + -1 {
	case 0:
		goto kQ
	default:
	case 3:
		goto kR
	}
kS:
	fF = tA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = fF
	Z = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	tX = tW + -1
	if 3 < uint64(tX) {
		goto v
	}
	switch base.I32_wrap_i64(tX) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto kT
	}
	tY = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(tY) {
		goto kU
	}
	tZ = tY
kV:
	fG = tZ
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = fG
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = SA
	Fn2513(m, b+13392, b+5152, b+5136, b+5120, 6, b+9312)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = SC
	goto h
cn:
	QP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = QS
	Eu = Fn3800(m, b+5936, b+5920)
	a = m.M
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	if Eu != 1 {
		goto h
	}
	goto co
kz:
	AP = float64(159056)
	goto kA
cv:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = rI
	Fn3806(m, b+13392, b+5888, 145608, 1217024)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rK
	QW = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = QW
	QX = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = QX
	Fn3806(m, b+13392, b+5872, 84560, 1217096)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = rM
	Fn3806(m, b+13392, b+5856, 135360, 1217168)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rO
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = QY
	if base.I32_wrap_i64(rO) != 6 {
		goto kW
	}
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = Q0
	Fn1927(m, b+9664, b+5696)
	a = m.M
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	if 1 < uint64(rP+-1) {
		goto kX
	}
	AS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	AT = float64(0)
	if base.F64_gt(AS, AT)|base.F64_lt(AS, AT) == 1 {
		goto cD
	}
cE:
	RD = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = RD
	RE = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = RE
	Fn3806(m, b+13392, b+5520, 84560, 1217384)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ti
	if aX == 0 {
		goto kY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4684706509773340672
kZ:
	to = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = to
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	RP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = to
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = RP
	afO = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = afO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	RQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = RQ
	afP = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = afP
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[448])))
	jK = 72
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(jJ<<1)+uint32(_consts[449]))))
	dz = jJ * 12
	bL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[450])))
	Fg = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[451])))
	if uint32(Fg) <= uint32(bL) {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[450]))) = bL + jL
	Fh = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(Fh+int32(uint32(bL)>>4)))) = uint8(jK)
	j = bL
k1:
	bM = f + j
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = j + 16
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = jM
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = RS
	Fn3768(m, j, jM, b+5440)
	a = m.M
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = RU
	Fn3768(m, j, 1, b+5424)
	a = m.M
	RV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = RW
	Fn3768(m, j, 2, b+5408)
	a = m.M
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = RY
	Fn3768(m, j, 3, b+5392)
	a = m.M
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = R0
	Fn3768(m, j, 4, b+5376)
	a = m.M
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = R2
	Fn3768(m, j, 5, b+5360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = base.F64_convert_i32_u(j)
	tp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = tp
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = R7
	Fn1776(m, b+13392, b+5344, b+5328, b+5312)
	a = m.M
	Fj = m.ExcPending
	if Fj != 0 {
		goto a
	}
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = R9
k2:
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Sb
k3:
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = Sh
	Fn2464(m, b+13392, b+5296, b+5280, b+5264)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Sj
	goto h
kB:
	if rH == 0 {
		goto cw
	}
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = QV
	Ew = Fn3680(m, b+5904)
	a = m.M
	if Ew == 0 {
		goto cw
	}
	goto cv
kW:
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = sz
	Fn3806(m, b+13392, b+5840, 86128, 1677536)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = sB
	Rn = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = Rn
	Ro = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = Ro
	Fn3806(m, b+13392, b+5824, 84560, 1677608)
	a = m.M
	EV = m.ExcPending
	if EV != 0 {
		goto a
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = sD
	if aX == 0 {
		goto k4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 4684706509773340672
k5:
	sJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = sJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sJ
	u = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	sK = base.I64_extend_i32_u(jm)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = sK
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = v
	sL = base.I64_extend_i32_u(jn)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sL
	sM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = sM
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	sO = sN + -1
	if 3 < uint64(sO) {
		goto w
	}
	switch base.I32_wrap_i64(sO) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto k6
	}
	sP = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(sP) {
		goto k7
	}
	sQ = sP
k8:
	fr = sQ
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = fr
	T = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	sT = sS + -1
	if 3 < uint64(sT) {
		goto x
	}
	switch base.I32_wrap_i64(sT) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto k9
	}
	sU = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(sU) {
		goto la
	}
	sV = sU
lb:
	fs = sV
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = fs
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	sY = sX + -1
	if 3 < uint64(sY) {
		goto y
	}
	switch base.I32_wrap_i64(sY) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto lc
	}
	sZ = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(sZ) {
		goto ld
	}
	s0 = sZ
le:
	ft = s0
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = ft
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	s2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s3 = s2 + -1
	if 3 < uint64(s3) {
		goto z
	}
	switch base.I32_wrap_i64(s3) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto lf
	}
	s4 = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(s4) {
		goto lg
	}
	s5 = s4
lh:
	fu = s5
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = fu
	switch jm + -1 {
	case 0:
		goto li
	default:
	case 3:
		goto lj
	}
lk:
	fv = sK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = fv
	switch jn + -1 {
	case 0:
		goto ll
	default:
	case 3:
		goto lm
	}
ln:
	fw = sL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = fw
	W = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	te = td + -1
	if 3 < uint64(te) {
		goto A
	}
	switch base.I32_wrap_i64(te) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto lo
	}
	tf = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(tf) {
		goto lp
	}
	tg = tf
lq:
	fx = tg
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = fx
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = RA
	Fn2513(m, b+13392, b+5744, b+5728, b+5712, 7, b+9408)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto a
	}
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = RC
	goto k3
cD:
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = rQ
	Fn3806(m, b+13392, b+5664, 86128, 1217240)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rS
	Q3 = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = Q3
	Q4 = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = Q4
	Fn3806(m, b+13392, b+5648, 84560, 1217312)
	a = m.M
	EC = m.ExcPending
	if EC != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rU
	if aX == 0 {
		goto lr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 4684706509773340672
ls:
	r0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = r0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	s = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = s
	r1 = base.I64_extend_i32_u(iZ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = r0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	t = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = t
	r2 = base.I64_extend_i32_u(i0)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r2
	r3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = r3
	N = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	r5 = r4 + -1
	if 3 < uint64(r5) {
		goto B
	}
	switch base.I32_wrap_i64(r5) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto lt
	}
	r6 = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(r6) {
		goto lu
	}
	r7 = r6
lv:
	fk = r7
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = fk
	O = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	sa = r9 + -1
	if 3 < uint64(sa) {
		goto C
	}
	switch base.I32_wrap_i64(sa) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto lw
	}
	sb = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(sb) {
		goto lx
	}
	sc = sb
ly:
	fl = sc
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = fl
	P = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	sf = se + -1
	if 3 < uint64(sf) {
		goto D
	}
	switch base.I32_wrap_i64(sf) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto lz
	}
	sg = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(sg) {
		goto lA
	}
	sh = sg
lB:
	fm = sh
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = fm
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	sj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	sk = sj + -1
	if 3 < uint64(sk) {
		goto E
	}
	switch base.I32_wrap_i64(sk) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto lC
	}
	sl = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(sl) {
		goto lD
	}
	sm = sl
lE:
	fn = sm
cP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = fn
	switch iZ + -1 {
	case 0:
		goto lF
	default:
	case 3:
		goto lG
	}
lH:
	fo = r1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = fo
	switch i0 + -1 {
	case 0:
		goto lI
	default:
	case 3:
		goto lJ
	}
lK:
	fp = r2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = fp
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	sv = su + -1
	if 3 < uint64(sv) {
		goto F
	}
	switch base.I32_wrap_i64(sv) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto lL
	}
	sw = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(sw) {
		goto lM
	}
	sx = sw
lN:
	fq = sx
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = fq
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = Rk
	Fn2513(m, b+13392, b+5568, b+5552, b+5536, 7, b+9560)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Rm
	goto k2
kX:
	if rP == 0 {
		goto cE
	}
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = Q2
	EA = Fn3680(m, b+5680)
	a = m.M
	if EA == 0 {
		goto cE
	}
	goto cD
lr:
	if uint32(g) < 6 {
		goto G
	}
	if base.B2i32(g == 7)&base.B2i32(bn == 0) != 0 {
		goto G
	}
	if g|128 == 195 {
		goto G
	}
	rW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = rW
	rX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = rX
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = Q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = rX
	Fn1765(m, b+13392, b+5632, b+5616)
	a = m.M
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Q8
lO:
	rY = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = rY
	rZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = rZ
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = Rc
	Fn1710(m, b+13392, b+5600, b+5584)
	a = m.M
	EE = m.ExcPending
	if EE != 0 {
		goto a
	}
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Re
	goto ls
G:
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Ra
	goto lO
B:
	fk = r4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto cM
lt:
	if base.F64_ge(N, float64(0)) == 0 {
		goto lP
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto B
	}
lP:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto cT
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto cT
	}
	i3 = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
lQ:
	fk = base.I64_extend_i32_u(i3) | -2212217395085312
	goto cM
lu:
	r7 = 9221120237041090560
	goto lv
cT:
	EF = 0
	i1 = Fn3674(m, EF, 4)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, _consts[132]))
	dl = i1 + EG
	r8 = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = r8
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.F64_lt(N, float64(0))
	if uint64(r8) < 4294967296 {
		goto lR
	}
	i2 = 2
lS:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = i2
	i3 = i1
	goto lQ
lR:
	i2 = 1
	goto lS
C:
	fl = r9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto cN
lw:
	if base.F64_ge(O, float64(0)) == 0 {
		goto lT
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto C
	}
lT:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto cU
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto cU
	}
	i6 = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
lU:
	fl = base.I64_extend_i32_u(i6) | -2212217395085312
	goto cN
lx:
	sc = 9221120237041090560
	goto ly
cU:
	EH = 0
	i4 = Fn3674(m, EH, 4)
	a = m.M
	EI = *(*int32)(unsafe.Add(a, _consts[132]))
	dm = i4 + EI
	sd = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = sd
	*(*int32)(unsafe.Add(a, uint32(dm))) = base.F64_lt(O, float64(0))
	if uint64(sd) < 4294967296 {
		goto lV
	}
	i5 = 2
lW:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = i5
	i6 = i4
	goto lU
lV:
	i5 = 1
	goto lW
D:
	fm = se<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto cO
lz:
	if base.F64_ge(P, float64(0)) == 0 {
		goto lX
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto D
	}
lX:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto cV
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto cV
	}
	i9 = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
lY:
	fm = base.I64_extend_i32_u(i9) | -2212217395085312
	goto cO
lA:
	sh = 9221120237041090560
	goto lB
cV:
	EJ = 0
	i7 = Fn3674(m, EJ, 4)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, _consts[132]))
	dn = i7 + EK
	si = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = si
	*(*int32)(unsafe.Add(a, uint32(dn))) = base.F64_lt(P, float64(0))
	if uint64(si) < 4294967296 {
		goto lZ
	}
	i8 = 2
l0:
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = i8
	i9 = i7
	goto lY
lZ:
	i8 = 1
	goto l0
E:
	fn = sj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto cP
lC:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto l1
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto E
	}
l1:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto cW
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto cW
	}
	jc = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
l2:
	fn = base.I64_extend_i32_u(jc) | -2212217395085312
	goto cP
lD:
	sm = 9221120237041090560
	goto lE
cW:
	EL = 0
	ja = Fn3674(m, EL, 4)
	a = m.M
	EM = *(*int32)(unsafe.Add(a, _consts[132]))
	do = ja + EM
	sn = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = sn
	*(*int32)(unsafe.Add(a, uint32(do))) = base.F64_lt(Q, float64(0))
	if uint64(sn) < 4294967296 {
		goto l3
	}
	jb = 2
l4:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = jb
	jc = ja
	goto l2
l3:
	jb = 1
	goto l4
lG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto l5
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto lH
	}
l5:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto cX
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto cX
	}
	jf = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
l6:
	fo = base.I64_extend_i32_u(jf) | -2212217395085312
	goto cQ
lF:
	so = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(so) {
		goto l7
	}
	sp = so
l8:
	fo = sp
	goto cQ
l7:
	sp = 9221120237041090560
	goto l8
cX:
	EN = 0
	jd = Fn3674(m, EN, 4)
	a = m.M
	EO = *(*int32)(unsafe.Add(a, _consts[132]))
	dp = jd + EO
	sq = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = sq
	*(*int32)(unsafe.Add(a, uint32(dp))) = base.F64_lt(s, float64(0))
	if uint64(sq) < 4294967296 {
		goto l9
	}
	je = 2
ma:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = je
	jf = jd
	goto l6
l9:
	je = 1
	goto ma
lJ:
	if base.F64_ge(t, float64(0)) == 0 {
		goto mb
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto lK
	}
mb:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto cY
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto cY
	}
	ji = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
mc:
	fp = base.I64_extend_i32_u(ji) | -2212217395085312
	goto cR
lI:
	sr = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(sr) {
		goto md
	}
	ss = sr
me:
	fp = ss
	goto cR
md:
	ss = 9221120237041090560
	goto me
cY:
	EP = 0
	jg = Fn3674(m, EP, 4)
	a = m.M
	EQ = *(*int32)(unsafe.Add(a, _consts[132]))
	dq = jg + EQ
	st = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = st
	*(*int32)(unsafe.Add(a, uint32(dq))) = base.F64_lt(t, float64(0))
	if uint64(st) < 4294967296 {
		goto mf
	}
	jh = 2
mg:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = jh
	ji = jg
	goto mc
mf:
	jh = 1
	goto mg
F:
	fq = su<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto cS
lL:
	if base.F64_ge(R, float64(0)) == 0 {
		goto mh
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto F
	}
mh:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto cZ
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto cZ
	}
	jl = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
mi:
	fq = base.I64_extend_i32_u(jl) | -2212217395085312
	goto cS
lM:
	sx = 9221120237041090560
	goto lN
cZ:
	ER = 0
	jj = Fn3674(m, ER, 4)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, _consts[132]))
	dr = jj + ES
	sy = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = sy
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.F64_lt(R, float64(0))
	if uint64(sy) < 4294967296 {
		goto mj
	}
	jk = 2
mk:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = jk
	jl = jj
	goto mi
mj:
	jk = 1
	goto mk
k4:
	if uint32(g) < 6 {
		goto H
	}
	if base.B2i32(g == 7)&base.B2i32(bn == 0) != 0 {
		goto H
	}
	if g|128 == 195 {
		goto H
	}
	sF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = sF
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = Rq
	sG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = sF
	Fn1765(m, b+10720, b+5808, b+5792)
	a = m.M
	EW = m.ExcPending
	if EW != 0 {
		goto a
	}
ml:
	sH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = sH
	sI = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = sH
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = Ru
	Fn1710(m, b+10736, b+5776, b+5760)
	a = m.M
	EX = m.ExcPending
	if EX != 0 {
		goto a
	}
	goto k5
H:
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Rs
	goto ml
w:
	fr = sN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto cF
k6:
	if base.F64_ge(S, float64(0)) == 0 {
		goto mm
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto w
	}
mm:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto c0
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto c0
	}
	jq = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
mn:
	fr = base.I64_extend_i32_u(jq) | -2212217395085312
	goto cF
k7:
	sQ = 9221120237041090560
	goto k8
c0:
	EY = 0
	jo = Fn3674(m, EY, 4)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, _consts[132]))
	ds = jo + EZ
	sR = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = sR
	*(*int32)(unsafe.Add(a, uint32(ds))) = base.F64_lt(S, float64(0))
	if uint64(sR) < 4294967296 {
		goto mo
	}
	jp = 2
mp:
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = jp
	jq = jo
	goto mn
mo:
	jp = 1
	goto mp
x:
	fs = sS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto cG
k9:
	if base.F64_ge(T, float64(0)) == 0 {
		goto mq
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto x
	}
mq:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto c1
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto c1
	}
	jt = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
mr:
	fs = base.I64_extend_i32_u(jt) | -2212217395085312
	goto cG
la:
	sV = 9221120237041090560
	goto lb
c1:
	E0 = 0
	jr = Fn3674(m, E0, 4)
	a = m.M
	E1 = *(*int32)(unsafe.Add(a, _consts[132]))
	dt = jr + E1
	sW = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = sW
	*(*int32)(unsafe.Add(a, uint32(dt))) = base.F64_lt(T, float64(0))
	if uint64(sW) < 4294967296 {
		goto ms
	}
	js = 2
mt:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = js
	jt = jr
	goto mr
ms:
	js = 1
	goto mt
y:
	ft = sX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto cH
lc:
	if base.F64_ge(U, float64(0)) == 0 {
		goto mu
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto y
	}
mu:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto c2
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto c2
	}
	jw = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
mv:
	ft = base.I64_extend_i32_u(jw) | -2212217395085312
	goto cH
ld:
	s0 = 9221120237041090560
	goto le
c2:
	E2 = 0
	ju = Fn3674(m, E2, 4)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, _consts[132]))
	du = ju + E3
	s1 = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = s1
	*(*int32)(unsafe.Add(a, uint32(du))) = base.F64_lt(U, float64(0))
	if uint64(s1) < 4294967296 {
		goto mw
	}
	jv = 2
mx:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = jv
	jw = ju
	goto mv
mw:
	jv = 1
	goto mx
z:
	fu = s2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto cI
lf:
	if base.F64_ge(V, float64(0)) == 0 {
		goto my
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto z
	}
my:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto c3
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto c3
	}
	jz = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
mz:
	fu = base.I64_extend_i32_u(jz) | -2212217395085312
	goto cI
lg:
	s5 = 9221120237041090560
	goto lh
c3:
	E4 = 0
	jx = Fn3674(m, E4, 4)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, _consts[132]))
	dv = jx + E5
	s6 = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = s6
	*(*int32)(unsafe.Add(a, uint32(dv))) = base.F64_lt(V, float64(0))
	if uint64(s6) < 4294967296 {
		goto mA
	}
	jy = 2
mB:
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = jy
	jz = jx
	goto mz
mA:
	jy = 1
	goto mB
lj:
	if base.F64_ge(u, float64(0)) == 0 {
		goto mC
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto lk
	}
mC:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto c4
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto c4
	}
	jC = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
mD:
	fv = base.I64_extend_i32_u(jC) | -2212217395085312
	goto cJ
li:
	s7 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(s7) {
		goto mE
	}
	s8 = s7
mF:
	fv = s8
	goto cJ
mE:
	s8 = 9221120237041090560
	goto mF
c4:
	E6 = 0
	jA = Fn3674(m, E6, 4)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, _consts[132]))
	dw = jA + E7
	s9 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = s9
	*(*int32)(unsafe.Add(a, uint32(dw))) = base.F64_lt(u, float64(0))
	if uint64(s9) < 4294967296 {
		goto mG
	}
	jB = 2
mH:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = jB
	jC = jA
	goto mD
mG:
	jB = 1
	goto mH
lm:
	if base.F64_ge(v, float64(0)) == 0 {
		goto mI
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto ln
	}
mI:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto c5
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto c5
	}
	jF = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
mJ:
	fw = base.I64_extend_i32_u(jF) | -2212217395085312
	goto cK
ll:
	ta = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(ta) {
		goto mK
	}
	tb = ta
mL:
	fw = tb
	goto cK
mK:
	tb = 9221120237041090560
	goto mL
c5:
	E8 = 0
	jD = Fn3674(m, E8, 4)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, _consts[132]))
	dx = jD + E9
	tc = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = tc
	*(*int32)(unsafe.Add(a, uint32(dx))) = base.F64_lt(v, float64(0))
	if uint64(tc) < 4294967296 {
		goto mM
	}
	jE = 2
mN:
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = jE
	jF = jD
	goto mJ
mM:
	jE = 1
	goto mN
A:
	fx = td<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto cL
lo:
	if base.F64_ge(W, float64(0)) == 0 {
		goto mO
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto A
	}
mO:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto c6
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto c6
	}
	jI = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
mP:
	fx = base.I64_extend_i32_u(jI) | -2212217395085312
	goto cL
lp:
	tg = 9221120237041090560
	goto lq
c6:
	Fa = 0
	jG = Fn3674(m, Fa, 4)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, _consts[132]))
	dy = jG + Fb
	th = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = th
	*(*int32)(unsafe.Add(a, uint32(dy))) = base.F64_lt(W, float64(0))
	if uint64(th) < 4294967296 {
		goto mQ
	}
	jH = 2
mR:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = jH
	jI = jG
	goto mP
mQ:
	jH = 1
	goto mR
kY:
	if uint32(g) < 6 {
		goto I
	}
	if base.B2i32(g == 7)&base.B2i32(bn == 0) != 0 {
		goto I
	}
	if g|128 == 195 {
		goto I
	}
	tk = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = tk
	tl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = tl
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = RG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = tk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = tl
	Fn1765(m, b+13392, b+5504, b+5488)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = RI
mS:
	tm = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = tm
	tn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = tn
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = RM
	Fn1710(m, b+13392, b+5472, b+5456)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = RO
	goto kZ
I:
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = RK
	goto mS
k0:
	Fi = Fn3696(m, jL, jK)
	a = m.M
	j = Fi
	goto k1
kC:
	if uint32(g) < 6 {
		goto J
	}
	if base.B2i32(g == 7)&base.B2i32(bn == 0) != 0 {
		goto J
	}
	if g|128 == 195 {
		goto J
	}
	tt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = tt
	tu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = tu
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = Sn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = tu
	Fn1765(m, b+13392, b+5216, b+5200)
	a = m.M
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Sp
mT:
	tv = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = tv
	tw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = tw
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = St
	Fn1710(m, b+13392, b+5184, b+5168)
	a = m.M
	Fo = m.ExcPending
	if Fo != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tx
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Su
	afQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	fA = tx
	w = afQ
	goto kD
J:
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Sr
	goto mT
s:
	fB = fA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto cx
kE:
	if base.F64_ge(w, float64(0)) == 0 {
		goto mU
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto s
	}
mU:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto c7
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto c7
	}
	jR = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
mV:
	fB = base.I64_extend_i32_u(jR) | -2212217395085312
	goto cx
kF:
	tE = 9221120237041090560
	goto kG
c7:
	Fp = 0
	jP = Fn3674(m, Fp, 4)
	a = m.M
	Fq = *(*int32)(unsafe.Add(a, _consts[132]))
	dA = jP + Fq
	tF = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = tF
	*(*int32)(unsafe.Add(a, uint32(dA))) = base.F64_lt(w, float64(0))
	if uint64(tF) < 4294967296 {
		goto mW
	}
	jQ = 2
mX:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = jQ
	jR = jP
	goto mV
mW:
	jQ = 1
	goto mX
t:
	fC = tG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto cy
kH:
	if base.F64_ge(X, float64(0)) == 0 {
		goto mY
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto t
	}
mY:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto c8
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto c8
	}
	jU = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
mZ:
	fC = base.I64_extend_i32_u(jU) | -2212217395085312
	goto cy
kI:
	tJ = 9221120237041090560
	goto kJ
c8:
	Fr = 0
	jS = Fn3674(m, Fr, 4)
	a = m.M
	Fs = *(*int32)(unsafe.Add(a, _consts[132]))
	dB = jS + Fs
	tK = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = tK
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.F64_lt(X, float64(0))
	if uint64(tK) < 4294967296 {
		goto m0
	}
	jT = 2
m1:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = jT
	jU = jS
	goto mZ
m0:
	jT = 1
	goto m1
u:
	fD = tL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto cz
kK:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto m2
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto u
	}
m2:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto c9
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto c9
	}
	jX = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
m3:
	fD = base.I64_extend_i32_u(jX) | -2212217395085312
	goto cz
kL:
	tO = 9221120237041090560
	goto kM
c9:
	Ft = 0
	jV = Fn3674(m, Ft, 4)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, _consts[132]))
	dC = jV + Fu
	tP = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = tP
	*(*int32)(unsafe.Add(a, uint32(dC))) = base.F64_lt(Y, float64(0))
	if uint64(tP) < 4294967296 {
		goto m4
	}
	jW = 2
m5:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = jW
	jX = jV
	goto m3
m4:
	jW = 1
	goto m5
kO:
	if base.F64_ge(x, float64(0)) == 0 {
		goto m6
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto kP
	}
m6:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto da
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto da
	}
	j0 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
m7:
	fE = base.I64_extend_i32_u(j0) | -2212217395085312
	goto cA
kN:
	tQ = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(tQ) {
		goto m8
	}
	tR = tQ
m9:
	fE = tR
	goto cA
m8:
	tR = 9221120237041090560
	goto m9
da:
	Fv = 0
	jY = Fn3674(m, Fv, 4)
	a = m.M
	Fw = *(*int32)(unsafe.Add(a, _consts[132]))
	dD = jY + Fw
	tS = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = tS
	*(*int32)(unsafe.Add(a, uint32(dD))) = base.F64_lt(x, float64(0))
	if uint64(tS) < 4294967296 {
		goto na
	}
	jZ = 2
nb:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = jZ
	j0 = jY
	goto m7
na:
	jZ = 1
	goto nb
kR:
	if base.F64_ge(y, float64(0)) == 0 {
		goto nc
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto kS
	}
nc:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto db
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto db
	}
	j3 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
nd:
	fF = base.I64_extend_i32_u(j3) | -2212217395085312
	goto cB
kQ:
	tT = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(tT) {
		goto ne
	}
	tU = tT
nf:
	fF = tU
	goto cB
ne:
	tU = 9221120237041090560
	goto nf
db:
	Fx = 0
	j1 = Fn3674(m, Fx, 4)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, _consts[132]))
	dE = j1 + Fy
	tV = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = tV
	*(*int32)(unsafe.Add(a, uint32(dE))) = base.F64_lt(y, float64(0))
	if uint64(tV) < 4294967296 {
		goto ng
	}
	j2 = 2
nh:
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = j2
	j3 = j1
	goto nd
ng:
	j2 = 1
	goto nh
v:
	fG = tW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto cC
kT:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto ni
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto v
	}
ni:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto dc
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto dc
	}
	j6 = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
nj:
	fG = base.I64_extend_i32_u(j6) | -2212217395085312
	goto cC
kU:
	tZ = 9221120237041090560
	goto kV
dc:
	Fz = 0
	j4 = Fn3674(m, Fz, 4)
	a = m.M
	FA = *(*int32)(unsafe.Add(a, _consts[132]))
	dF = j4 + FA
	t0 = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = t0
	*(*int32)(unsafe.Add(a, uint32(dF))) = base.F64_lt(Z, float64(0))
	if uint64(t0) < 4294967296 {
		goto nk
	}
	j5 = 2
nl:
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = j5
	j6 = j4
	goto nj
nk:
	j5 = 1
	goto nl
cq:
	if bl == 0 {
		goto nm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4680548431674998784
nn:
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = SN
	if bm == 0 {
		goto no
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4684708433918689280
	fH = rD
np:
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = SY
	kd = int32(*(*uint8)(unsafe.Add(a, _consts[753])))
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(kd<<1)+uint32(_consts[449]))))
	dG = kd * 12
	bN = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[450])))
	FG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[451])))
	if uint32(FG) <= uint32(bN) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[450]))) = bN + ke
	FH = *(*int32)(unsafe.Add(a, _consts[452]))
	FI = 72
	*(*uint8)(unsafe.Add(a, uint32(FH+int32(uint32(bN)>>4)))) = uint8(FI)
	bo = bN
nr:
	FK = 0
	kf = *(*int32)(unsafe.Add(a, _consts[132]))
	bO = kf + bo
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = FK
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 4
	kg = bo + 16
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = kg
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	base.MemoryFill(m, kf+kg, int32(0), int32(32))
	dH = f + bo
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(bo)
	if fH != 0 {
		goto ns
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 0
dd:
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if ua != 0 {
		goto nt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
de:
	uh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uh
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = TK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	TL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = TM
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	A3 = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	ui = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.I64_extend_i32_u(kJ) & ui
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uh
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	A4 = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.I64_extend_i32_u(kK) & ui
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = TN
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = TO
	kL = 4
	Fn1511(m, b+13392, kL)
	a = m.M
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = TQ
	afZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	k = f + base.I32_trunc_sat_f64_u(afZ)
	af0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = af0
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = A3
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(TR)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = A4
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(kJ)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(kK)
	af1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = af1
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(TS)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(kL)
	kM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[754])))
	if kM != 0 {
		goto nu
	}
	Gn = Fn3774(m, 159296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = base.F64_convert_i32_u(Gn)
	uj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = uj
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = TV
	Fn2020(m, b+13392, b+4704, 1067840, b+4688)
	a = m.M
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
nv:
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = TX
	Fn1511(m, b+13392, 2)
	a = m.M
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TZ
	af2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	b1 = f + base.I32_trunc_sat_f64_u(af2)
	af3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b1)+24)) = af3
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(b1)+16)) = uint8(T0)
	Gp = 1
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(Gp)
	kN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[760])))
	if kN != 0 {
		goto nw
	}
	Gq = Fn3774(m, 159344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = base.F64_convert_i32_u(Gq)
	uk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = uk
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = T3
	Fn2020(m, b+13392, b+4672, 1067912, b+4656)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
nx:
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = T5
	kO = 3
	Fn1511(m, b+11040, kO)
	a = m.M
	af4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	av = f + base.I32_trunc_sat_f64_u(af4)
	af5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(av)+24)) = af5
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(av)+16)) = uint8(T6)
	af6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(av)+32)) = af6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(av)+17)) = uint8(T7)
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(av)+18)) = uint8(T8)
	af7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(av)+40)) = af7
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[766])))
	if kP != 0 {
		goto ny
	}
	Gs = Fn3774(m, 159368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = base.F64_convert_i32_u(Gs)
	ul = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = ul
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = Ub
	Fn2020(m, b+13392, b+4640, 1067984, b+4624)
	a = m.M
	Gt = m.ExcPending
	if Gt != 0 {
		goto a
	}
nz:
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ud
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 1 < uint64(um+-1) {
		goto nA
	}
	A5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	A6 = float64(0)
	if base.F64_gt(A5, A6)|base.F64_lt(A5, A6) == 1 {
		goto df
	}
dg:
	Ve = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Ve
	Vf = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Vf
	Fn3806(m, b+13392, b+4144, 92344, 1218032)
	a = m.M
	GL = m.ExcPending
	if GL != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = fI
	Fn3806(m, b+13392, b+4128, 140752, 1218104)
	a = m.M
	GM = m.ExcPending
	if GM != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = fK
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = Vg
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Vl
	Fn2469(m, b+13392, b+4112, b+4096, b+4080, b+4064)
	a = m.M
	GN = m.ExcPending
	if GN != 0 {
		goto a
	}
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Vn
nB:
	Vo = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Vo
	Vp = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Vp
	Fn3806(m, b+13392, b+4048, 92344, 1218176)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fM
	Fn3806(m, b+13392, b+4032, 159408, 1218248)
	a = m.M
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fO
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Vt
	Fn2464(m, b+13392, b+4016, b+4000, b+3984)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	goto c
cp:
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = SI
	j8 = Fn3800(m, b+5104, b+5088)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	if j8 == 1 {
		goto nC
	}
	AV = float64(0)
nD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AV
	if j8 != 1 {
		goto c
	}
	goto cq
kp:
	AU = float64(1)
	goto kq
nC:
	AV = float64(1)
	goto nD
nm:
	t1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t1 == 1 {
		j9 = l3
		goto nE
	}
	SJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = SK
	Fn1523(m, b+13392, b+5072)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	j9 = b + 13392
nE:
	bf = *(*float64)(unsafe.Add(a, uint32(j9)))
	if base.F64_lt(base.F64_abs(bf), float64(9.223372036854776e+18)) == 0 {
		goto nF
	}
	kb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
nG:
	AY = float64(155576)
	afT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(afT, base.F64_convert_i32_u(kb&738197653)) != 0 {
		goto nH
	}
	AZ = float64(159128)
nI:
	if t1 != 1 {
		goto nJ
	}
	A0 = AZ
nK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A0
	t2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = t2
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = SL
	goto nn
nF:
	if 9218868437227405311 < base.I64_reinterpret_f64(bf)&9223372036854775807 {
		ka = 0
		goto nL
	}
	AW = float64(4.294967296e+09)
	gV = base.F64_copysign(base.F64_sub(bf, base.F64_mul(base.F64_trunc(base.F64_mul(bf, float64(2.3283064365386963e-10))), AW)), bf)
	if base.F64_lt(gV, float64(0)) != 0 {
		goto nM
	}
	AX = gV
nN:
	ka = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AX))
nL:
	kb = ka
	goto nG
nM:
	AX = base.F64_add(gV, AW)
	goto nN
nH:
	AZ = AY
	goto nI
nJ:
	A0 = AY
	goto nK
no:
	afU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if base.F64_eq(afU, float64(0)) != 0 {
		goto nO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4684709258552410112
nP:
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	fH = SW
	goto np
nO:
	if iS&255 == 1 {
		A1 = AJ
		goto nQ
	}
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = SP
	Fn1523(m, b+13392, b+5056)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto a
	}
	afV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	A1 = afV
nQ:
	SQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if SQ == 1 {
		kc = l0
		goto nR
	}
	SR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = SS
	Fn1523(m, b+13376, b+5040)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	kc = b + 13376
nR:
	afW = *(*float64)(unsafe.Add(a, uint32(kc)))
	if base.F64_gt(base.F64_sub(A1, afW), float64(5)) != 0 {
		goto nS
	}
	A2 = float64(159224)
nT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = A2
	t3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t3
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ST
	goto nP
nS:
	A2 = float64(159200)
	goto nT
nq:
	FJ = Fn3696(m, ke, 72)
	a = m.M
	bo = FJ
	goto nr
ns:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	afX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	kh = base.B2i32(fH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(afX) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(kh)
	if kh != 1 {
		goto dd
	}
	FL = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if FL == 0 {
		goto nU
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = t5
	t6 = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = t6
	t7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = t7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = t7
	Fn1777(m, b+13392, b+5024, b+5008, -378767545)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = S0
	FN = 2
	ki = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ki<<1)+uint32(_consts[449]))))
	dI = ki * 12
	bP = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[450])))
	FO = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[451])))
	if uint32(FO) <= uint32(bP) {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[450]))) = bP + kj
	FP = *(*int32)(unsafe.Add(a, _consts[452]))
	FQ = 72
	*(*uint8)(unsafe.Add(a, uint32(FP+int32(uint32(bP)>>4)))) = uint8(FQ)
	aY = bP
nW:
	kk = 0
	FS = *(*int32)(unsafe.Add(a, _consts[132]))
	bQ = FS + aY
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = kk
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = FN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aY + 16
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kk
	kl = f + aY
	km = 1
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	*(*int64)(unsafe.Add(a, uint32(kl)+16)) = -536561674195448
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = S2
	Fn3768(m, aY, km, b+4992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(aY)
	t8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = t8
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = S7
	Fn2464(m, b+13392, b+4976, b+4960, b+4944)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = S9
nX:
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Tk
	goto dd
nU:
	FU = 2
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(kn<<1)+uint32(_consts[449]))))
	dJ = kn * 12
	bR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[450])))
	FV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[451])))
	if uint32(FV) <= uint32(bR) {
		goto nY
	}
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[450]))) = bR + ko
	FW = *(*int32)(unsafe.Add(a, _consts[452]))
	FX = 72
	*(*uint8)(unsafe.Add(a, uint32(FW+int32(uint32(bR)>>4)))) = uint8(FX)
	aZ = bR
nZ:
	kp = 0
	FZ = *(*int32)(unsafe.Add(a, _consts[132]))
	bS = FZ + aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = kp
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = FU
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aZ + 16
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp
	kq = f + aZ
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(kq))) = dK
	*(*int64)(unsafe.Add(a, uint32(kq)+16)) = -536561674195448
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = Tb
	Fn3768(m, aZ, dK, b+4928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(aZ)
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	ks = 72
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<(uint(dK)%32))+uint32(_consts[449]))))
	dL = kr * 12
	bT = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[450])))
	F0 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[451])))
	if uint32(F0) <= uint32(bT) {
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[450]))) = bT + kt
	F1 = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(F1+int32(uint32(bT)>>4)))) = uint8(ks)
	bp = bT
n1:
	bU = f + bp
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bp + 16
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = ku
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Td
	Fn3768(m, bp, ku, b+4912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = base.F64_convert_i32_u(bp)
	t9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = t9
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = Tg
	Fn1774(m, b+13392, b+4896, b+4880)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ti
	goto nX
nV:
	FR = Fn3696(m, kj, 72)
	a = m.M
	aY = FR
	goto nW
nY:
	FY = Fn3696(m, ko, 72)
	a = m.M
	aZ = FY
	goto nZ
n0:
	F2 = Fn3696(m, kt, ks)
	a = m.M
	bp = F2
	goto n1
nt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	afY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	kv = base.B2i32(ua != 7) | base.B2i32(base.I32_trunc_sat_f64_u(afY) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(kv)
	if kv != 1 {
		goto de
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if F4 == 0 {
		goto n2
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uc
	ud = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ud
	ue = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = ue
	Fn1777(m, b+13392, b+4864, b+4848, -378767545)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Tm
	F6 = 2
	kw = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(kw<<1)+uint32(_consts[449]))))
	dM = kw * 12
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[450])))
	F7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[451])))
	if uint32(F7) <= uint32(bV) {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[450]))) = bV + kx
	F8 = *(*int32)(unsafe.Add(a, _consts[452]))
	F9 = 72
	*(*uint8)(unsafe.Add(a, uint32(F8+int32(uint32(bV)>>4)))) = uint8(F9)
	a0 = bV
n4:
	ky = 0
	Gb = *(*int32)(unsafe.Add(a, _consts[132]))
	bW = Gb + a0
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = ky
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = F6
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = a0 + 16
	*(*int32)(unsafe.Add(a, uint32(bW))) = ky
	kz = f + a0
	kA = 1
	*(*int32)(unsafe.Add(a, uint32(kz))) = kA
	*(*int64)(unsafe.Add(a, uint32(kz)+16)) = -536561674195424
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = To
	Fn3768(m, a0, kA, b+4832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(a0)
	uf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = uf
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = Tt
	Fn2464(m, b+13392, b+4816, b+4800, b+4784)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Tv
n5:
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = TG
	goto de
n2:
	Gd = 2
	kB = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(kB<<1)+uint32(_consts[449]))))
	dN = kB * 12
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[450])))
	Ge = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[451])))
	if uint32(Ge) <= uint32(bX) {
		goto n6
	}
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[450]))) = bX + kC
	Gf = *(*int32)(unsafe.Add(a, _consts[452]))
	Gg = 72
	*(*uint8)(unsafe.Add(a, uint32(Gf+int32(uint32(bX)>>4)))) = uint8(Gg)
	a1 = bX
n7:
	kD = 0
	Gi = *(*int32)(unsafe.Add(a, _consts[132]))
	bY = Gi + a1
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = kD
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = Gd
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = a1 + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = kD
	kE = f + a1
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(kE))) = dO
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = -536561674195424
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = Tx
	Fn3768(m, a1, dO, b+4768)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(a1)
	kF = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	kG = 72
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(kF<<(uint(dO)%32))+uint32(_consts[449]))))
	dP = kF * 12
	bZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[450])))
	Gj = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[451])))
	if uint32(Gj) <= uint32(bZ) {
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[450]))) = bZ + kH
	Gk = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(Gk+int32(uint32(bZ)>>4)))) = uint8(kG)
	bq = bZ
n9:
	b0 = f + bq
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bq + 16
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = kI
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = Tz
	Fn3768(m, bq, kI, b+4752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = base.F64_convert_i32_u(bq)
	ug = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = ug
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = TC
	Fn1774(m, b+13392, b+4736, b+4720)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = TE
	goto n5
n3:
	Ga = Fn3696(m, kx, 72)
	a = m.M
	a0 = Ga
	goto n4
n6:
	Gh = Fn3696(m, kC, 72)
	a = m.M
	a1 = Gh
	goto n7
n8:
	Gl = Fn3696(m, kH, kG)
	a = m.M
	bq = Gl
	goto n9
nu:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(kM)
	goto nv
nw:
	*(*uint16)(unsafe.Add(a, uint32(b1)+6)) = uint16(kN)
	goto nx
ny:
	*(*uint16)(unsafe.Add(a, uint32(av)+6)) = uint16(kP)
	goto nz
df:
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = un
	Fn3806(m, b+10992, b+4592, 145608, 1217600)
	a = m.M
	Gv = m.ExcPending
	if Gv != 0 {
		goto a
	}
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Uh
	Ui = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = Ui
	Uj = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = Uj
	Fn3806(m, b+10960, b+4576, 92344, 1217672)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = Ul
	Fn3806(m, b+13392, b+4560, 140752, 1217744)
	a = m.M
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = up
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Um
	if base.I32_wrap_i64(up) != 6 {
		goto oa
	}
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = Uo
	Fn1927(m, b+9184, b+4432)
	a = m.M
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	if 1 < uint64(uq+-1) {
		goto ob
	}
	A7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	A8 = float64(0)
	if base.F64_gt(A7, A8)|base.F64_lt(A7, A8) == 1 {
		goto dh
	}
di:
	UT = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = UT
	UU = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = UU
	Fn3806(m, b+10752, b+4288, 92344, 1217960)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	kR = 72
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(kQ<<1)+uint32(_consts[449]))))
	dQ = kQ * 12
	b2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[450])))
	GG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[451])))
	if uint32(GG) <= uint32(b2) {
		goto oc
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[450]))) = b2 + kS
	GH = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(GH+int32(uint32(b2)>>4)))) = uint8(kR)
	a2 = b2
od:
	b3 = f + a2
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = a2 + 16
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = UW
	Fn3768(m, a2, kT, b+4272)
	a = m.M
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = UY
	Fn3768(m, a2, 1, b+4256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = base.F64_convert_i32_u(a2)
	ux = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = ux
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = U0
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = U3
	Fn1776(m, b+13392, b+4240, b+4224, b+4208)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = U5
oe:
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = U7
of:
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Va
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = Vd
	Fn2464(m, b+11024, b+4192, b+4176, b+4160)
	a = m.M
	GK = m.ExcPending
	if GK != 0 {
		goto a
	}
	goto nB
nA:
	if um == 0 {
		goto dg
	}
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = Uf
	Gu = Fn3680(m, b+4608)
	a = m.M
	if Gu == 0 {
		goto dg
	}
	goto df
oa:
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = uv
	Fn3806(m, b+10672, b+4544, 86128, 1677680)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = UG
	UH = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = UH
	UI = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = UI
	Fn3806(m, b+10640, b+4528, 92344, 1677752)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = UR
	US = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = US
	Fn3633(m, b+10928, b+4512, b+4496, b+4480, b+4464, b+4448)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	goto of
dh:
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = ur
	Fn3806(m, b+13392, b+4400, 86128, 1217816)
	a = m.M
	Gz = m.ExcPending
	if Gz != 0 {
		goto a
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = uu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ut
	Ur = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = Ur
	Us = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = Us
	Fn3806(m, b+10704, b+4384, 92344, 1217888)
	a = m.M
	GA = m.ExcPending
	if GA != 0 {
		goto a
	}
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = UC
	Fn3633(m, b+13392, b+4368, b+4352, b+4336, b+4320, b+4304)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = UE
	goto oe
ob:
	if uq == 0 {
		goto di
	}
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = Uq
	Gy = Fn3680(m, b+4416)
	a = m.M
	if Gy == 0 {
		goto di
	}
	goto dh
oc:
	GI = Fn3696(m, kS, kR)
	a = m.M
	a2 = GI
	goto od
fK:
	if 9218868437227405311 < base.I64_reinterpret_f64(bg)&9223372036854775807 {
		kW = 0
		goto og
	}
	Ba = float64(4.294967296e+09)
	gW = base.F64_copysign(base.F64_sub(bg, base.F64_mul(base.F64_trunc(base.F64_mul(bg, float64(2.3283064365386963e-10))), Ba)), bg)
	if base.F64_lt(gW, float64(0)) != 0 {
		goto oh
	}
	Bb = gW
oi:
	kW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bb))
og:
	kX = kW
	goto fL
oh:
	Bb = base.F64_add(gW, Ba)
	goto oi
dj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	VI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = VI
	agf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = agf
	goto fO
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	uF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uF
	Be = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	uG = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(dU) & uG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(k0) & uG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Be
	if dU&255 != 1 {
		goto dk
	}
	if k0&255 != 1 {
		goto dk
	}
	if base.F64_lt(gX, Be) == 0 {
		goto dl
	}
	goto dj
fN:
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = VD
	GU = Fn3800(m, b+3920, b+3904)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	Bd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	if 0 < GU {
		dV = kZ
		gY = Bd
		goto ay
	}
	dU = kZ
	gX = Bd
	goto ax
dl:
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	age = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	dV = GY
	gY = age
	goto ay
dk:
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = VH
	GW = Fn3800(m, b+3888, b+3872)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	if GW == -1 {
		goto dj
	}
	goto dl
dm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	VT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = VT
	agh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = agh
	goto fQ
az:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	uJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uJ
	Bg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	uK = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(dW) & uK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(k3) & uK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Bg
	if dW&255 != 1 {
		goto dn
	}
	if k3&255 != 1 {
		goto dn
	}
	if base.F64_lt(gZ, Bg) == 0 {
		goto do
	}
	goto dm
fP:
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = VL
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = VO
	GZ = Fn3800(m, b+3856, b+3840)
	a = m.M
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	Bf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	if 0 < GZ {
		dX = k2
		g0 = Bf
		goto aA
	}
	dW = k2
	gZ = Bf
	goto az
do:
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))))
	agg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	dX = G4
	g0 = agg
	goto aA
dn:
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = VS
	G2 = Fn3800(m, b+3824, b+3808)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	if G2 == -1 {
		goto dm
	}
	goto do
dp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	V4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = V4
	agj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = agj
	goto fS
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	uN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uN
	Bi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	uO = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(dY) & uO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = base.I64_extend_i32_u(k6) & uO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Bi
	if dY&255 != 1 {
		goto dq
	}
	if k6&255 != 1 {
		goto dq
	}
	if base.F64_lt(g1, Bi) == 0 {
		goto dr
	}
	goto dp
fR:
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = VZ
	G5 = Fn3800(m, b+3792, b+3776)
	a = m.M
	G6 = m.ExcPending
	if G6 != 0 {
		goto a
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	Bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	if 0 < G5 {
		dZ = k5
		g2 = Bh
		goto aC
	}
	dY = k5
	g1 = Bh
	goto aB
dr:
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	agi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	dZ = G9
	g2 = agi
	goto aC
dq:
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = V3
	G7 = Fn3800(m, b+3760, b+3744)
	a = m.M
	G8 = m.ExcPending
	if G8 != 0 {
		goto a
	}
	if G7 == -1 {
		goto dp
	}
	goto dr
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uR
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if Wa != uR {
		goto oj
	}
	agl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.F64_ge(agl, float64(0)) != 0 {
		goto ds
	}
ok:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	Wh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Wh
	agm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = agm
	br = b + 11152
	goto o
fT:
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = V8
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = V9
	Ha = Fn3800(m, b+3728, b+3712)
	a = m.M
	Hb = m.ExcPending
	if Hb != 0 {
		goto a
	}
	if 1 <= Ha {
		goto aD
	}
	br = b + 11184
	goto o
ds:
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Wg
	br = b + 11152
	goto o
oj:
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = We
	Hc = Fn3800(m, b+3696, b+3680)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	if 0 < Hc {
		goto ok
	}
	goto ds
aE:
	uW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = uW
	uX = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = uW
	Fn537(m, b+13392, l1, b+3632)
	a = m.M
	Hg = m.ExcPending
	if Hg != 0 {
		goto a
	}
	uY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	uZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uZ
	agn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	u0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	ago = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ago
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = u0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = uZ
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Wr
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = u0
	Fn971(m, b+13392, l1, b+3616, b+3600, b+3584, b+3568)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Wt
	goto f2
fU:
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Wl
	He = Fn3800(m, b+3664, b+3648)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto a
	}
	if 0 < He {
		goto fV
	}
	goto aE
fX:
	if 9218868437227405311 < base.I64_reinterpret_f64(aU)&9223372036854775807 {
		k7 = 0
		goto ol
	}
	Bl = float64(4.294967296e+09)
	g3 = base.F64_copysign(base.F64_sub(aU, base.F64_mul(base.F64_trunc(base.F64_mul(aU, float64(2.3283064365386963e-10))), Bl)), aU)
	if base.F64_lt(g3, float64(0)) != 0 {
		goto om
	}
	Bm = g3
on:
	k7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bm))
ol:
	k8 = k7
	goto fY
om:
	Bm = base.F64_add(g3, Bl)
	goto on
fZ:
	Bn = float64(1)
	goto f0
f3:
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = WH
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = WJ
	Hl = Fn3800(m, b+3472, b+3456)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	a3 = base.B2i32(Hl == -1)
	goto f4
f5:
	if b5&127 != 67 {
		goto oo
	}
	if b4&127 == 67 {
		WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
		*(*int64)(unsafe.Add(a, uint32(b)+3448)) = WK
		WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
		*(*int64)(unsafe.Add(a, uint32(b)+3440)) = WL
		WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
		*(*int64)(unsafe.Add(a, uint32(b)+3424)) = WM
		WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
		*(*int64)(unsafe.Add(a, uint32(b)+3432)) = WN
		Hn = Fn3787(m, b+3440, b+3424)
		a = m.M
		b6 = base.B2i32(Hn == 0)
		goto p
	}
oo:
	if b5 != b4&255 {
		b6 = 1
		goto p
	}
	b6 = base.B2i32(base.I32_trunc_sat_f64_u(g5) != base.I32_trunc_sat_f64_u(g4))
	goto p
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e
	Hp = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+2992)) = uint8(Hp)
	*(*int64)(unsafe.Add(a, uint32(c)+2984)) = 4684031409633886208
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	vb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = vb
	WU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if WU != vb {
		goto op
	}
	agx = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(agx, float64(0)) != 0 {
		goto dt
	}
	d1 = b + 10880
	b7 = l0
du:
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b7))) = W8
	b8 = d1
dv:
	W9 = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Xa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	vc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = vc
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Xb != vc {
		goto oq
	}
	agA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_gt(agA, float64(0)) != 0 {
		goto dw
	}
	d2 = l0
	b9 = b + 10896
dx:
	Xo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = Xp
	ca = d2
dy:
	Xq = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Xr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = 0
	vd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = vd
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if Xs != vd {
		goto or
	}
	agD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if base.F64_gt(agD, float64(0)) != 0 {
		goto dz
	}
	d3 = b + 10896
	cb = b + 10800
dA:
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(cb))) = XG
	cc = d3
dB:
	XH = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if XJ != 1 {
		goto dC
	}
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if XK != 1 {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	agG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	agH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	lj = base.F64_gt(agG, agH)
	if lj != 0 {
		goto os
	}
	Bx = float64(0)
ot:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Bx
	if lj != 0 {
		goto dD
	}
dE:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fR
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = XP
	if 1 < uint64(fR+-1) {
		goto ou
	}
	Bz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	BA = float64(0)
	if base.F64_gt(Bz, BA)|base.F64_lt(Bz, BA) == 1 {
		goto dF
	}
K:
	ZD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ZD != 1 {
		goto dG
	}
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if ZE != 1 {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 2
	agL = *(*float64)(unsafe.Add(a, uint32(l0)))
	agM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	mx = base.F64_gt(agL, agM)
	if mx != 0 {
		goto ov
	}
	BI = float64(0)
ow:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = BI
	if mx != 0 {
		goto dH
	}
dI:
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if aaV != 1 {
		goto dJ
	}
	aaW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aaW != 1 {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 2
	agP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	agQ = *(*float64)(unsafe.Add(a, uint32(l0)))
	np = base.F64_gt(agP, agQ)
	if np != 0 {
		goto ox
	}
	BO = float64(0)
oy:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = BO
	if np != 0 {
		goto dK
	}
dL:
	adz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = adz
	adA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = adA
	goto q
f6:
	if d0&255 == 0 {
		goto q
	}
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = WT
	Ho = Fn3680(m, b+3408)
	a = m.M
	if Ho == 0 {
		goto q
	}
	goto aF
dt:
	WZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if WZ != 1 {
		goto dM
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if W0 != 1 {
		goto dM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 2
	agy = *(*float64)(unsafe.Add(a, uint32(l0)))
	agz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	la = base.F64_gt(agy, agz)
	if la != 0 {
		goto oz
	}
	Br = float64(0)
oA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Br
	if la != 0 {
		goto dN
	}
	b8 = b + 10928
	goto dv
op:
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = WY
	Hq = Fn3800(m, b+3392, b+3376)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	if Hq == -1 {
		goto dt
	}
	d1 = b + 10880
	b7 = l0
	goto du
dN:
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W6
	lc = b + 10928
	d1 = lc
	b7 = lc
	goto du
dM:
	W1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = W4
	lb = Fn3800(m, b+3360, b+3344)
	a = m.M
	Hs = m.ExcPending
	if Hs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 2
	if lb == 1 {
		goto oB
	}
	Bs = float64(0)
oC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Bs
	if lb == 1 {
		goto dN
	}
	b8 = b + 10928
	goto dv
oz:
	Br = float64(1)
	goto oA
oB:
	Bs = float64(1)
	goto oC
dw:
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Xg != 1 {
		goto dO
	}
	Xh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Xh != 1 {
		goto dO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	agB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	agC = *(*float64)(unsafe.Add(a, uint32(l0)))
	ld = base.F64_gt(agB, agC)
	if ld != 0 {
		goto oD
	}
	Bt = float64(0)
oE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Bt
	if ld != 0 {
		goto dP
	}
	ca = b + 10768
	goto dy
oq:
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Xf
	Ht = Fn3800(m, b+3328, b+3312)
	a = m.M
	Hu = m.ExcPending
	if Hu != 0 {
		goto a
	}
	if Ht == -1 {
		goto dw
	}
	d2 = l0
	b9 = b + 10896
	goto dx
dP:
	Xm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Xn
	lf = b + 10768
	d2 = lf
	b9 = lf
	goto dx
dO:
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Xj
	Xk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Xl
	le = Fn3800(m, b+3296, b+3280)
	a = m.M
	Hv = m.ExcPending
	if Hv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	if le == 1 {
		goto oF
	}
	Bu = float64(0)
oG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Bu
	if le == 1 {
		goto dP
	}
	ca = b + 10768
	goto dy
oD:
	Bt = float64(1)
	goto oE
oF:
	Bu = float64(1)
	goto oG
dz:
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if Xx != 1 {
		goto dQ
	}
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Xy != 1 {
		goto dQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	agE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	agF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	lg = base.F64_gt(agE, agF)
	if lg != 0 {
		goto oH
	}
	Bv = float64(0)
oI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Bv
	if lg != 0 {
		goto dR
	}
	cc = b + 10752
	goto dB
or:
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Xw
	Hw = Fn3800(m, b+3264, b+3248)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	if Hw == -1 {
		goto dz
	}
	d3 = b + 10896
	cb = b + 10800
	goto dA
dR:
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = XD
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = XE
	li = b + 10752
	d3 = li
	cb = li
	goto dA
dQ:
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = XC
	lh = Fn3800(m, b+3232, b+3216)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	if lh == 1 {
		goto oJ
	}
	Bw = float64(0)
oK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Bw
	if lh == 1 {
		goto dR
	}
	cc = b + 10752
	goto dB
oH:
	Bv = float64(1)
	goto oI
oJ:
	Bw = float64(1)
	goto oK
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(base.B2i32(h != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0))
	goto dE
dC:
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = XO
	lk = Fn3800(m, b+3200, b+3184)
	a = m.M
	Hz = m.ExcPending
	if Hz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	if lk == 1 {
		goto oL
	}
	By = float64(0)
oM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = By
	if lk != 1 {
		goto dE
	}
	goto dD
os:
	Bx = float64(1)
	goto ot
oL:
	By = float64(1)
	goto oM
dF:
	if a3 != 0 {
		goto oN
	}
	BB = float64(159080)
oO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = BB
	ve = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ve
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = XS
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 1 < uint64(vf+-1) {
		goto oP
	}
	BC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	BD = float64(0)
	if base.F64_gt(BC, BD)|base.F64_lt(BC, BD) == 1 {
		goto dS
	}
dT:
	Zg = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Zg
	Zh = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Zh
	Fn3806(m, b+10688, b+2480, 84560, 1218752)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = wP
	Fn3806(m, b+10656, b+2464, 135360, 1218824)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Zj
	if a3 == 0 {
		goto oQ
	}
	wR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4684706509773340672
	f6 = wR
	D = float64(159096)
oR:
	wX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = wX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = wX
	E = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = e
	wY = base.I64_extend_i32_u(md)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = wY
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	wZ = base.I64_extend_i32_u(me)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = wZ
	w0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = w0
	w1 = f6 + -1
	if 3 < uint64(w1) {
		goto L
	}
	switch base.I32_wrap_i64(w1) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto oS
	}
	w2 = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(w2) {
		goto oT
	}
	w3 = w2
oU:
	f7 = w3
dU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = f7
	ak = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	w6 = w5 + -1
	if 3 < uint64(w6) {
		goto M
	}
	switch base.I32_wrap_i64(w6) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto oV
	}
	w7 = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(w7) {
		goto oW
	}
	w8 = w7
oX:
	f8 = w8
dV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = f8
	al = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	xb = xa + -1
	if 3 < uint64(xb) {
		goto N
	}
	switch base.I32_wrap_i64(xb) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto oY
	}
	xc = base.I64_reinterpret_f64(al)
	if 18444492273895866367 < uint64(xc) {
		goto oZ
	}
	xd = xc
o0:
	f9 = xd
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = f9
	switch md + -1 {
	case 0:
		goto o1
	default:
	case 3:
		goto o2
	}
o3:
	ga = wY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
dX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ga
	switch me + -1 {
	case 0:
		goto o4
	default:
	case 3:
		goto o5
	}
o6:
	gb = wZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
dY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = gb
	am = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	xm = xl + -1
	if 3 < uint64(xm) {
		goto O
	}
	switch base.I32_wrap_i64(xm) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto o7
	}
	xn = base.I64_reinterpret_f64(am)
	if 18444492273895866367 < uint64(xn) {
		goto o8
	}
	xo = xn
o9:
	gc = xo
dZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gc
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Zy
	Fn2513(m, b+13392, b+2384, b+2368, b+2352, 6, b+8752)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ZA
pa:
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ZC
	goto K
ou:
	if fR == 0 {
		goto K
	}
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = XR
	HA = Fn3680(m, b+3168)
	a = m.M
	if HA == 0 {
		goto K
	}
	goto dF
oN:
	BB = float64(159056)
	goto oO
dS:
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = vg
	Fn3806(m, b+13392, b+3136, 145608, 1218320)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = vi
	XV = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = XV
	XW = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = XW
	Fn3806(m, b+13392, b+3120, 84560, 1218392)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = vk
	Fn3806(m, b+10624, b+3104, 135360, 1218464)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	HF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if HF != 6 {
		goto pb
	}
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = XY
	Fn1927(m, b+9104, b+2928)
	a = m.M
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if 1 < uint64(vm+-1) {
		goto pc
	}
	BE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	BF = float64(0)
	if base.F64_gt(BE, BF)|base.F64_lt(BE, BF) == 1 {
		goto d0
	}
d1:
	Yz = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Yz
	YA = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = YA
	Fn3806(m, b+10576, b+2752, 84560, 1218680)
	a = m.M
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = YC
	if a3 == 0 {
		goto pd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 4684706509773340672
pe:
	wN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = wN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	YL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = wN
	agI = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = YL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = agI
	YM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	agJ = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = agJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = YM
	l9 = int32(*(*uint8)(unsafe.Add(a, _consts[448])))
	ma = 72
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(l9<<1)+uint32(_consts[449]))))
	ei = l9 * 12
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[450])))
	In = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[451])))
	if uint32(In) <= uint32(cd) {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[450]))) = cd + mb
	Io = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(Io+int32(uint32(cd)>>4)))) = uint8(ma)
	l = cd
pg:
	ce = f + l
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = l + 16
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = mc
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = YO
	Fn3768(m, l, mc, b+2672)
	a = m.M
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = YP
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = YQ
	Fn3768(m, l, 1, b+2656)
	a = m.M
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = YS
	Fn3768(m, l, 2, b+2640)
	a = m.M
	YT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = YU
	Fn3768(m, l, 3, b+2624)
	a = m.M
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = YW
	Fn3768(m, l, 4, b+2608)
	a = m.M
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = YY
	Fn3768(m, l, 5, b+2592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = base.F64_convert_i32_u(l)
	wO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = wO
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = wO
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Y1
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y3
	Fn1776(m, b+13392, b+2576, b+2560, b+2544)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	Y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = Y5
ph:
	Y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Y7
pi:
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Zd
	Fn2464(m, b+13392, b+2528, b+2512, b+2496)
	a = m.M
	Ir = m.ExcPending
	if Ir != 0 {
		goto a
	}
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Zf
	goto pa
oP:
	if vf == 0 {
		goto dT
	}
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = XU
	HB = Fn3680(m, b+3152)
	a = m.M
	if HB == 0 {
		goto dT
	}
	goto dS
pb:
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v1
	Fn3806(m, b+13392, b+3088, 86128, 1677824)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = v3
	Yj = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Yj
	Yk = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Yk
	Fn3806(m, b+10464, b+3072, 84560, 1677896)
	a = m.M
	H1 = m.ExcPending
	if H1 != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if 1 < uint64(v6+-1) {
		goto pj
	}
	BG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	BH = float64(0)
	if base.F64_gt(BG, BH)|base.F64_lt(BG, BH) == 1 {
		goto d2
	}
d3:
	if uint32(h) < 6 {
		goto P
	}
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto P
	}
	if h|128 == 195 {
		goto P
	}
	v7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = v7
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Yo
	v8 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = v7
	Fn1765(m, b+10432, b+3040, b+3024)
	a = m.M
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
pk:
	v9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = v9
	wa = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = v9
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Ys
	Fn1710(m, b+10448, b+3008, b+2992)
	a = m.M
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
pl:
	wb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = wb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = wb
	B = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e
	wc = base.I64_extend_i32_u(lI)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = wc
	wd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = wd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = wd
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	C = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = C
	we = base.I64_extend_i32_u(lJ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = we
	wf = v5 + -1
	if 3 < uint64(wf) {
		goto Q
	}
	switch base.I32_wrap_i64(wf) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto pm
	}
	wg = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(wg) {
		goto pn
	}
	wh = wg
po:
	fZ = wh
d4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = fZ
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	wk = wj + -1
	if 3 < uint64(wk) {
		goto R
	}
	switch base.I32_wrap_i64(wk) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto pp
	}
	wl = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(wl) {
		goto pq
	}
	wm = wl
pr:
	f0 = wm
d5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = f0
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	wp = wo + -1
	if 3 < uint64(wp) {
		goto S
	}
	switch base.I32_wrap_i64(wp) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto ps
	}
	wq = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(wq) {
		goto pt
	}
	wr = wq
pu:
	f1 = wr
d6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = f1
	ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	wu = wt + -1
	if 3 < uint64(wu) {
		goto T
	}
	switch base.I32_wrap_i64(wu) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto pv
	}
	wv = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(wv) {
		goto pw
	}
	ww = wv
px:
	f2 = ww
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = f2
	switch lI + -1 {
	case 0:
		goto py
	default:
	case 3:
		goto pz
	}
pA:
	f3 = wc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
d8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = f3
	switch lJ + -1 {
	case 0:
		goto pB
	default:
	case 3:
		goto pC
	}
pD:
	f4 = we<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
d9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f4
	aj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	wF = wE + -1
	if 3 < uint64(wF) {
		goto U
	}
	switch base.I32_wrap_i64(wF) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto pE
	}
	wG = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(wG) {
		goto pF
	}
	wH = wG
pG:
	f5 = wH
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = f5
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Yv
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Yy
	Fn2513(m, b+10608, b+2976, b+2960, b+2944, 7, b+8848)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	goto pi
d0:
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = vn
	Fn3806(m, b+10560, b+2896, 86128, 1218536)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = X2
	X3 = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = X3
	X4 = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = X4
	Fn3806(m, b+10528, b+2880, 84560, 1218608)
	a = m.M
	HI = m.ExcPending
	if HI != 0 {
		goto a
	}
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = X6
	if a3 == 0 {
		goto pH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4684706509773340672
pI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = e
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = z
	vt = base.I64_extend_i32_u(ll)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = vt
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = vu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = vu
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = A
	vv = base.I64_extend_i32_u(lm)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = vv
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	vx = vw + -1
	if 3 < uint64(vx) {
		goto V
	}
	switch base.I32_wrap_i64(vx) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto pJ
	}
	vy = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(vy) {
		goto pK
	}
	vz = vy
pL:
	fS = vz
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = fS
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	vC = vB + -1
	if 3 < uint64(vC) {
		goto W
	}
	switch base.I32_wrap_i64(vC) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto pM
	}
	vD = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(vD) {
		goto pN
	}
	vE = vD
pO:
	fT = vE
ec:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = fT
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	vH = vG + -1
	if 3 < uint64(vH) {
		goto X
	}
	switch base.I32_wrap_i64(vH) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto pP
	}
	vI = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(vI) {
		goto pQ
	}
	vJ = vI
pR:
	fU = vJ
ed:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = fU
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	vM = vL + -1
	if 3 < uint64(vM) {
		goto Y
	}
	switch base.I32_wrap_i64(vM) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto pS
	}
	vN = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(vN) {
		goto pT
	}
	vO = vN
pU:
	fV = vO
ee:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = fV
	switch ll + -1 {
	case 0:
		goto pV
	default:
	case 3:
		goto pW
	}
pX:
	fW = vt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
ef:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = fW
	switch lm + -1 {
	case 0:
		goto pY
	default:
	case 3:
		goto pZ
	}
p0:
	fX = vv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
eg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = fX
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	vX = vW + -1
	if 3 < uint64(vX) {
		goto Z
	}
	switch base.I32_wrap_i64(vX) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto p1
	}
	vY = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(vY) {
		goto p2
	}
	vZ = vY
p3:
	fY = vZ
eh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = fY
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Yd
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Ye
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Yi
	Fn2513(m, b+10592, b+2800, b+2784, b+2768, 7, b+9000)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	goto ph
pc:
	if vm == 0 {
		goto d1
	}
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = X0
	HG = Fn3680(m, b+2912)
	a = m.M
	if HG == 0 {
		goto d1
	}
	goto d0
pH:
	if uint32(h) < 6 {
		goto aa
	}
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto aa
	}
	if h|128 == 195 {
		goto aa
	}
	vp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = vp
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = X8
	vq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = vp
	Fn1765(m, b+10480, b+2864, b+2848)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
p4:
	vr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vr
	vs = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = vr
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Yb
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Yc
	Fn1710(m, b+10496, b+2832, b+2816)
	a = m.M
	HK = m.ExcPending
	if HK != 0 {
		goto a
	}
	goto pI
aa:
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Ya
	goto p4
V:
	fS = vw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto eb
pJ:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto p5
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto V
	}
p5:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto ei
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto ei
	}
	lp = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
p6:
	fS = base.I64_extend_i32_u(lp) | -2212217395085312
	goto eb
pK:
	vz = 9221120237041090560
	goto pL
ei:
	HL = 0
	ln = Fn3674(m, HL, 4)
	a = m.M
	HM = *(*int32)(unsafe.Add(a, _consts[132]))
	d4 = ln + HM
	vA = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = vA
	*(*int32)(unsafe.Add(a, uint32(d4))) = base.F64_lt(aa, float64(0))
	if uint64(vA) < 4294967296 {
		goto p7
	}
	lo = 2
p8:
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = lo
	lp = ln
	goto p6
p7:
	lo = 1
	goto p8
W:
	fT = vB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto ec
pM:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto p9
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto W
	}
p9:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto ej
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto ej
	}
	ls = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
qa:
	fT = base.I64_extend_i32_u(ls) | -2212217395085312
	goto ec
pN:
	vE = 9221120237041090560
	goto pO
ej:
	HN = 0
	lq = Fn3674(m, HN, 4)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, _consts[132]))
	d5 = lq + HO
	vF = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = vF
	*(*int32)(unsafe.Add(a, uint32(d5))) = base.F64_lt(ab, float64(0))
	if uint64(vF) < 4294967296 {
		goto qb
	}
	lr = 2
qc:
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = lr
	ls = lq
	goto qa
qb:
	lr = 1
	goto qc
X:
	fU = vG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto ed
pP:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto qd
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto X
	}
qd:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto ek
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto ek
	}
	lv = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
qe:
	fU = base.I64_extend_i32_u(lv) | -2212217395085312
	goto ed
pQ:
	vJ = 9221120237041090560
	goto pR
ek:
	HP = 0
	lt = Fn3674(m, HP, 4)
	a = m.M
	HQ = *(*int32)(unsafe.Add(a, _consts[132]))
	d6 = lt + HQ
	vK = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(d6)+8)) = vK
	*(*int32)(unsafe.Add(a, uint32(d6))) = base.F64_lt(ac, float64(0))
	if uint64(vK) < 4294967296 {
		goto qf
	}
	lu = 2
qg:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = lu
	lv = lt
	goto qe
qf:
	lu = 1
	goto qg
Y:
	fV = vL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto ee
pS:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto qh
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto Y
	}
qh:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto el
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto el
	}
	ly = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
qi:
	fV = base.I64_extend_i32_u(ly) | -2212217395085312
	goto ee
pT:
	vO = 9221120237041090560
	goto pU
el:
	HR = 0
	lw = Fn3674(m, HR, 4)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, _consts[132]))
	d7 = lw + HS
	vP = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = vP
	*(*int32)(unsafe.Add(a, uint32(d7))) = base.F64_lt(ad, float64(0))
	if uint64(vP) < 4294967296 {
		goto qj
	}
	lx = 2
qk:
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = lx
	ly = lw
	goto qi
qj:
	lx = 1
	goto qk
pW:
	if base.F64_ge(z, float64(0)) == 0 {
		goto ql
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto pX
	}
ql:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto em
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto em
	}
	lB = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
qm:
	fW = base.I64_extend_i32_u(lB) | -2212217395085312
	goto ef
pV:
	vQ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(vQ) {
		goto qn
	}
	vR = vQ
qo:
	fW = vR
	goto ef
qn:
	vR = 9221120237041090560
	goto qo
em:
	HT = 0
	lz = Fn3674(m, HT, 4)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, _consts[132]))
	d8 = lz + HU
	vS = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = vS
	*(*int32)(unsafe.Add(a, uint32(d8))) = base.F64_lt(z, float64(0))
	if uint64(vS) < 4294967296 {
		goto qp
	}
	lA = 2
qq:
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = lA
	lB = lz
	goto qm
qp:
	lA = 1
	goto qq
pZ:
	if base.F64_ge(A, float64(0)) == 0 {
		goto qr
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto p0
	}
qr:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto en
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto en
	}
	lE = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
qs:
	fX = base.I64_extend_i32_u(lE) | -2212217395085312
	goto eg
pY:
	vT = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(vT) {
		goto qt
	}
	vU = vT
qu:
	fX = vU
	goto eg
qt:
	vU = 9221120237041090560
	goto qu
en:
	HV = 0
	lC = Fn3674(m, HV, 4)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, _consts[132]))
	d9 = lC + HW
	vV = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = vV
	*(*int32)(unsafe.Add(a, uint32(d9))) = base.F64_lt(A, float64(0))
	if uint64(vV) < 4294967296 {
		goto qv
	}
	lD = 2
qw:
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = lD
	lE = lC
	goto qs
qv:
	lD = 1
	goto qw
Z:
	fY = vW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto eh
p1:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto qx
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto Z
	}
qx:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto eo
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto eo
	}
	lH = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
qy:
	fY = base.I64_extend_i32_u(lH) | -2212217395085312
	goto eh
p2:
	vZ = 9221120237041090560
	goto p3
eo:
	HX = 0
	lF = Fn3674(m, HX, 4)
	a = m.M
	HY = *(*int32)(unsafe.Add(a, _consts[132]))
	ea = lF + HY
	v0 = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(ea)+8)) = v0
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.F64_lt(ae, float64(0))
	if uint64(v0) < 4294967296 {
		goto qz
	}
	lG = 2
qA:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = lG
	lH = lF
	goto qy
qz:
	lG = 1
	goto qA
d2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 4684706509773340672
	goto pl
pj:
	if v6 == 0 {
		goto d3
	}
	Yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Ym
	H2 = Fn3680(m, b+3056)
	a = m.M
	if H2 == 0 {
		goto d3
	}
	goto d2
P:
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Yq
	goto pk
Q:
	fZ = v5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto d4
pm:
	if base.F64_ge(af, float64(0)) == 0 {
		goto qB
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto Q
	}
qB:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto ep
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto ep
	}
	lM = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
qC:
	fZ = base.I64_extend_i32_u(lM) | -2212217395085312
	goto d4
pn:
	wh = 9221120237041090560
	goto po
ep:
	H5 = 0
	lK = Fn3674(m, H5, 4)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, _consts[132]))
	eb = lK + H6
	wi = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = wi
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.F64_lt(af, float64(0))
	if uint64(wi) < 4294967296 {
		goto qD
	}
	lL = 2
qE:
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = lL
	lM = lK
	goto qC
qD:
	lL = 1
	goto qE
R:
	f0 = wj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto d5
pp:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto qF
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto R
	}
qF:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto eq
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto eq
	}
	lP = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
qG:
	f0 = base.I64_extend_i32_u(lP) | -2212217395085312
	goto d5
pq:
	wm = 9221120237041090560
	goto pr
eq:
	H7 = 0
	lN = Fn3674(m, H7, 4)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[132]))
	ec = lN + H8
	wn = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(ec)+8)) = wn
	*(*int32)(unsafe.Add(a, uint32(ec))) = base.F64_lt(ag, float64(0))
	if uint64(wn) < 4294967296 {
		goto qH
	}
	lO = 2
qI:
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = lO
	lP = lN
	goto qG
qH:
	lO = 1
	goto qI
S:
	f1 = wo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto d6
ps:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto qJ
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto S
	}
qJ:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto er
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto er
	}
	lS = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
qK:
	f1 = base.I64_extend_i32_u(lS) | -2212217395085312
	goto d6
pt:
	wr = 9221120237041090560
	goto pu
er:
	H9 = 0
	lQ = Fn3674(m, H9, 4)
	a = m.M
	Ia = *(*int32)(unsafe.Add(a, _consts[132]))
	ed = lQ + Ia
	ws = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = ws
	*(*int32)(unsafe.Add(a, uint32(ed))) = base.F64_lt(ah, float64(0))
	if uint64(ws) < 4294967296 {
		goto qL
	}
	lR = 2
qM:
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = lR
	lS = lQ
	goto qK
qL:
	lR = 1
	goto qM
T:
	f2 = wt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto d7
pv:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto qN
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto T
	}
qN:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto es
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto es
	}
	lV = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
qO:
	f2 = base.I64_extend_i32_u(lV) | -2212217395085312
	goto d7
pw:
	ww = 9221120237041090560
	goto px
es:
	Ib = 0
	lT = Fn3674(m, Ib, 4)
	a = m.M
	Ic = *(*int32)(unsafe.Add(a, _consts[132]))
	ee = lT + Ic
	wx = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = wx
	*(*int32)(unsafe.Add(a, uint32(ee))) = base.F64_lt(ai, float64(0))
	if uint64(wx) < 4294967296 {
		goto qP
	}
	lU = 2
qQ:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = lU
	lV = lT
	goto qO
qP:
	lU = 1
	goto qQ
pz:
	if base.F64_ge(B, float64(0)) == 0 {
		goto qR
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto pA
	}
qR:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto et
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto et
	}
	lY = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
qS:
	f3 = base.I64_extend_i32_u(lY) | -2212217395085312
	goto d8
py:
	wy = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(wy) {
		goto qT
	}
	wz = wy
qU:
	f3 = wz
	goto d8
qT:
	wz = 9221120237041090560
	goto qU
et:
	Id = 0
	lW = Fn3674(m, Id, 4)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[132]))
	ef = lW + Ie
	wA = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(ef)+8)) = wA
	*(*int32)(unsafe.Add(a, uint32(ef))) = base.F64_lt(B, float64(0))
	if uint64(wA) < 4294967296 {
		goto qV
	}
	lX = 2
qW:
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = lX
	lY = lW
	goto qS
qV:
	lX = 1
	goto qW
pC:
	if base.F64_ge(C, float64(0)) == 0 {
		goto qX
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto pD
	}
qX:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto eu
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto eu
	}
	l5 = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
qY:
	f4 = base.I64_extend_i32_u(l5) | -2212217395085312
	goto d9
pB:
	wB = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(wB) {
		goto qZ
	}
	wC = wB
q0:
	f4 = wC
	goto d9
qZ:
	wC = 9221120237041090560
	goto q0
eu:
	If = 0
	lZ = Fn3674(m, If, 4)
	a = m.M
	Ig = *(*int32)(unsafe.Add(a, _consts[132]))
	eg = lZ + Ig
	wD = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(eg)+8)) = wD
	*(*int32)(unsafe.Add(a, uint32(eg))) = base.F64_lt(C, float64(0))
	if uint64(wD) < 4294967296 {
		goto q1
	}
	l4 = 2
q2:
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = l4
	l5 = lZ
	goto qY
q1:
	l4 = 1
	goto q2
U:
	f5 = wE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto ea
pE:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto q3
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto U
	}
q3:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto ev
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto ev
	}
	l8 = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
q4:
	f5 = base.I64_extend_i32_u(l8) | -2212217395085312
	goto ea
pF:
	wH = 9221120237041090560
	goto pG
ev:
	Ih = 0
	l6 = Fn3674(m, Ih, 4)
	a = m.M
	Ii = *(*int32)(unsafe.Add(a, _consts[132]))
	eh = l6 + Ii
	wI = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = wI
	*(*int32)(unsafe.Add(a, uint32(eh))) = base.F64_lt(aj, float64(0))
	if uint64(wI) < 4294967296 {
		goto q5
	}
	l7 = 2
q6:
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = l7
	l8 = l6
	goto q4
q5:
	l7 = 1
	goto q6
pd:
	if uint32(h) < 6 {
		goto ab
	}
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto ab
	}
	if h|128 == 195 {
		goto ab
	}
	wJ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = wJ
	wK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = wK
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = YE
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = wK
	Fn1765(m, b+13392, b+2736, b+2720)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = YF
	YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = YG
q7:
	wL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = wL
	wM = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = wL
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = YJ
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = YK
	Fn1710(m, b+10544, b+2704, b+2688)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	goto pe
ab:
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = YI
	goto q7
pf:
	Ip = Fn3696(m, mb, ma)
	a = m.M
	l = Ip
	goto pg
oQ:
	if uint32(h) < 6 {
		goto ac
	}
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto ac
	}
	if h|128 == 195 {
		goto ac
	}
	wS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = wS
	wT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = wT
	Zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Zl
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = wT
	Fn1765(m, b+13392, b+2448, b+2432)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	Zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Zn
q8:
	wU = 4684707059529154560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = wU
	wV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = wV
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = Zr
	Fn1710(m, b+13392, b+2416, b+2400)
	a = m.M
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = wW
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Zs
	agK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	f6 = wW
	D = agK
	goto oR
ac:
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Zp
	goto q8
L:
	f7 = f6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto dU
oS:
	if base.F64_ge(D, float64(0)) == 0 {
		goto q9
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto L
	}
q9:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto ew
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto ew
	}
	mh = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
ra:
	f7 = base.I64_extend_i32_u(mh) | -2212217395085312
	goto dU
oT:
	w3 = 9221120237041090560
	goto oU
ew:
	Iw = 0
	mf = Fn3674(m, Iw, 4)
	a = m.M
	Ix = *(*int32)(unsafe.Add(a, _consts[132]))
	ej = mf + Ix
	w4 = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = w4
	*(*int32)(unsafe.Add(a, uint32(ej))) = base.F64_lt(D, float64(0))
	if uint64(w4) < 4294967296 {
		goto rb
	}
	mg = 2
rc:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = mg
	mh = mf
	goto ra
rb:
	mg = 1
	goto rc
M:
	f8 = w5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto dV
oV:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto rd
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto M
	}
rd:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto ex
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto ex
	}
	mk = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
re:
	f8 = base.I64_extend_i32_u(mk) | -2212217395085312
	goto dV
oW:
	w8 = 9221120237041090560
	goto oX
ex:
	Iy = 0
	mi = Fn3674(m, Iy, 4)
	a = m.M
	Iz = *(*int32)(unsafe.Add(a, _consts[132]))
	ek = mi + Iz
	w9 = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = w9
	*(*int32)(unsafe.Add(a, uint32(ek))) = base.F64_lt(ak, float64(0))
	if uint64(w9) < 4294967296 {
		goto rf
	}
	mj = 2
rg:
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = mj
	mk = mi
	goto re
rf:
	mj = 1
	goto rg
N:
	f9 = xa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(al)) | -2251799813685248
	goto dW
oY:
	if base.F64_ge(al, float64(0)) == 0 {
		goto rh
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		goto N
	}
rh:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto ey
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto ey
	}
	mn = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
ri:
	f9 = base.I64_extend_i32_u(mn) | -2212217395085312
	goto dW
oZ:
	xd = 9221120237041090560
	goto o0
ey:
	IA = 0
	ml = Fn3674(m, IA, 4)
	a = m.M
	IB = *(*int32)(unsafe.Add(a, _consts[132]))
	el = ml + IB
	xe = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = xe
	*(*int32)(unsafe.Add(a, uint32(el))) = base.F64_lt(al, float64(0))
	if uint64(xe) < 4294967296 {
		goto rj
	}
	mm = 2
rk:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = mm
	mn = ml
	goto ri
rj:
	mm = 1
	goto rk
o2:
	if base.F64_ge(E, float64(0)) == 0 {
		goto rl
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto o3
	}
rl:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto ez
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto ez
	}
	mq = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
rm:
	ga = base.I64_extend_i32_u(mq) | -2212217395085312
	goto dX
o1:
	xf = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(xf) {
		goto rn
	}
	xg = xf
ro:
	ga = xg
	goto dX
rn:
	xg = 9221120237041090560
	goto ro
ez:
	IC = 0
	mo = Fn3674(m, IC, 4)
	a = m.M
	ID = *(*int32)(unsafe.Add(a, _consts[132]))
	em = mo + ID
	xh = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = xh
	*(*int32)(unsafe.Add(a, uint32(em))) = base.F64_lt(E, float64(0))
	if uint64(xh) < 4294967296 {
		goto rp
	}
	mp = 2
rq:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = mp
	mq = mo
	goto rm
rp:
	mp = 1
	goto rq
o5:
	if base.F64_ge(F, float64(0)) == 0 {
		goto rr
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto o6
	}
rr:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto eA
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto eA
	}
	mt = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
rs:
	gb = base.I64_extend_i32_u(mt) | -2212217395085312
	goto dY
o4:
	xi = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(xi) {
		goto rt
	}
	xj = xi
ru:
	gb = xj
	goto dY
rt:
	xj = 9221120237041090560
	goto ru
eA:
	IE = 0
	mr = Fn3674(m, IE, 4)
	a = m.M
	IF = *(*int32)(unsafe.Add(a, _consts[132]))
	en = mr + IF
	xk = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = xk
	*(*int32)(unsafe.Add(a, uint32(en))) = base.F64_lt(F, float64(0))
	if uint64(xk) < 4294967296 {
		goto rv
	}
	ms = 2
rw:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = ms
	mt = mr
	goto rs
rv:
	ms = 1
	goto rw
O:
	gc = xl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	goto dZ
o7:
	if base.F64_ge(am, float64(0)) == 0 {
		goto rx
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		goto O
	}
rx:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto eB
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto eB
	}
	mw = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
ry:
	gc = base.I64_extend_i32_u(mw) | -2212217395085312
	goto dZ
o8:
	xo = 9221120237041090560
	goto o9
eB:
	IG = 0
	mu = Fn3674(m, IG, 4)
	a = m.M
	IH = *(*int32)(unsafe.Add(a, _consts[132]))
	eo = mu + IH
	xp = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = xp
	*(*int32)(unsafe.Add(a, uint32(eo))) = base.F64_lt(am, float64(0))
	if uint64(xp) < 4294967296 {
		goto rz
	}
	mv = 2
rA:
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = mv
	mw = mu
	goto ry
rz:
	mv = 1
	goto rA
dH:
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 1 < uint64(xq+-1) {
		goto rB
	}
	BK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	BL = float64(0)
	if base.F64_gt(BK, BL)|base.F64_lt(BK, BL) == 1 {
		goto eC
	}
eD:
	aaJ = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aaJ
	aaK = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aaK
	Fn3806(m, b+13392, b+1872, 84560, 1219328)
	a = m.M
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gq
	Fn3806(m, b+13392, b+1856, 135360, 1219400)
	a = m.M
	Jm = m.ExcPending
	if Jm != 0 {
		goto a
	}
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = yv
	yw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = yw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = yv
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = yw
	K = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = e
	yx = base.I64_extend_i32_u(nb)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = yx
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	L = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	yy = base.I64_extend_i32_u(nc)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = yy
	yz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = yz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = yz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = -536561674199088
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	yB = yA + -1
	if 3 < uint64(yB) {
		goto ad
	}
	switch base.I32_wrap_i64(yB) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto rC
	}
	yC = base.I64_reinterpret_f64(at)
	if 18444492273895866367 < uint64(yC) {
		goto rD
	}
	yD = yC
rE:
	gs = yD
eE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = gs
	au = *(*float64)(unsafe.Add(a, uint32(l0)))
	yF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	yG = yF + -1
	if 3 < uint64(yG) {
		goto ae
	}
	switch base.I32_wrap_i64(yG) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto rF
	}
	yH = base.I64_reinterpret_f64(au)
	if 18444492273895866367 < uint64(yH) {
		goto rG
	}
	yI = yH
rH:
	gt = yI
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = gt
	switch nb + -1 {
	case 0:
		goto rI
	default:
	case 3:
		goto rJ
	}
rK:
	gu = yx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
eG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = gu
	switch nc + -1 {
	case 0:
		goto rL
	default:
	case 3:
		goto rM
	}
rN:
	gv = yy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
eH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = -536561674199056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = gv
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aaL
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aaM
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aaN
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aaP
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aaQ
	Fn2513(m, b+13392, b+1840, b+1824, b+1808, 6, b+8512)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aaS
rO:
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aaU
	goto dI
dG:
	ZF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ZI
	my = Fn3800(m, b+2336, b+2320)
	a = m.M
	IJ = m.ExcPending
	if IJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 2
	if my == 1 {
		goto rP
	}
	BJ = float64(0)
rQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = BJ
	if my != 1 {
		goto dI
	}
	goto dH
ov:
	BI = float64(1)
	goto ow
rP:
	BJ = float64(1)
	goto rQ
eC:
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = xs
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = xs
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = xr
	Fn3806(m, b+13392, b+2288, 145608, 1218896)
	a = m.M
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = xu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = xu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = xt
	ZL = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ZL
	ZM = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ZM
	Fn3806(m, b+13392, b+2272, 84560, 1218968)
	a = m.M
	IM = m.ExcPending
	if IM != 0 {
		goto a
	}
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = xv
	Fn3806(m, b+13392, b+2256, 135360, 1219040)
	a = m.M
	IN = m.ExcPending
	if IN != 0 {
		goto a
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = xx
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ZN
	if base.I32_wrap_i64(xx) != 6 {
		goto rR
	}
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ZP
	Fn1927(m, b+8736, b+2160)
	a = m.M
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
	if 1 < uint64(xy+-1) {
		goto rS
	}
	BM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[887])))
	BN = float64(0)
	if base.F64_gt(BM, BN)|base.F64_lt(BM, BN) == 1 {
		goto eI
	}
eJ:
	aae = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aae
	aaf = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aaf
	Fn3806(m, b+13392, b+2048, 84560, 1219256)
	a = m.M
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = aah
	ys = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ys
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	aai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ys
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aai
	agN = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = agN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	aaj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aaj
	agO = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = agO
	m7 = int32(*(*uint8)(unsafe.Add(a, _consts[448])))
	m8 = 72
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(m7<<1)+uint32(_consts[449]))))
	ez = m7 * 12
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[450])))
	Jg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[451])))
	if uint32(Jg) <= uint32(cf) {
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[450]))) = cf + m9
	Jh = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(Jh+int32(uint32(cf)>>4)))) = uint8(m8)
	aw = cf
rU:
	a4 = f + aw
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = -536561674199088
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aw + 16
	na = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = na
	aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aal
	Fn3768(m, aw, na, b+2032)
	a = m.M
	aam = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aam
	aan = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aan
	Fn3768(m, aw, 2, b+2016)
	a = m.M
	aao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aap
	Fn3768(m, aw, 3, b+2000)
	a = m.M
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aar
	Fn3768(m, aw, 4, b+1984)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4))) = 6
	*(*int64)(unsafe.Add(a, uint32(a4)+56)) = -536561674199056
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(aw)
	yt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = yt
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = yt
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aat
	aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aav
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aaw
	Fn1776(m, b+13392, b+1968, b+1952, b+1936)
	a = m.M
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = aay
rV:
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = aaA
rW:
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aaB
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aaC
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aaD
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aaF
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aaG
	Fn2464(m, b+13392, b+1920, b+1904, b+1888)
	a = m.M
	Jk = m.ExcPending
	if Jk != 0 {
		goto a
	}
	aaH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = aaH
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aaI
	goto rO
rB:
	if xq == 0 {
		goto eD
	}
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ZK
	IK = Fn3680(m, b+2304)
	a = m.M
	if IK == 0 {
		goto eD
	}
	goto eC
rR:
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = x1
	Fn3806(m, b+13392, b+2240, 86128, 1677968)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = x4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = x4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = x3
	Z3 = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Z3
	Z4 = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Z4
	Fn3806(m, b+13392, b+2224, 84560, 1678040)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = gj
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = Z5
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	I = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	x5 = base.I64_extend_i32_u(mQ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = x5
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = J
	x6 = base.I64_extend_i32_u(mR)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = x6
	x7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = x7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = x7
	aq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	x8 = gj + -1
	if 3 < uint64(x8) {
		goto af
	}
	switch base.I32_wrap_i64(x8) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto rX
	}
	x9 = base.I64_reinterpret_f64(aq)
	if 18444492273895866367 < uint64(x9) {
		goto rY
	}
	ya = x9
rZ:
	gk = ya
eK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = -536561674199088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = gk
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	yd = yc + -1
	if 3 < uint64(yd) {
		goto ag
	}
	switch base.I32_wrap_i64(yd) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto r0
	}
	ye = base.I64_reinterpret_f64(ar)
	if 18444492273895866367 < uint64(ye) {
		goto r1
	}
	yf = ye
r2:
	gl = yf
eL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = gl
	as = *(*float64)(unsafe.Add(a, uint32(l0)))
	yh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	yi = yh + -1
	if 3 < uint64(yi) {
		goto ah
	}
	switch base.I32_wrap_i64(yi) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto r3
	}
	yj = base.I64_reinterpret_f64(as)
	if 18444492273895866367 < uint64(yj) {
		goto r4
	}
	yk = yj
r5:
	gm = yk
eM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = gm
	switch mQ + -1 {
	case 0:
		goto r6
	default:
	case 3:
		goto r7
	}
r8:
	gn = x5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = gn
	switch mR + -1 {
	case 0:
		goto r9
	default:
	case 3:
		goto sa
	}
sb:
	gp = x6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = -536561674199056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = gp
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aab
	Fn2513(m, b+13392, b+2208, b+2192, b+2176, 7, b+8576)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = aad
	goto rW
eI:
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = xz
	Fn3806(m, b+13392, b+2128, 86128, 1219112)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = xC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = xC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = xB
	ZS = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ZS
	ZT = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ZT
	Fn3806(m, b+13392, b+2112, 84560, 1219184)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = gd
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ZU
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	xD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = xD
	G = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = e
	xE = base.I64_extend_i32_u(mz)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = xE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = xD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = e
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	H = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = H
	xF = base.I64_extend_i32_u(mA)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = xF
	xG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = xG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = xG
	an = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	xH = gd + -1
	if 3 < uint64(xH) {
		goto ai
	}
	switch base.I32_wrap_i64(xH) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto sc
	}
	xI = base.I64_reinterpret_f64(an)
	if 18444492273895866367 < uint64(xI) {
		goto sd
	}
	xJ = xI
se:
	ge = xJ
eP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = -536561674199088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = ge
	ao = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	xM = xL + -1
	if 3 < uint64(xM) {
		goto aj
	}
	switch base.I32_wrap_i64(xM) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto sf
	}
	xN = base.I64_reinterpret_f64(ao)
	if 18444492273895866367 < uint64(xN) {
		goto sg
	}
	xO = xN
sh:
	gf = xO
eQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = gf
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	xQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	xR = xQ + -1
	if 3 < uint64(xR) {
		goto ak
	}
	switch base.I32_wrap_i64(xR) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto si
	}
	xS = base.I64_reinterpret_f64(ap)
	if 18444492273895866367 < uint64(xS) {
		goto sj
	}
	xT = xS
sk:
	gg = xT
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = gg
	switch mz + -1 {
	case 0:
		goto sl
	default:
	case 3:
		goto sm
	}
sn:
	gh = xE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
eS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = gh
	switch mA + -1 {
	case 0:
		goto so
	default:
	case 3:
		goto sp
	}
sq:
	gi = xF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
eT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = -536561674199056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = gi
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ZW
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ZY
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ZZ
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Z0
	Fn2513(m, b+13392, b+2096, b+2080, b+2064, 7, b+8664)
	a = m.M
	I1 = m.ExcPending
	if I1 != 0 {
		goto a
	}
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = Z2
	goto rV
rS:
	if xy == 0 {
		goto eJ
	}
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ZR
	IO = Fn3680(m, b+2144)
	a = m.M
	if IO == 0 {
		goto eJ
	}
	goto eI
ai:
	ge = gd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(an)) | -2251799813685248
	goto eP
sc:
	if base.F64_ge(an, float64(0)) == 0 {
		goto sr
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		goto ai
	}
sr:
	if base.F64_ge(an, float64(2.251799813685248e+15)) == 0 {
		goto eU
	}
	if base.F64_lt(an, float64(2.251804108652544e+15)) == 0 {
		goto eU
	}
	mD = base.I32_trunc_sat_f64_u(base.F64_add(an, float64(-2.251799813685248e+15)))
ss:
	ge = base.I64_extend_i32_u(mD) | -2212217395085312
	goto eP
sd:
	xJ = 9221120237041090560
	goto se
eU:
	IR = 0
	mB = Fn3674(m, IR, 4)
	a = m.M
	IS = *(*int32)(unsafe.Add(a, _consts[132]))
	ep = mB + IS
	xK = base.I64_trunc_sat_f64_u(base.F64_abs(an))
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = xK
	*(*int32)(unsafe.Add(a, uint32(ep))) = base.F64_lt(an, float64(0))
	if uint64(xK) < 4294967296 {
		goto st
	}
	mC = 2
su:
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = mC
	mD = mB
	goto ss
st:
	mC = 1
	goto su
aj:
	gf = xL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ao)) | -2251799813685248
	goto eQ
sf:
	if base.F64_ge(ao, float64(0)) == 0 {
		goto sv
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) != 0 {
		goto aj
	}
sv:
	if base.F64_ge(ao, float64(2.251799813685248e+15)) == 0 {
		goto eV
	}
	if base.F64_lt(ao, float64(2.251804108652544e+15)) == 0 {
		goto eV
	}
	mG = base.I32_trunc_sat_f64_u(base.F64_add(ao, float64(-2.251799813685248e+15)))
sw:
	gf = base.I64_extend_i32_u(mG) | -2212217395085312
	goto eQ
sg:
	xO = 9221120237041090560
	goto sh
eV:
	IT = 0
	mE = Fn3674(m, IT, 4)
	a = m.M
	IU = *(*int32)(unsafe.Add(a, _consts[132]))
	eq = mE + IU
	xP = base.I64_trunc_sat_f64_u(base.F64_abs(ao))
	*(*int64)(unsafe.Add(a, uint32(eq)+8)) = xP
	*(*int32)(unsafe.Add(a, uint32(eq))) = base.F64_lt(ao, float64(0))
	if uint64(xP) < 4294967296 {
		goto sx
	}
	mF = 2
sy:
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = mF
	mG = mE
	goto sw
sx:
	mF = 1
	goto sy
ak:
	gg = xQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ap)) | -2251799813685248
	goto eR
si:
	if base.F64_ge(ap, float64(0)) == 0 {
		goto sz
	}
	if base.F64_lt(ap, float64(4.294967296e+09)) != 0 {
		goto ak
	}
sz:
	if base.F64_ge(ap, float64(2.251799813685248e+15)) == 0 {
		goto eW
	}
	if base.F64_lt(ap, float64(2.251804108652544e+15)) == 0 {
		goto eW
	}
	mJ = base.I32_trunc_sat_f64_u(base.F64_add(ap, float64(-2.251799813685248e+15)))
sA:
	gg = base.I64_extend_i32_u(mJ) | -2212217395085312
	goto eR
sj:
	xT = 9221120237041090560
	goto sk
eW:
	IV = 0
	mH = Fn3674(m, IV, 4)
	a = m.M
	IW = *(*int32)(unsafe.Add(a, _consts[132]))
	er = mH + IW
	xU = base.I64_trunc_sat_f64_u(base.F64_abs(ap))
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = xU
	*(*int32)(unsafe.Add(a, uint32(er))) = base.F64_lt(ap, float64(0))
	if uint64(xU) < 4294967296 {
		goto sB
	}
	mI = 2
sC:
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = mI
	mJ = mH
	goto sA
sB:
	mI = 1
	goto sC
sm:
	if base.F64_ge(G, float64(0)) == 0 {
		goto sD
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto sn
	}
sD:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto eX
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto eX
	}
	mM = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
sE:
	gh = base.I64_extend_i32_u(mM) | -2212217395085312
	goto eS
sl:
	xV = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(xV) {
		goto sF
	}
	xW = xV
sG:
	gh = xW
	goto eS
sF:
	xW = 9221120237041090560
	goto sG
eX:
	IX = 0
	mK = Fn3674(m, IX, 4)
	a = m.M
	IY = *(*int32)(unsafe.Add(a, _consts[132]))
	es = mK + IY
	xX = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = xX
	*(*int32)(unsafe.Add(a, uint32(es))) = base.F64_lt(G, float64(0))
	if uint64(xX) < 4294967296 {
		goto sH
	}
	mL = 2
sI:
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = mL
	mM = mK
	goto sE
sH:
	mL = 1
	goto sI
sp:
	if base.F64_ge(H, float64(0)) == 0 {
		goto sJ
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto sq
	}
sJ:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto eY
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto eY
	}
	mP = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
sK:
	gi = base.I64_extend_i32_u(mP) | -2212217395085312
	goto eT
so:
	xY = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(xY) {
		goto sL
	}
	xZ = xY
sM:
	gi = xZ
	goto eT
sL:
	xZ = 9221120237041090560
	goto sM
eY:
	IZ = 0
	mN = Fn3674(m, IZ, 4)
	a = m.M
	I0 = *(*int32)(unsafe.Add(a, _consts[132]))
	et = mN + I0
	x0 = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = x0
	*(*int32)(unsafe.Add(a, uint32(et))) = base.F64_lt(H, float64(0))
	if uint64(x0) < 4294967296 {
		goto sN
	}
	mO = 2
sO:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = mO
	mP = mN
	goto sK
sN:
	mO = 1
	goto sO
af:
	gk = gj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aq)) | -2251799813685248
	goto eK
rX:
	if base.F64_ge(aq, float64(0)) == 0 {
		goto sP
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) != 0 {
		goto af
	}
sP:
	if base.F64_ge(aq, float64(2.251799813685248e+15)) == 0 {
		goto eZ
	}
	if base.F64_lt(aq, float64(2.251804108652544e+15)) == 0 {
		goto eZ
	}
	mU = base.I32_trunc_sat_f64_u(base.F64_add(aq, float64(-2.251799813685248e+15)))
sQ:
	gk = base.I64_extend_i32_u(mU) | -2212217395085312
	goto eK
rY:
	ya = 9221120237041090560
	goto rZ
eZ:
	I4 = 0
	mS = Fn3674(m, I4, 4)
	a = m.M
	I5 = *(*int32)(unsafe.Add(a, _consts[132]))
	eu = mS + I5
	yb = base.I64_trunc_sat_f64_u(base.F64_abs(aq))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = yb
	*(*int32)(unsafe.Add(a, uint32(eu))) = base.F64_lt(aq, float64(0))
	if uint64(yb) < 4294967296 {
		goto sR
	}
	mT = 2
sS:
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = mT
	mU = mS
	goto sQ
sR:
	mT = 1
	goto sS
ag:
	gl = yc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ar)) | -2251799813685248
	goto eL
r0:
	if base.F64_ge(ar, float64(0)) == 0 {
		goto sT
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		goto ag
	}
sT:
	if base.F64_ge(ar, float64(2.251799813685248e+15)) == 0 {
		goto e0
	}
	if base.F64_lt(ar, float64(2.251804108652544e+15)) == 0 {
		goto e0
	}
	mX = base.I32_trunc_sat_f64_u(base.F64_add(ar, float64(-2.251799813685248e+15)))
sU:
	gl = base.I64_extend_i32_u(mX) | -2212217395085312
	goto eL
r1:
	yf = 9221120237041090560
	goto r2
e0:
	I6 = 0
	mV = Fn3674(m, I6, 4)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, _consts[132]))
	ev = mV + I7
	yg = base.I64_trunc_sat_f64_u(base.F64_abs(ar))
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = yg
	*(*int32)(unsafe.Add(a, uint32(ev))) = base.F64_lt(ar, float64(0))
	if uint64(yg) < 4294967296 {
		goto sV
	}
	mW = 2
sW:
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = mW
	mX = mV
	goto sU
sV:
	mW = 1
	goto sW
ah:
	gm = yh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(as)) | -2251799813685248
	goto eM
r3:
	if base.F64_ge(as, float64(0)) == 0 {
		goto sX
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		goto ah
	}
sX:
	if base.F64_ge(as, float64(2.251799813685248e+15)) == 0 {
		goto e1
	}
	if base.F64_lt(as, float64(2.251804108652544e+15)) == 0 {
		goto e1
	}
	m0 = base.I32_trunc_sat_f64_u(base.F64_add(as, float64(-2.251799813685248e+15)))
sY:
	gm = base.I64_extend_i32_u(m0) | -2212217395085312
	goto eM
r4:
	yk = 9221120237041090560
	goto r5
e1:
	I8 = 0
	mY = Fn3674(m, I8, 4)
	a = m.M
	I9 = *(*int32)(unsafe.Add(a, _consts[132]))
	ew = mY + I9
	yl = base.I64_trunc_sat_f64_u(base.F64_abs(as))
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = yl
	*(*int32)(unsafe.Add(a, uint32(ew))) = base.F64_lt(as, float64(0))
	if uint64(yl) < 4294967296 {
		goto sZ
	}
	mZ = 2
s0:
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = mZ
	m0 = mY
	goto sY
sZ:
	mZ = 1
	goto s0
r7:
	if base.F64_ge(I, float64(0)) == 0 {
		goto s1
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto r8
	}
s1:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto e2
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto e2
	}
	m3 = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
s2:
	gn = base.I64_extend_i32_u(m3) | -2212217395085312
	goto eN
r6:
	ym = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(ym) {
		goto s3
	}
	yn = ym
s4:
	gn = yn
	goto eN
s3:
	yn = 9221120237041090560
	goto s4
e2:
	Ja = 0
	m1 = Fn3674(m, Ja, 4)
	a = m.M
	Jb = *(*int32)(unsafe.Add(a, _consts[132]))
	ex = m1 + Jb
	yo = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = yo
	*(*int32)(unsafe.Add(a, uint32(ex))) = base.F64_lt(I, float64(0))
	if uint64(yo) < 4294967296 {
		goto s5
	}
	m2 = 2
s6:
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = m2
	m3 = m1
	goto s2
s5:
	m2 = 1
	goto s6
sa:
	if base.F64_ge(J, float64(0)) == 0 {
		goto s7
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto sb
	}
s7:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto e3
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto e3
	}
	m6 = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
s8:
	gp = base.I64_extend_i32_u(m6) | -2212217395085312
	goto eO
r9:
	yp = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(yp) {
		goto s9
	}
	yq = yp
ta:
	gp = yq
	goto eO
s9:
	yq = 9221120237041090560
	goto ta
e3:
	Jc = 0
	m4 = Fn3674(m, Jc, 4)
	a = m.M
	Jd = *(*int32)(unsafe.Add(a, _consts[132]))
	ey = m4 + Jd
	yr = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = yr
	*(*int32)(unsafe.Add(a, uint32(ey))) = base.F64_lt(J, float64(0))
	if uint64(yr) < 4294967296 {
		goto tb
	}
	m5 = 2
tc:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = m5
	m6 = m4
	goto s8
tb:
	m5 = 1
	goto tc
rT:
	Ji = Fn3696(m, m9, m8)
	a = m.M
	aw = Ji
	goto rU
ad:
	gs = yA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(at)) | -2251799813685248
	goto eE
rC:
	if base.F64_ge(at, float64(0)) == 0 {
		goto td
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		goto ad
	}
td:
	if base.F64_ge(at, float64(2.251799813685248e+15)) == 0 {
		goto e4
	}
	if base.F64_lt(at, float64(2.251804108652544e+15)) == 0 {
		goto e4
	}
	nf = base.I32_trunc_sat_f64_u(base.F64_add(at, float64(-2.251799813685248e+15)))
te:
	gs = base.I64_extend_i32_u(nf) | -2212217395085312
	goto eE
rD:
	yD = 9221120237041090560
	goto rE
e4:
	Jn = 0
	nd = Fn3674(m, Jn, 4)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, _consts[132]))
	eA = nd + Jo
	yE = base.I64_trunc_sat_f64_u(base.F64_abs(at))
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = yE
	*(*int32)(unsafe.Add(a, uint32(eA))) = base.F64_lt(at, float64(0))
	if uint64(yE) < 4294967296 {
		goto tf
	}
	ne = 2
tg:
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ne
	nf = nd
	goto te
tf:
	ne = 1
	goto tg
ae:
	gt = yF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(au)) | -2251799813685248
	goto eF
rF:
	if base.F64_ge(au, float64(0)) == 0 {
		goto th
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		goto ae
	}
th:
	if base.F64_ge(au, float64(2.251799813685248e+15)) == 0 {
		goto e5
	}
	if base.F64_lt(au, float64(2.251804108652544e+15)) == 0 {
		goto e5
	}
	ni = base.I32_trunc_sat_f64_u(base.F64_add(au, float64(-2.251799813685248e+15)))
ti:
	gt = base.I64_extend_i32_u(ni) | -2212217395085312
	goto eF
rG:
	yI = 9221120237041090560
	goto rH
e5:
	Jp = 0
	ng = Fn3674(m, Jp, 4)
	a = m.M
	Jq = *(*int32)(unsafe.Add(a, _consts[132]))
	eB = ng + Jq
	yJ = base.I64_trunc_sat_f64_u(base.F64_abs(au))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = yJ
	*(*int32)(unsafe.Add(a, uint32(eB))) = base.F64_lt(au, float64(0))
	if uint64(yJ) < 4294967296 {
		goto tj
	}
	nh = 2
tk:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = nh
	ni = ng
	goto ti
tj:
	nh = 1
	goto tk
rJ:
	if base.F64_ge(K, float64(0)) == 0 {
		goto tl
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto rK
	}
tl:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto e6
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto e6
	}
	nl = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
tm:
	gu = base.I64_extend_i32_u(nl) | -2212217395085312
	goto eG
rI:
	yK = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(yK) {
		goto tn
	}
	yL = yK
to:
	gu = yL
	goto eG
tn:
	yL = 9221120237041090560
	goto to
e6:
	Jr = 0
	nj = Fn3674(m, Jr, 4)
	a = m.M
	Js = *(*int32)(unsafe.Add(a, _consts[132]))
	eC = nj + Js
	yM = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = yM
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.F64_lt(K, float64(0))
	if uint64(yM) < 4294967296 {
		goto tp
	}
	nk = 2
tq:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = nk
	nl = nj
	goto tm
tp:
	nk = 1
	goto tq
rM:
	if base.F64_ge(L, float64(0)) == 0 {
		goto tr
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto rN
	}
tr:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto e7
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto e7
	}
	no = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
ts:
	gv = base.I64_extend_i32_u(no) | -2212217395085312
	goto eH
rL:
	yN = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(yN) {
		goto tt
	}
	yO = yN
tu:
	gv = yO
	goto eH
tt:
	yO = 9221120237041090560
	goto tu
e7:
	Jt = 0
	nm = Fn3674(m, Jt, 4)
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, _consts[132]))
	eD = nm + Ju
	yP = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = yP
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(L, float64(0))
	if uint64(yP) < 4294967296 {
		goto tv
	}
	nn = 2
tw:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = nn
	no = nm
	goto ts
tv:
	nn = 1
	goto tw
dK:
	if b6 != 0 {
		goto tx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4684708433918689280
ty:
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aa9
	nt = int32(*(*uint8)(unsafe.Add(a, _consts[753])))
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[449]))))
	eE = nt * 12
	cg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[450])))
	Jz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[451])))
	if uint32(Jz) <= uint32(cg) {
		goto tz
	}
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[450]))) = cg + nu
	JA = *(*int32)(unsafe.Add(a, _consts[452]))
	JB = 72
	*(*uint8)(unsafe.Add(a, uint32(JA+int32(uint32(cg)>>4)))) = uint8(JB)
	bs = cg
tA:
	JD = 0
	nv = *(*int32)(unsafe.Add(a, _consts[132]))
	ch = nv + bs
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = JD
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = 4
	nw = bs + 16
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = nw
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	base.MemoryFill(m, nv+nw, int32(0), int32(32))
	eF = f + bs
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(bs)
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if yR != 0 {
		goto tB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 0
e8:
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if yY != 0 {
		goto tC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 0
e9:
	y5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = y5
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = abV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = e
	abW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = abX
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	BR = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = BR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	y6 = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.I64_extend_i32_u(nZ) & y6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = y5
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	BS = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = BS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.I64_extend_i32_u(n0) & y6
	n1 = 4
	Fn1511(m, b+13392, n1)
	a = m.M
	abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = abZ
	agV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	n = f + base.I32_trunc_sat_f64_u(agV)
	agW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = agW
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(n0)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ab0)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(nZ)
	Kg = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(Kg)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = BR
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = BS
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 4684585563494285312
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(n1)
	n2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[902])))
	if n2 != 0 {
		goto tD
	}
	Kh = Fn3774(m, 159432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = base.F64_convert_i32_u(Kh)
	y7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = y7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = y7
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ab1
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ab3
	Fn2020(m, b+13392, b+1408, 1068056, b+1392)
	a = m.M
	Ki = m.ExcPending
	if Ki != 0 {
		goto a
	}
tE:
	ab4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ab5
	Fn1511(m, b+13392, 2)
	a = m.M
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ab7
	agX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	cu = f + base.I32_trunc_sat_f64_u(agX)
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(cu)+16)) = uint8(ab8)
	agY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(cu)+24)) = agY
	Kj = 1
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(Kj)
	n3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[905])))
	if n3 != 0 {
		goto tF
	}
	Kk = Fn3774(m, 159480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = base.F64_convert_i32_u(Kk)
	y8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y8
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ab9
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aca
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = acb
	Fn2020(m, b+13392, b+1376, 1068128, b+1360)
	a = m.M
	Kl = m.ExcPending
	if Kl != 0 {
		goto a
	}
tG:
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = acd
	n4 = 3
	Fn1511(m, b+13392, n4)
	a = m.M
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = acf
	agZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	ax = f + base.I32_trunc_sat_f64_u(agZ)
	ag0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(ax)+24)) = ag0
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(acg)
	ag1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(ax)+32)) = ag1
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+17)) = uint8(ach)
	ag2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*float64)(unsafe.Add(a, uint32(ax)+40)) = ag2
	aci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+18)) = uint8(aci)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(n4)
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[908])))
	if n5 != 0 {
		goto tH
	}
	Km = Fn3774(m, 159504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = base.F64_convert_i32_u(Km)
	y9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = y9
	acj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = acj
	ack = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ack
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = acl
	Fn2020(m, b+13392, b+1344, 1068200, b+1328)
	a = m.M
	Kn = m.ExcPending
	if Kn != 0 {
		goto a
	}
tI:
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acm
	acn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acn
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 1 < uint64(za+-1) {
		goto tJ
	}
	BT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	BU = float64(0)
	if base.F64_gt(BT, BU)|base.F64_lt(BT, BU) == 1 {
		goto fa
	}
fb:
	adj = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = adj
	adk = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = adk
	Fn3806(m, b+13392, b+848, 92344, 1219904)
	a = m.M
	KG = m.ExcPending
	if KG != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gw
	Fn3806(m, b+10416, b+832, 140752, 1219976)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = zj
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = adm
	adn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ado
	adp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = adp
	adq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = adq
	Fn2469(m, b+13392, b+816, b+800, b+784, b+768)
	a = m.M
	KI = m.ExcPending
	if KI != 0 {
		goto a
	}
tK:
	adr = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = adr
	ads = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ads
	Fn3806(m, b+13392, b+752, 92344, 1220048)
	a = m.M
	KJ = m.ExcPending
	if KJ != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gy
	Fn3806(m, b+13392, b+736, 159408, 1220120)
	a = m.M
	KK = m.ExcPending
	if KK != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gA
	adt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = adt
	adu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = adw
	Fn2464(m, b+13392, b+720, b+704, b+688)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	adx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = adx
	ady = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ady
	goto dL
dJ:
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aaX
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aa0
	nq = Fn3800(m, b+1792, b+1776)
	a = m.M
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 2
	if nq == 1 {
		goto tL
	}
	BP = float64(0)
tM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = BP
	if nq != 1 {
		goto dL
	}
	goto dK
ox:
	BO = float64(1)
	goto oy
tL:
	BP = float64(1)
	goto tM
tx:
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if aa1 == 1 {
		nr = b + 10880
		goto tN
	}
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aa3
	Fn1523(m, b+13392, b+1760)
	a = m.M
	Jx = m.ExcPending
	if Jx != 0 {
		goto a
	}
	nr = b + 13392
tN:
	agR = *(*float64)(unsafe.Add(a, uint32(nr)))
	aa4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aa4 == 1 {
		ns = l0
		goto tO
	}
	aa5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aa5
	aa6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aa6
	Fn1523(m, b+13376, b+1744)
	a = m.M
	Jy = m.ExcPending
	if Jy != 0 {
		goto a
	}
	ns = b + 13376
tO:
	agS = *(*float64)(unsafe.Add(a, uint32(ns)))
	if base.F64_gt(base.F64_sub(agR, agS), float64(5)) != 0 {
		goto tP
	}
	BQ = float64(159224)
tQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = BQ
	yQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = yQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = yQ
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aa7
	goto ty
tP:
	BQ = float64(159200)
	goto tQ
tz:
	JC = Fn3696(m, nu, 72)
	a = m.M
	bs = JC
	goto tA
tB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	agT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	nx = base.B2i32(yR != 7) | base.B2i32(base.I32_trunc_sat_f64_u(agT) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(nx)
	if nx != 1 {
		goto e8
	}
	JE = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if JE == 0 {
		goto tR
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = yT
	yU = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = yU
	yV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = yS
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = yU
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = yV
	Fn1777(m, b+13392, b+1728, b+1712, -378767545)
	a = m.M
	JF = m.ExcPending
	if JF != 0 {
		goto a
	}
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = abb
	JG = 2
	ny = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(ny<<1)+uint32(_consts[449]))))
	eG = ny * 12
	ci = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[450])))
	JH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[451])))
	if uint32(JH) <= uint32(ci) {
		goto tS
	}
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[450]))) = ci + nz
	JI = *(*int32)(unsafe.Add(a, _consts[452]))
	JJ = 72
	*(*uint8)(unsafe.Add(a, uint32(JI+int32(uint32(ci)>>4)))) = uint8(JJ)
	a5 = ci
tT:
	nA = 0
	JL = *(*int32)(unsafe.Add(a, _consts[132]))
	cj = JL + a5
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = nA
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = JG
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = a5 + 16
	*(*int32)(unsafe.Add(a, uint32(cj))) = nA
	nB = f + a5
	nC = 1
	*(*int32)(unsafe.Add(a, uint32(nB))) = nC
	*(*int64)(unsafe.Add(a, uint32(nB)+16)) = -536561674195448
	abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = abd
	Fn3768(m, a5, nC, b+1696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_u(a5)
	yW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = yW
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = yW
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = abi
	Fn2464(m, b+13392, b+1680, b+1664, b+1648)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = abk
tU:
	abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = abv
	goto e8
tR:
	JN = 2
	nD = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD<<1)+uint32(_consts[449]))))
	eH = nD * 12
	ck = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[450])))
	JO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[451])))
	if uint32(JO) <= uint32(ck) {
		goto tV
	}
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[450]))) = ck + nE
	JP = *(*int32)(unsafe.Add(a, _consts[452]))
	JQ = 72
	*(*uint8)(unsafe.Add(a, uint32(JP+int32(uint32(ck)>>4)))) = uint8(JQ)
	a6 = ck
tW:
	nF = 0
	JS = *(*int32)(unsafe.Add(a, _consts[132]))
	cl = JS + a6
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = nF
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = JN
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a6 + 16
	*(*int32)(unsafe.Add(a, uint32(cl))) = nF
	nG = f + a6
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(nG))) = eI
	*(*int64)(unsafe.Add(a, uint32(nG)+16)) = -536561674195448
	abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = abm
	Fn3768(m, a6, eI, b+1632)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(a6)
	nH = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nI = 72
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(nH<<(uint(eI)%32))+uint32(_consts[449]))))
	eJ = nH * 12
	cm = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[450])))
	JT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[451])))
	if uint32(JT) <= uint32(cm) {
		goto tX
	}
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[450]))) = cm + nJ
	JU = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(JU+int32(uint32(cm)>>4)))) = uint8(nI)
	bt = cm
tY:
	cn = f + bt
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bt + 16
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = nK
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = abn
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = abo
	Fn3768(m, bt, nK, b+1616)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = base.F64_convert_i32_u(bt)
	yX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = yX
	abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = abr
	Fn1774(m, b+13392, b+1600, b+1584)
	a = m.M
	JW = m.ExcPending
	if JW != 0 {
		goto a
	}
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = abs
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = abt
	goto tU
tS:
	JK = Fn3696(m, nz, 72)
	a = m.M
	a5 = JK
	goto tT
tV:
	JR = Fn3696(m, nE, 72)
	a = m.M
	a6 = JR
	goto tW
tX:
	JV = Fn3696(m, nJ, nI)
	a = m.M
	bt = JV
	goto tY
tC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 2
	agU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	nL = base.B2i32(yY != 7) | base.B2i32(base.I32_trunc_sat_f64_u(agU) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(nL)
	if nL != 1 {
		goto e9
	}
	JX = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if JX == 0 {
		goto tZ
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = y0
	y1 = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = y1
	y2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = y2
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = y0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = y2
	Fn1777(m, b+13392, b+1568, b+1552, -378767545)
	a = m.M
	JY = m.ExcPending
	if JY != 0 {
		goto a
	}
	abw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = abx
	JZ = 2
	nM = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(nM<<1)+uint32(_consts[449]))))
	eK = nM * 12
	co = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[450])))
	J0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[451])))
	if uint32(J0) <= uint32(co) {
		goto t0
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[450]))) = co + nN
	J1 = *(*int32)(unsafe.Add(a, _consts[452]))
	J2 = 72
	*(*uint8)(unsafe.Add(a, uint32(J1+int32(uint32(co)>>4)))) = uint8(J2)
	a7 = co
t1:
	nO = 0
	J4 = *(*int32)(unsafe.Add(a, _consts[132]))
	cp = J4 + a7
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = nO
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = JZ
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(cp))) = nO
	nP = f + a7
	nQ = 1
	*(*int32)(unsafe.Add(a, uint32(nP))) = nQ
	*(*int64)(unsafe.Add(a, uint32(nP)+16)) = -536561674195424
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = abz
	Fn3768(m, a7, nQ, b+1536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = base.F64_convert_i32_u(a7)
	y3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = y3
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = y3
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = abE
	Fn2464(m, b+13392, b+1520, b+1504, b+1488)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = abG
t2:
	abQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = abR
	goto e9
tZ:
	J6 = 2
	nR = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(nR<<1)+uint32(_consts[449]))))
	eL = nR * 12
	cq = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[450])))
	J7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[451])))
	if uint32(J7) <= uint32(cq) {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[450]))) = cq + nS
	J8 = *(*int32)(unsafe.Add(a, _consts[452]))
	J9 = 72
	*(*uint8)(unsafe.Add(a, uint32(J8+int32(uint32(cq)>>4)))) = uint8(J9)
	a8 = cq
t4:
	nT = 0
	Kb = *(*int32)(unsafe.Add(a, _consts[132]))
	cr = Kb + a8
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = nT
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = J6
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = a8 + 16
	*(*int32)(unsafe.Add(a, uint32(cr))) = nT
	nU = f + a8
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(nU))) = eM
	*(*int64)(unsafe.Add(a, uint32(nU)+16)) = -536561674195424
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = abH
	abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = abI
	Fn3768(m, a8, eM, b+1472)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(a8)
	nV = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	nW = 72
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(nV<<(uint(eM)%32))+uint32(_consts[449]))))
	eN = nV * 12
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[450])))
	Kc = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[451])))
	if uint32(Kc) <= uint32(cs) {
		goto t5
	}
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[450]))) = cs + nX
	Kd = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(Kd+int32(uint32(cs)>>4)))) = uint8(nW)
	bu = cs
t6:
	ct = f + bu
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bu + 16
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = nY
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = abK
	Fn3768(m, bu, nY, b+1456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = base.F64_convert_i32_u(bu)
	y4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = y4
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y4
	abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = abN
	Fn1774(m, b+13392, b+1440, b+1424)
	a = m.M
	Kf = m.ExcPending
	if Kf != 0 {
		goto a
	}
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = abP
	goto t2
t0:
	J3 = Fn3696(m, nN, 72)
	a = m.M
	a7 = J3
	goto t1
t3:
	Ka = Fn3696(m, nS, 72)
	a = m.M
	a8 = Ka
	goto t4
t5:
	Ke = Fn3696(m, nX, nW)
	a = m.M
	bu = Ke
	goto t6
tD:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(n2)
	goto tE
tF:
	*(*uint16)(unsafe.Add(a, uint32(cu)+6)) = uint16(n3)
	goto tG
tH:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(n5)
	goto tI
fa:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = zc
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = zc
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = zb
	Fn3806(m, b+13392, b+1296, 145608, 1219472)
	a = m.M
	Kp = m.ExcPending
	if Kp != 0 {
		goto a
	}
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ze
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ze
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = zd
	acq = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = acq
	acr = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = acr
	Fn3806(m, b+10400, b+1280, 92344, 1219544)
	a = m.M
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = act
	Fn3806(m, b+10384, b+1264, 140752, 1219616)
	a = m.M
	Kr = m.ExcPending
	if Kr != 0 {
		goto a
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if Ks != 6 {
		goto t7
	}
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = acv
	Fn1927(m, b+8384, b+1136)
	a = m.M
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	if 1 < uint64(zf+-1) {
		goto t8
	}
	BV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
	BW = float64(0)
	if base.F64_gt(BV, BW)|base.F64_lt(BV, BW) == 1 {
		goto fc
	}
fd:
	acY = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = acY
	acZ = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = acZ
	Fn3806(m, b+10336, b+992, 92344, 1219832)
	a = m.M
	KA = m.ExcPending
	if KA != 0 {
		goto a
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	n7 = 72
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(n6<<1)+uint32(_consts[449]))))
	eO = n6 * 12
	cv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[450])))
	KB = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[451])))
	if uint32(KB) <= uint32(cv) {
		goto t9
	}
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[450]))) = cv + n8
	KC = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(KC+int32(uint32(cv)>>4)))) = uint8(n7)
	a9 = cv
ua:
	cw = f + a9
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = a9 + 16
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = n9
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ac1
	Fn3768(m, a9, n9, b+976)
	a = m.M
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ac3
	Fn3768(m, a9, 1, b+960)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = base.F64_convert_i32_u(a9)
	zi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = zi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = zi
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ac8
	Fn1776(m, b+13392, b+944, b+928, b+912)
	a = m.M
	KE = m.ExcPending
	if KE != 0 {
		goto a
	}
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ada
ub:
	adb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = adc
uc:
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = add
	ade = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ade
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = adi
	Fn2464(m, b+13392, b+896, b+880, b+864)
	a = m.M
	KF = m.ExcPending
	if KF != 0 {
		goto a
	}
	goto tK
tJ:
	if za == 0 {
		goto fb
	}
	aco = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = acp
	Ko = Fn3680(m, b+1312)
	a = m.M
	if Ko == 0 {
		goto fb
	}
	goto fa
t7:
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = acL
	Fn3806(m, b+10288, b+1248, 86128, 1678112)
	a = m.M
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	acM = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = acM
	acN = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = acN
	Fn3806(m, b+10272, b+1232, 92344, 1678184)
	a = m.M
	Ky = m.ExcPending
	if Ky != 0 {
		goto a
	}
	acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = acX
	Fn3633(m, b+10368, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	goto uc
fc:
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = zh
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = zh
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = zg
	Fn3806(m, b+10320, b+1104, 86128, 1219688)
	a = m.M
	Ku = m.ExcPending
	if Ku != 0 {
		goto a
	}
	acy = *(*int64)(unsafe.Add(a, _consts[276]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = acy
	acz = *(*int64)(unsafe.Add(a, _consts[278]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = acz
	Fn3806(m, b+10304, b+1088, 92344, 1219760)
	a = m.M
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = acB
	acC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = acJ
	Fn3633(m, b+10352, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	Kw = m.ExcPending
	if Kw != 0 {
		goto a
	}
	goto ub
t8:
	if zf == 0 {
		goto fd
	}
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = acx
	Kt = Fn3680(m, b+1120)
	a = m.M
	if Kt == 0 {
		goto fd
	}
	goto fc
t9:
	KD = Fn3696(m, n8, n7)
	a = m.M
	a9 = KD
	goto ua
f9:
	if 9218868437227405311 < base.I64_reinterpret_f64(bi)&9223372036854775807 {
		ob = 0
		goto ud
	}
	BY = float64(4.294967296e+09)
	g6 = base.F64_copysign(base.F64_sub(bi, base.F64_mul(base.F64_trunc(base.F64_mul(bi, float64(2.3283064365386963e-10))), BY)), bi)
	if base.F64_lt(g6, float64(0)) != 0 {
		goto ue
	}
	BZ = g6
uf:
	ob = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(BZ))
ud:
	oc = ob
	goto ga
ue:
	BZ = base.F64_add(g6, BY)
	goto uf
gd:
	if 9218868437227405311 < base.I64_reinterpret_f64(aV)&9223372036854775807 {
		od = 0
		goto ug
	}
	B1 = float64(4.294967296e+09)
	g7 = base.F64_copysign(base.F64_sub(aV, base.F64_mul(base.F64_trunc(base.F64_mul(aV, float64(2.3283064365386963e-10))), B1)), aV)
	if base.F64_lt(g7, float64(0)) != 0 {
		goto uh
	}
	B2 = g7
ui:
	od = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B2))
ug:
	oe = od
	goto ge
uh:
	B2 = base.F64_add(g7, B1)
	goto ui
gf:
	B3 = float64(1)
	goto gg
gj:
	if 9218868437227405311 < base.I64_reinterpret_f64(bj)&9223372036854775807 {
		og = 0
		goto uj
	}
	B5 = float64(4.294967296e+09)
	g8 = base.F64_copysign(base.F64_sub(bj, base.F64_mul(base.F64_trunc(base.F64_mul(bj, float64(2.3283064365386963e-10))), B5)), bj)
	if base.F64_lt(g8, float64(0)) != 0 {
		goto uk
	}
	B6 = g8
ul:
	og = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B6))
uj:
	oh = og
	goto gk
uk:
	B6 = base.F64_add(g8, B5)
	goto ul
gn:
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		oi = 0
		goto um
	}
	B8 = float64(4.294967296e+09)
	g9 = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), B8)), aW)
	if base.F64_lt(g9, float64(0)) != 0 {
		goto un
	}
	B9 = g9
uo:
	oi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B9))
um:
	oj = oi
	goto gp
un:
	B9 = base.F64_add(g9, B8)
	goto uo
gq:
	Ca = float64(1)
	goto gr
gI:
	Fn3694(m, 42, 85048)
	a = m.M
	Lp = m.ExcPending
	if Lp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	Fn3694(m, 42, 85048)
	a = m.M
	Lo = m.ExcPending
	if Lo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
up:
	Fn3694(m, 42, 85048)
	a = m.M
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	adZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adZ
	ahe = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ahe
	KY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if KY == 0 {
		goto up
	}
	ad0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad0
	ad1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad3
	Fn1559(m, b+13392, b+400, 148488, b+384, 1220264, 1)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ad5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	zA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[755]))))
	ahf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[761])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ahf
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zA
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	ad7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad8
	Fn2464(m, b+13392, b+368, b+352, b+336)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	goto r
gt:
	ol = base.I32_wrap_i64(zz)
	if ol&-129 != 67 {
		goto uq
	}
	if cy&127 == 67 {
		goto ur
	}
uq:
	if ol == cy {
		goto us
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4607182418800017408
	goto f
ur:
	adV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = adW
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = adX
	adY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = adY
	om = Fn3787(m, b+432, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	if om != 0 {
		goto ut
	}
	Cd = float64(1)
uu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Cd
	if om != 0 {
		goto r
	}
	goto f
us:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	KX = base.B2i32(base.I32_trunc_sat_f64_u(cO) != base.I32_trunc_sat_f64_u(bx))
	if base.I32_trunc_sat_f64_u(cO) != base.I32_trunc_sat_f64_u(bx) {
		goto uv
	}
	Cc = float64(0)
uw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Cc
	if base.I32_trunc_sat_f64_u(cO) != base.I32_trunc_sat_f64_u(bx) {
		goto f
	}
	goto r
uv:
	Cc = float64(1)
	goto uw
ut:
	Cd = float64(0)
	goto uu
gG:
	Ch = float64(1)
	goto gH
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cV, b, cW, cX, cY, y, cZ, c0, c1, ap, aq, ar, c2, c3, as, at int32
	var au, c4, c5, i, e, J, c6, c7, c8, c9, da, av, z, db, aw, dc int32
	var dd, de, df, dg, dh, di, dj, dk, K, dl, dm, ax, dn, C, ay, do int32
	var dp, dq, dr, c, ds, dt, du, dv, dw, dx, dy, az, aA, aB, dz, dA int32
	var aC, aD, aE, dB, dC, dD, dE, dF, dG, dH, dI, aF, aG, aH, dJ, dK int32
	var dL, dM, dN, aI, aJ, aK, aL, dO, L, dP, dQ, dR, dS, aM, aN, aO int32
	var dT, aP, aQ, aR, N, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, aS, aT, j, aU, eb, ec, ed, aV, aW, aX int32
	var aY, ee, ef, aZ, a0, a1, eg, a2, a3, a4, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, a5, O, eA int32
	var eB, eC, eD, eE, eF, a6, a7, a8, eG, eH, a9, eI, ba, g, eJ, bb int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bc, bd, be, P int32
	var D, eW, eX, eY, A, E, bf, eZ, e0, e1 int32
	var d, e2, e3, e4, e5, bg, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, bh, bi, fh, fi, fj, fk, fl, F, bj, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, bk, bl, fv, fw, fx, fy, bm, bn, fz, fA, fB, fC, bo int64
	var bp, fD, fE, fF, fG, fH, fI, fJ, bq, br, fK, fL, bs, Q, fM, fN int64
	var fO, fP, fQ, fR, fS, bt, fT, fU, fV, fW, fX, fY, fZ, bu, f0, f1 int64
	var f2, G, f3, f4, R, f5, f6, f7, f8, bv, f9, ga, S, bw, bx, gb int64
	var gc, by, bz, bA, T, gd, ge, gf, gg, gh, gi, gj, bB, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bC, bD, gB int64
	var gC, gD, gE, gF, bE, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, gT, gU, bF, gV, gW, gX, gY, gZ, g0, g1, g2, g3, bG, bH int64
	var g4, g5, g6, g7, g8, bI, g9, ha, hb, f, bJ, bK, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, bL, bM, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, U, hB, hC, hD, bN, hE, bO, hF, hG int64
	var hH, hI, bP, bQ, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, bR, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, bS, bT, ih, ii, bU, bV, ij, ik, bW, bX int64
	var il, im, in, io, bY, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, V, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var bZ, k, b0, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, b1 int64
	var b2, jx, jy, jz, jA, jB, b3, jC, jD, jE, jF, jG, W, X, jH, b4 int64
	var jI, jJ, jK, b5, b6, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int64
	var jW, b7, b8, b9, ca, jX, jY, cb, cc, jZ, j0, j1, j2, j3, j4, h int64
	var cd, j5, j6, j7, j8, j9, ka, kb, kc, kd int64
	var l, ce, Y, cf, n, cg, Z, ch, ke, ci, aa, cj, kf, kg, ck, kh float64
	var ki, kj, cl, cm, kk, H, ab, ac, kl, km, cn, kn, ko, o, co, ad float64
	var cp, p, cq, ae, cr, kp, q, cs, af, ct, r, cu, ag, cv, cw, kq float64
	var cx, cy, s, cz, ah, cA, t, cB, ai, cC, B, cD, cE, aj, cF, kr float64
	var ks, cG, kt, ku, kv, kw, u, cH, ak, cI, v, cJ, al, cK, w, cL float64
	var am, cM, cN, cO, cP, kx, ky, kz, x, cQ, an, cR, I, cS, ao, kA float64
	var kB, kC, cT, cU float64
	cV = m.G0
	b = cV - 5248
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(cW-(b+3136)) < 131073 {
		goto n
	}
	Fn1427(m, b+3136)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e3
	Fn3806(m, b+3104, b+2464, 150192, 1658744)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e5
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = base.I32_wrap_i64(bg)
	if y != 9 {
		goto A
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e7
	Fn1996(m, b+5232, b+2432)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e9
B:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if fe == 1 {
		ap = b + 3104
		goto C
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fg
	Fn1523(m, b+5232, b+2416)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ap = b + 5232
C:
	l = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
E:
	if y == 0 {
		goto F
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bh
	bi = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bi
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bh
	Fn1777(m, b+3088, b+2400, b+2384, -1554927784)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if fj == 1 {
		as = b + 3088
		goto G
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fl
	Fn1523(m, b+5216, b+2368)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	as = b + 5216
G:
	n = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	F = bg & 4294967295
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(au & -129)
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bj
	Fn1559(m, b+5232, b+2352, 48512, b+2336, 1658888, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fq
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c5 != 7 {
		goto o
	}
	ke = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ke) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	ci = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ci
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	e = i + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3600)))
	aa = *(*float64)(unsafe.Add(a, uint32(e)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto J
	}
	cj = float64(0)
	if base.F64_gt(aa, cj)|base.F64_lt(aa, cj) == 1 {
		goto p
	}
q:
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kd
	Fn1168(m, l0, l1, b+16, b)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
c:
	m.G0 = b + 5248
	return
a:
	return
A:
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fb
	Fn3806(m, b+5232, b+2448, 48512, 1658816)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fd
	goto B
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aq = 0
		goto K
	}
	ce = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ce)), l)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto L
	}
	cf = Y
M:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
K:
	ar = aq
	goto E
L:
	cf = base.F64_add(Y, ce)
	goto M
r:
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j2
	Fn472(m, b+5232, l1, b+144, b+128)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bc = 72
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[786])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[449]))))
	P = bd * 12
	D = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[450])))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[451])))
	if uint32(eW) <= uint32(D) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[450]))) = D + be
	eX = *(*int32)(unsafe.Add(a, _consts[452]))
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(D)>>4)))) = uint8(bc)
	A = D
O:
	E = i + A
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A + 16
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j4
	Fn3768(m, A, bf, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(A)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	Fn236(m, b+2800, l1, b+96, b+80, b+64, b+48)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j9
	Fn3692(m, b+32)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cb = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cb
	goto r
P:
	Fn3694(m, 42, 85048)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn3694(m, 42, 85048)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cU
	if base.I32_wrap_i64(b7) != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto r
	}
R:
	if F == 0 {
		goto P
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b9
	ca = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ca
	jX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jX
	Fn1559(m, b+5232, b+176, 148216, b+160, 1660184, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
t:
	Fn410(m, b+3024, l1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ba = 4
	Fn1511(m, b+3008, ba)
	a = m.M
	kA = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	g = i + base.I32_trunc_sat_f64_u(kA)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ao
	kB = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = kB
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(jH)
	eJ = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(eJ)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[925])))
	if bb != 0 {
		goto S
	}
	eK = Fn3774(m, 228552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(eK)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jK
	Fn2020(m, b+5232, b+320, 1086416, b+304)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
T:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b6
	jL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	Fn1559(m, b+5232, b+288, 149152, b+272, 1659968, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jO
	Fn1155(m, b+3120, l1, b+256)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if eO == 0 {
		goto Q
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jS
	Fn1559(m, b+2992, b+240, 5712, b+224, 1660040, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jW
	Fn1559(m, b+2976, b+208, 146088, b+192, 1660112, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+3728)) = uint8(F)
	kC = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+3720)) = kC
	if uint32(y) < 3 {
		goto U
	}
	Fn3723(m, l1)
	a = m.M
U:
	eR = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+3760)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(e)+3752)) = 0
	Fn3723(m, l1)
	a = m.M
	b7 = X
	cT = ao
	cU = float64(0)
	b8 = 7
	goto s
u:
	a9 = base.I32_trunc_sat_f64_u(I)
	if a9 != 0 {
		X = W
		ao = I
		goto t
	}
	if a9 != 0 {
		goto V
	}
	cS = float64(0)
W:
	b7 = W
	cT = I
	cU = cS
	b8 = 2
	goto s
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l4))) = H
	if ax != 7 {
		X = G
		ao = H
		goto t
	}
	W = G
	I = H
	goto u
X:
	Fn3694(m, 42, 85048)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto c
v:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jf
	Fn3806(m, b+5232, b+1280, 194936, 1661408)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jg
	*(*float64)(unsafe.Add(a, uint32(l2))) = kx
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ji
	Fn3806(m, b+3008, b+1264, 161648, 1661480)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jk
	Fn483(m, b+5232, l1, b+1248)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(bZ)
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = ky
	if uint32(base.I32_wrap_i64(bZ)) < 3 {
		goto Y
	}
	Fn3723(m, l1)
	a = m.M
Y:
	*(*uint8)(unsafe.Add(a, uint32(c)+3728)) = uint8(F)
	kz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+3720)) = kz
	if uint32(y) < 3 {
		goto Z
	}
	Fn3723(m, l1)
	a = m.M
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cw
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3792)) = uint8(a5)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3784)) = k
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = 4607182418800017408
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3648)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+3640)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+3616)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(c)+3608)) = k
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3744)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+3736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = k
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jm
	eA = Fn3804(m, b+1232, b+1216)
	a = m.M
	if eA != 0 {
		goto aa
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jq
	Fn411(m, b+5232, l1, b+1200, b+1184)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
aa:
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ju
	Fn1168(m, b+5232, l1, b+1168, b+1152)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jw
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eD == 0 {
		goto X
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b1
	b2 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b2
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b1
	Fn1777(m, b+2912, b+1136, b+1120, -1554927784)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if jz == 1 {
		a6 = b + 2912
		goto ab
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jB
	Fn1523(m, b+5216, b+1104)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	a6 = b + 5216
ab:
	x = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
ad:
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_s(a8 | 134221824)
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b3
	Fn1559(m, b+5232, b+1088, 48512, b+1072, 1661552, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto d
ae:
	Fn3694(m, 42, 85048)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn3694(m, 42, 85048)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3694(m, 42, 85048)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn3694(m, 42, 85048)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn3694(m, 42, 85048)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3694(m, 42, 85048)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 85048)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		at = 0
		goto ak
	}
	cg = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cg)), n)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto al
	}
	ch = Z
am:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
ak:
	au = at
	goto I
al:
	ch = base.F64_add(Z, cg)
	goto am
o:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ga
	Fn3806(m, b+5232, b+2320, 149152, 1660256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = S
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bw
	bx = S & 4294967295
	if bx != 7 {
		goto an
	}
	kl = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(kl) == 0 {
		goto ao
	}
an:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gc
	Fn3806(m, b+5232, b+2304, 155488, 1660328)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = by
	km = *(*float64)(unsafe.Add(a, uint32(l3)))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dr = *(*int32)(unsafe.Add(a, _consts[132]))
	c = dr + l1
	cn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[618])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = cn
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[615]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = T
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gd
	Fn3806(m, b+5200, b+2288, 91560, 1586384)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gj
	Fn401(m, b+5184, l1, b+2272, b+2256, b+2240)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	kn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[752])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = kn
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[749]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bB
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gp
	Fn401(m, b+5184, l1, b+2224, b+2208, b+2192)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[745]))))
	if dv != 7 {
		goto g
	}
	ko = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[750])))
	if base.I32_trunc_sat_f64_u(ko) != 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[745]))) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[750]))) = km
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto g
	}
	Fn3723(m, l1)
	a = m.M
g:
	if ar&128 == 0 {
		goto ap
	}
	if y != 9 {
		goto aq
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gr
	Fn1996(m, b+5232, b+2160)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gt
ar:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if gy == 1 {
		az = b + 3104
		goto as
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gA
	Fn1523(m, b+5232, b+2144)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	az = b + 5232
as:
	o = *(*float64)(unsafe.Add(a, uint32(az)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
au:
	if aB&256 == 0 {
		goto av
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bC
	bD = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bD
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bC
	Fn1777(m, b+2960, b+2128, b+2112, -1554927784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if gD == 1 {
		aC = b + 2960
		goto aw
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gF
	Fn1523(m, b+5216, b+2096)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aC = b + 5216
aw:
	p = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ay:
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_s(aE & -257)
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bE
	Fn1559(m, b+5232, b+2080, 48512, b+2064, 1660472, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gQ
	Fn438(m, b+5232, l1, b+2048, b+2032, b+2016)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gS
	goto d
p:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fu
	Fn3806(m, b+5232, b+720, 123240, 1658960)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	c8 = Fn3786(m, b+704, 101752, 6)
	a = m.M
	if c8 == 0 {
		goto az
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fy
	Fn1168(m, l2, l1, b+688, b+672)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bm
	bn = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bn
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bm
	Fn1559(m, b+3072, b+656, 148216, b+640, 1659752, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fC
	av = 2
	Fn1511(m, b+3040, av)
	a = m.M
	kf = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	z = i + base.I32_trunc_sat_f64_u(kf)
	db = 1793
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(db)
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bo
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[926])))
	if aw != 0 {
		goto aA
	}
	dc = Fn3774(m, 228520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(dc)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	Fn2020(m, b+5232, b+624, 1086344, b+608)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aB:
	de = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if de == 0 {
		goto aj
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fJ
	Fn1559(m, b+5232, b+592, 149152, b+576, 1659824, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bq
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	Fn979(m, l0, l1, b+560, b+544)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
J:
	if J&255 == 0 {
		goto q
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fs
	c6 = Fn3680(m, b+736)
	a = m.M
	if c6 == 0 {
		goto q
	}
	goto p
az:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kg = *(*float64)(unsafe.Add(a, uint32(l3)))
	ck = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[618])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = ck
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[615]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fM
	Fn3806(m, b+5200, b+528, 91560, 1586384)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fS
	Fn401(m, b+5184, l1, b+512, b+496, b+480)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	kh = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[752])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = kh
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[749]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fX
	Fn401(m, b+5184, l1, b+464, b+448, b+432)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[745]))))
	if dk != 7 {
		goto h
	}
	ki = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[750])))
	if base.I32_trunc_sat_f64_u(ki) != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[745]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[750]))) = kg
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto h
	}
	Fn3723(m, l1)
	a = m.M
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ci
	kj = *(*float64)(unsafe.Add(a, uint32(e)+3752))
	*(*float64)(unsafe.Add(a, uint32(l2))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3760)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto aC
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto w
	}
	goto e
aA:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aw)
	goto aB
w:
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bu
	kk = *(*float64)(unsafe.Add(a, uint32(e)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = kk
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	Fn1170(m, l4, l1, b+400, b+384)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = base.I32_wrap_i64(G)
	if ax != 7 {
		goto aD
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto b
	}
aD:
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f4
	Fn3806(m, b+5232, b+368, 101320, 1659896)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	ac = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[559])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[557]))))
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = base.I64_extend_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = ac
	if R != 1 {
		goto aE
	}
	if C != 1 {
		goto b
	}
	if base.F64_eq(ab, ac) != 0 {
		goto f
	}
b:
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	W = bv
	I = float64(0)
	goto u
aC:
	if K&255 == 0 {
		goto e
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fZ
	dl = Fn3680(m, b+416)
	a = m.M
	if dl == 0 {
		goto e
	}
	goto w
aE:
	ay = base.I32_wrap_i64(R)
	if ay&-129 != 67 {
		goto aF
	}
	if C&127 == 67 {
		goto aG
	}
aF:
	if ay != C {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ab) != base.I32_trunc_sat_f64_u(ac) {
		goto b
	}
	goto f
aG:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f8
	do = Fn3787(m, b+352, b+336)
	a = m.M
	if do != 0 {
		goto f
	}
	goto b
ao:
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ig
	Fn3806(m, b+5232, b+1056, 146088, 1661624)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bS
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ii
	Fn3806(m, b+5232, b+1040, 123240, 1661696)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bU
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ik
	Fn3806(m, b+5232, b+1024, 90728, 1661768)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bW
	aS = 2
	Fn1511(m, b+5232, aS)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = im
	aT = *(*int32)(unsafe.Add(a, _consts[132]))
	ku = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	j = aT + base.I32_trunc_sat_f64_u(ku)
	kv = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = kv
	in = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(in)
	kw = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = kw
	io = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(io)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aS)
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[927])))
	if aU != 0 {
		goto aH
	}
	eb = Fn3774(m, 228600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(eb)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bY
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ir
	Fn2020(m, b+5232, b+1008, 1086488, b+992)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
aI:
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if is == 1 {
		aV = l4
		goto aJ
	}
	it = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iu
	Fn1523(m, b+5232, b+976)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aV = b + 5232
aJ:
	u = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	aY = int32(uint32(aX)>>29) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(aY)
	if aY == 0 {
		goto aM
	}
	iv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iy
	Fn3806(m, b+5232, b+960, 148216, 1661840)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if iB == 1 {
		aZ = b + 3088
		goto aN
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iD
	Fn1523(m, b+5232, b+944)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aZ = b + 5232
aN:
	v = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aP:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if iE == 1 {
		a2 = b + 3072
		goto aQ
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iG
	Fn1523(m, b+5216, b+928)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a2 = b + 5216
aQ:
	w = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	if a4&a1 != 0 {
		goto aT
	}
	cN = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = cN
aM:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = V
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iH
	if 1 < uint64(V+-1) {
		goto aV
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto x
	}
i:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iP
	Fn1154(m, l2, l1, b+880, b+864)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iT
	Fn3806(m, b+5232, b+848, 88000, 1661912)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iV
	el = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if el == 0 {
		goto ag
	}
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iZ
	Fn1559(m, b+5232, b+832, 88000, b+816, 1661984, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = i1
	if F == 0 {
		goto af
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i5
	Fn1559(m, b+5232, b+800, 146088, b+784, 1662056, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i7
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eo == 0 {
		goto ae
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jb
	Fn1559(m, b+5232, b+768, 5712, b+752, 1662128, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jd
	goto c
ap:
	Fn1157(m, b+5232, l1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if he == 1 {
		aI = l4
		goto aW
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hg
	Fn1523(m, b+5232, b+1776)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aI = b + 5232
aW:
	r = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	aL = int32(uint32(aK)>>29) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(aL)
	if aL == 0 {
		goto aZ
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hi
	Fn1171(m, b+3104, l1, b+1760)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	cw = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = cw
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[699]))))
	kq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[702])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto a0
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) != 1 {
		goto j
	}
y:
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hu
	Fn3806(m, b+3040, b+1664, 148232, 1661120)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if hv == 1 {
		aM = b + 3056
		goto a1
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hx
	Fn1523(m, b+5232, b+1648)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aM = b + 5232
a1:
	s = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a3:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if hy == 1 {
		aP = b + 3040
		goto a4
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hA
	Fn1523(m, b+5216, b+1632)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aP = b + 5216
a4:
	t = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a5
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a6:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[699]))))
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[702])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = B
	U = base.I64_extend_i32_u(N) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = U
	if 1 < uint32((N+-1)&255) {
		goto a7
	}
	cD = float64(0)
	if base.F64_gt(B, cD)|base.F64_lt(B, cD) != 1 {
		goto k
	}
	aj = B
a8:
	cF = float64(0)
	if base.F64_gt(aj, cF)|base.F64_lt(aj, cF) == 1 {
		goto z
	}
	goto v
aq:
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gv
	Fn3806(m, b+5232, b+2176, 48512, 1660400)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gx
	goto ar
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aA = 0
		goto a9
	}
	co = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), co)), o)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto ba
	}
	cp = ad
bb:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
a9:
	aB = aA
	goto au
ba:
	cp = base.F64_add(ad, co)
	goto bb
av:
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gU
	Fn3806(m, b+5232, b+2000, 149152, 1660832)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bF
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gV
	if base.I32_wrap_i64(bF) != 7 {
		goto bc
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(kp) == 0 {
		goto bd
	}
bc:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gZ
	Fn3806(m, b+3056, b+1984, 146088, 1660904)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if dF == 0 {
		goto ai
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g3
	Fn1559(m, b+3040, b+1968, 146088, b+1952, 1660976, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bG
	bH = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bH
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bG
	Fn1777(m, b+2960, b+1936, b+1920, -1554927784)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if g6 == 1 {
		aF = b + 2960
		goto be
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g8
	Fn1523(m, b+5216, b+1904)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aF = b + 5216
be:
	q = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bf
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bg:
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_s(aH | 128)
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bI
	Fn1559(m, b+5232, b+1888, 48512, b+1872, 1661048, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto d
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aD = 0
		goto bh
	}
	cq = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cq)), p)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bi
	}
	cr = ae
bj:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bh:
	aE = aD
	goto ay
bi:
	cr = base.F64_add(ae, cq)
	goto bj
bd:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	bJ = 4686661716325433344
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	Fn1509(m, b+2656, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hd
	Fn3692(m, b+1792)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aG = 0
		goto bk
	}
	cs = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cs)), q)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bl
	}
	ct = af
bm:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
bk:
	aH = aG
	goto bg
bl:
	ct = base.F64_add(af, cs)
	goto bm
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aJ = 0
		goto bn
	}
	cu = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cu)), r)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto bo
	}
	cv = ag
bp:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bn:
	aK = aJ
	goto aY
bo:
	cv = base.F64_add(ag, cu)
	goto bp
j:
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bM
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bM
	Fn1104(m, b+3072, l1, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto y
a0:
	if L&255 == 0 {
		goto j
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hk
	dP = Fn3680(m, b+1744)
	a = m.M
	if dP != 0 {
		goto y
	}
	goto j
a2:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aN = 0
		goto bq
	}
	cz = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cz)), s)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto br
	}
	cA = ah
bs:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
bq:
	aO = aN
	goto a3
br:
	cA = base.F64_add(ah, cz)
	goto bs
a5:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aQ = 0
		goto bt
	}
	cB = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cB)), t)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bu
	}
	cC = ai
bv:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
bt:
	aR = aQ
	goto a6
bu:
	cC = base.F64_add(ai, cB)
	goto bv
z:
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[617]))))
	kr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[620])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bN
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hE
	Fn3806(m, b+3008, b+1584, 91560, 1661192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if dX != 7 {
		goto l
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(ks) != 0 {
		goto l
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bO
	cG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = cG
	if bO != 7 {
		goto bw
	}
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto m
	}
bw:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hI
	Fn286(m, b+2928, l1, b+1568, b+1552)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bP
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hK
	dZ = Fn3804(m, b+1536, b+1520)
	a = m.M
	if dZ != 0 {
		goto m
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hM
	Fn3806(m, b+2976, b+1504, 160728, 1661264)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hQ
	d1 = Fn3804(m, b+1488, b+1472)
	a = m.M
	if d1 != 0 {
		goto m
	}
	if bx == 0 {
		goto ah
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hU
	Fn1559(m, b+5232, b+1456, 160728, b+1440, 1661336, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hY
	Fn1152(m, b+5232, l1, b+1424, b+1408)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h1
	Fn300(m, b+5232, l1, b+1392, b+1376, b+1360)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	kt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[558])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kt
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[556]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bR
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h5
	Fn3692(m, b+1344)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = U
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hD
	dV = Fn3680(m, b+1600)
	a = m.M
	if dV == 0 {
		goto v
	}
	goto z
k:
	if aR&aO != 0 {
		goto by
	}
	cE = float64(0)
bz:
	aj = cE
	goto a8
a7:
	if N&255 == 0 {
		goto k
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hC
	dU = Fn3680(m, b+1616)
	a = m.M
	if dU != 0 {
		goto bx
	}
	goto k
by:
	cE = float64(1)
	goto bz
l:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ib
	Fn438(m, b+5232, l1, b+1328, b+1312, b+1296)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = id
	goto d
m:
	Fn665(m, b+5232, l1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto l
aH:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aU)
	goto aI
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aW = 0
		goto bA
	}
	cH = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cH)), u)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bB
	}
	cI = ak
bC:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
bA:
	aX = aW
	goto aL
bB:
	cI = base.F64_add(ak, cH)
	goto bC
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a0 = 0
		goto bD
	}
	cJ = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cJ)), v)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bE
	}
	cK = al
bF:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bD:
	a1 = a0
	goto aP
bE:
	cK = base.F64_add(al, cJ)
	goto bF
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		a3 = 0
		goto bG
	}
	cL = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cL)), w)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bH
	}
	cM = am
bI:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
bG:
	a4 = a3
	goto aS
bH:
	cM = base.F64_add(am, cL)
	goto bI
aT:
	cN = float64(1)
	goto aU
x:
	iK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iL
	Fn1171(m, b+5232, l1, b+896)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto i
aV:
	if V == 0 {
		goto i
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iJ
	eh = Fn3680(m, b+912)
	a = m.M
	if eh == 0 {
		goto i
	}
	goto x
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		a7 = 0
		goto bJ
	}
	cQ = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cQ)), x)
	if base.F64_lt(an, float64(0)) != 0 {
		goto bK
	}
	cR = an
bL:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bJ:
	a8 = a7
	goto ad
bK:
	cR = base.F64_add(an, cQ)
	goto bL
V:
	cS = float64(1)
	goto W
S:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bb)
	goto T
N:
	eY = Fn3696(m, be, bc)
	a = m.M
	A = eY
	goto O
}
func Fn2431(m *base.Module) int32 {
	return 34165660
}
