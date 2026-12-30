package p4

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p3"
	"unsafe"
)

func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var wE, b, wF, wG, al, c, o, wH, wI, wJ, hQ, wK, wL, wM, wN, hR int32
	var wO, wP, wQ, wR, wS, wT, wU, wV, hS, hT, wW, wX, hU, wY, wZ, w0 int32
	var w1, w2, hV, w3, w4, w5, w6, w7, hW, w8, w9, xa, hX, xb, xc, hY int32
	var b2, hZ, c2, xd, xe, xf, xg, xh, xi, c3, xj, h0, xk, xl, xm, xn int32
	var xo, xp, h1, eH, eI, c4, eJ, xq, eK, h2, h3, xr, am, c5, eL, xs int32
	var xt, xu, eM, xv, xw, xx, xy, xz, xA, xB, eN, xC, eO, xD, xE, xF int32
	var xG, xH, s, h4, h5, xI, eP, xJ, h6, h7, h8, a0, h9, eQ, xK, xL int32
	var xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, ia int32
	var x1, ib, x2, ic, id, ie, b3, ig, c6, x3, x4, x5, x6, x7, x8, c7 int32
	var x9, ya, yb, yc, yd, ye, yf, ih, eR, c8, eS, yg, bX, ii, yh, yi int32
	var an, ao, eT, eU, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, eV, yt int32
	var yu, yv, yw, yx, yy, t, ij, ik, yz, eW, yA, il, im, in, a1, io int32
	var eX, yB, yC, yD, yE, yF, yG, yH, ip, iq, a2, ir, eY, yI, yJ, yK int32
	var yL, yM, yN, yO, yP, yQ, yR, yS, ap, p, yT, yU, yV, is, yW, yX int32
	var it, yY, yZ, aq, iu, iv, y0, b4, y1, y2, y3, iw, y4, y5, ar, ix int32
	var iy, y6, b5, y7, y8, y9, iz, za, zb, as, iA, iB, zc, b6, zd, ze int32
	var zf, iC, zg, zh, at, iD, iE, zi, b7, zj, zk, zl, iF, zm, zn, zo int32
	var iG, zp, iH, iI, iJ, eZ, c9, zq, zr, zs, bY, da, zt, iK, zu, e0 int32
	var iL, iM, zv, zw, iN, zx, iO, zy, e1, iP, iQ, zz, iR, zA, zB, zC int32
	var zD, zE, au, iS, iT, zF, b8, zG, zH, iU, iV, iW, zI, iX, zJ, iY int32
	var zK, iZ, zL, zM, av, i0, i1, zN, b9, zO, i2, zP, zQ, zR, zS, zT int32
	var i3, ca, i4, db, zU, zV, zW, zX, zY, zZ, dc, z0, i5, z1, z2, z3 int32
	var z4, z5, z6, i6, e2, e3, dd, e4, z7, e5, i7, i8, z8, aw, de, e6 int32
	var z9, Aa, Ab, e7, Ac, Ad, Ae, Af, Ag, Ah, Ai, e8, Aj, e9, Ak, Al int32
	var Am, An, Ao, u, i9, ja, Ap, fa, Aq, jb, jc, jd, a3, je, fb, Ar int32
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, fc, AF, AG int32
	var AH, AI, AJ, jf, AK, jg, AL, jh, ji, jj, cb, jk, df, AM, AN, AO int32
	var AP, AQ, AR, dg, AS, AT, AU, AV, AW, AX, AY, jl, fd, fe, dh, AZ int32
	var jm, jn, A0, A1, ax, ay, ff, fg, A2, A3, A4, A5, A6, A7, A8, A9 int32
	var Ba, Bb, fh, Bc, Bd, Be, Bf, Bg, Bh, v, jo, jp, Bi, fi, Bj, jq int32
	var jr, js, a4, jt, fj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, ju, jv, a5, jw int32
	var fk, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, jx, jy, BB, di, BC int32
	var BD, BE, jz, jA, BF, BG, BH, jB, BI, BJ, g, jC, fl, BK, BL, BM int32
	var jD, BN, jE, BO, BP, BQ, BR, BS, jF, BT, jG, BU, jH, BV, BW, BX int32
	var jI, cc, jJ, dj, BY, BZ, B0, B1, B2, B3, dk, B4, jK, B5, B6, B7 int32
	var B8, B9, Ca, jL, fm, fn, dl, fo, Cb, fp, jM, jN, Cc, az, dm, fq int32
	var Cd, Ce, Cf, fr, Cg, Ch, Ci, Cj, Ck, Cl, Cm, fs, Cn, ft, Co, Cp int32
	var Cq, Cr, Cs, w, jO, jP, Ct, fu, Cu, jQ, jR, jS, a6, jT, fv, Cv int32
	var Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, fw, CJ, CK int32
	var CL, CM, jU, CN, jV, CO, jW, jX, jY, cd, jZ, dn, CP, CQ, CR, CS int32
	var CT, CU, do, CV, CW, CX, CY, CZ, C0, C1, j0, fx, fy, dp, C2, dq int32
	var j1, C3, C4, aA, aB, fz, fA, C5, C6, C7, C8, C9, Da, Db, Dc, Dd int32
	var De, fB, Df, Dg, Dh, Di, Dj, Dk, x, j2, j3, Dl, fC, Dm, j4, j5 int32
	var j6, a7, j7, fD, Dn, Do, Dp, Dq, Dr, Ds, Dt, j8, j9, a8, ka, fE int32
	var Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, ce, ae, DF, DG, DH int32
	var kb, DI, DJ, aC, kc, kd, DK, cf, DL, DM, DN, ke, DO, DP, aD, kf int32
	var kg, DQ, cg, DR, DS, DT, kh, DU, DV, DW, ki, DX, kj, kk, kl, fF int32
	var dr, DY, DZ, D0, ch, ds, D1, km, D2, fG, kn, ko, D3, D4, kp, D5 int32
	var D6, D7, kq, kr, ks, D8, kt, D9, ku, Ea, kv, Eb, kw, Ec, Ed, kx int32
	var ci, ky, dt, Ee, Ef, Eg, Eh, Ei, Ej, du, Ek, kz, El, Em, En, Eo int32
	var Ep, Eq, kA, fH, fI, dv, fJ, Er, fK, kB, kC, Es, aE, dw, fL, Et int32
	var Eu, Ev, fM, Ew, Ex, Ey, Ez, EA, EB, EC, fN, ED, fO, EE, EF, EG int32
	var EH, EI, y, kD, kE, EJ, fP, EK, kF, kG, kH, a9, kI, fQ, EL, EM int32
	var EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, kJ int32
	var E2, kK, E3, kL, kM, kN, cj, kO, dx, E4, E5, E6, E7, E8, E9, dy int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, kP, fR, fS, dz, Fh, bZ, kQ, Fi, Fj int32
	var aF, aG, fT, fU, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, fV, Fu int32
	var Fv, Fw, Fx, Fy, Fz, z, kR, kS, FA, fW, FB, kT, kU, kV, ba, kW int32
	var fX, FC, FD, FE, FF, FG, FH, FI, kX, kY, bb, kZ, fY, FJ, FK, FL int32
	var FM, FN, FO, FP, FQ, FR, FS, FT, FU, FV, FW, k0, k1, k2, k3, FX int32
	var k4, FY, k5, k6, k7, FZ, k8, F0, k9, la, F1, lb, F2, lc, ld, le int32
	var F3, lf, F4, lg, F5, lh, F6, li, F7, fZ, F8, F9, dA, Ga, dB, Gb int32
	var f0, Gc, Gd, f1, Ge, lj, lk, f2, dC, Gf, Gg, Gh, Gi, ck, Gj, ll int32
	var dD, lm, Gk, Gl, ln, cl, lo, dE, Gm, Gn, Go, Gp, Gq, Gr, dF, Gs int32
	var lp, Gt, Gu, Gv, Gw, Gx, Gy, lq, f3, f4, dG, f5, Gz, f6, lr, ls int32
	var GA, aH, dH, f7, GB, GC, GD, f8, GE, GF, GG, GH, GI, GJ, GK, f9 int32
	var GL, ga, GM, GN, GO, GP, GQ, A, lt, lu, GR, gb, GS, lv, lw, lx int32
	var bc, ly, gc, GT, GU, GV, GW, GX, GY, GZ, G1, G2, G3, G4, G5, G6 int32
	var G7, gd, G8, G9, lz, Ha, lA, Hb, lB, lC, lD, cm, lE, dI, Hc, Hd int32
	var He, Hf, Hg, Hh, dJ, Hi, Hj, Hk, Hl, Hm, Hn, Ho, lF, ge, gf, dK int32
	var Hp, lG, Hq, Hr, aI, aJ, gg, gh, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz int32
	var HA, HB, gi, HC, HD, HE, HF, HG, HH, B, lH, lI, HI, gj, HJ, lJ int32
	var lK, lL, bd, lM, gk, HK, HL, HM, HN, HO, HP, HQ, lN, lO, be, lP int32
	var gl, HR, HS, HT, HU, HV, HW, HX, HY, HZ, H0, lQ, lR, H1, dL, H2 int32
	var H3, H4, H5, lS, lT, lU, gm, dM, H6, H7, H8, b0, dN, lV, H9, lW int32
	var Ia, gn, lX, lY, Ib, Ic, lZ, l6, Id, l7, Ie, gp, l8, l9, If, ma int32
	var Ig, Ih, Ii, Ij, mb, Ik, mc, Il, md, Im, me, In, Io, mf, Ip, i int32
	var mg, cn, mh, dO, Iq, Ir, Is, It, Iu, Iv, dP, Iw, mi, Ix, Iy, Iz int32
	var IA, IB, IC, mj, gq, gr, dQ, gs, ID, gt, mk, ml, aK, dR, gu, IE int32
	var IF, IG, gv, IH, II, IJ, IK, IL, IM, IN, gw, IO, gx, IP, IQ, IR int32
	var IS, IT, C, mm, mn, IU, gy, IV, mo, mp, mq, bf, mr, gz, IW, IX int32
	var IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, I8, I9, Ja, gA, Jb, Jc int32
	var ms, mt, mu, co, mv, dS, Jd, Je, Jf, Jg, Jh, Ji, dT, Jj, Jk, Jl int32
	var Jm, Jn, Jo, Jp, mw, gB, dU, gC, Jq, mx, aL, aM, gD, gE, Jr, Js int32
	var Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, gF, JB, JC, JD, JE, JF, JG, D int32
	var my, mz, JH, gG, JI, mA, mB, mC, bg, mD, gH, JJ, JK, JL, JM, JN int32
	var JO, JP, mE, mF, bh, mG, gI, JQ, JR, JS, JT, JU, JV, JW, JX, JY int32
	var JZ, gJ, mH, mI, J0, dV, J1, J2, mJ, J3, J4, J5, mK, e, mL, cp int32
	var mM, dW, J6, J7, J8, J9, Ka, Kb, dX, Kc, mN, Kd, Ke, Kf, Kg, Kh int32
	var Ki, mO, gK, gL, dY, gM, Kj, gN, mP, mQ, Kk, aN, dZ, gO, Kl, Km int32
	var Kn, gP, Ko, Kp, Kq, Kr, Ks, Kt, Ku, gQ, Kv, gR, Kw, Kx, Ky, Kz int32
	var KA, E, mR, mS, KB, gS, KC, mT, mU, mV, bi, mW, gT, KD, KE, KF int32
	var KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, gU, KR, KS, mX, KT int32
	var mY, KU, mZ, m0, m1, cq, m2, d0, KV, KW, KX, KY, KZ, K0, d1, K1 int32
	var K2, K3, K4, K5, K6, K7, m3, gV, d2, gW, K8, m4, K9, La, aO, aP int32
	var gX, gY, Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, gZ, Ll, Lm, Ln int32
	var Lo, Lp, Lq, F, m5, m6, Lr, g0, Ls, m7, m8, m9, bj, na, g1, Lt int32
	var Lu, Lv, Lw, Lx, Ly, Lz, nb, nc, bk, nd, g2, LA, LB, LC, LD, LE int32
	var LF, LG, LH, LI, LJ, g3, ne, nf, LK, d3, LL, ng, LM, LN, nh, LO int32
	var ni, LP, nj int32
	var d, nk, nl, LQ, LR, nm, nn, LS, LT, no, np, LU, LV, nq, nr, LW int64
	var LX, ns, nt, LY, LZ, nu, nv, L0, L2, nw, nx, L3, L5, ny, nz, L9 int64
	var Ma, nA, nB, Mb, Mc, nC, nD, Md, Me, nE, nF, Mf, Mg, nG, nH, Mh int64
	var Mi, nI, nJ, Mj, Mk, nK, nL, Ml, Mm, nM, nN, Mn, Mo, nO, nP, Mp int64
	var Mq, nQ, nR, Mr, Ms, bl, bm, Mt, nS, Mu, Mv, Mw, Mx, l, bn, nT int64
	var nU, My, Mz, MA, MB, MC, MD, nV, ME, MF, MG, MH, MI, MJ, cr, nW int64
	var MK, ML, MM, MN, bo, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY int64
	var MZ, M0, M1, M2, M3, M4, M5, M6, nX, nY, M7, nZ, M8, M9, Na, Nb int64
	var Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, g4, g5, Nl, Nm, Nn, No, g6 int64
	var Np, Nq, Nr, n0, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND int64
	var n1, n2, NE, NF, NG, NH, d4, n3, NI, NJ, T, n4, NK, NL, NM, NN int64
	var NO, NP, NQ, NR, NS, NT, NU, NV, n, n5, n6, NW, NX, NY, NZ, N0 int64
	var N1, N2, f, bp, n7, n8, N3, N4, N5, N6, N7, N8, n9, N9, Oa, Ob int64
	var Oc, Od, Oe, cs, oa, Of, Og, Oh, Oi, Oj, Ok, bq, Ol, Om, On, Oo int64
	var Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, ob int64
	var oc, OE, od, OF, OG, OH, OI, OJ, OK, OL, OM, ON, OO, br, OP, OQ int64
	var OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3, O4, O5, O6 int64
	var O7, oe, of, O8, og, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj int64
	var g7, g8, Pk, Pl, Pm, Pn, g9, Po, Pp, Pq, ct, oh, oi, Pr, Ps, oj int64
	var Pt, Pu, Pv, Pw, ok, Px, Py, Pz, PA, PB, PC, PD, ol, PE, PF, om int64
	var PG, PH, PI, PJ, on, PK, PL, PM, PN, PO, PP, PQ, oo, PR, PS, op int64
	var PT, PU, PV, PW, oq, PX, PY, PZ, P0, P1, P2, P3, or, P4, P5, os int64
	var P6, P7, P8, P9, ot, Qa, Qb, Qc, Qd, Qe, Qf, Qg, ou, Qh, Qi, ov int64
	var ow, Qj, Qk, ox, oy, oz, oA, oB, oC, oD, oE, d5, oF, Ql, Qm, oG int64
	var oH, oI, oJ, oK, d6, oL, aQ, oM, oN, oO, Qn, oP, oQ, I, Qo, Qp int64
	var oR, Qq, Qr, oS, Qs, Qt, Qu, Qv, oT, Qw, Qx, Qy, Qz, QA, QB, QC int64
	var oU, QD, QE, oV, oW, oX, QF, QG, QH, QI, aR, QJ, QK, QL, QM, QN int64
	var QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, oY, Q1, Q2 int64
	var Q3, Q4, Q5, Q6, Q7, h, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh int64
	var Ri, Rj, Rk, Rl, Rm, Rn, oZ, o0, Ro, Rp, o1, o2, Rq, Rr, o3, o4 int64
	var Rs, Rt, o5, o6, Ru, Rv, o7, Rw, Rx, Ry, Rz, RA, RB, RC, P, bs int64
	var o8, o9, RD, RE, RF, RG, RH, RI, pa, RJ, RK, RL, RM, RN, RO, cu int64
	var pb, RP, RQ, RR, RS, RT, RU, bt, RV, RW, RX, RY, RZ, R0, R1, R2 int64
	var R3, R4, R5, R6, R7, R8, R9, Sa, Sb, Sc, Sd, pc, pd, Se, pe, Sf int64
	var Sg, Sh, Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, ha, hb, Ss, St int64
	var Su, Sv, d7, pf, Sw, Sx, pg, hc, Sy, Sz, SA, SB, SC, SD, SE, hd int64
	var he, SF, SG, SH, SI, hf, SJ, SK, SL, ph, SM, SN, SO, SP, pi, pj int64
	var SQ, SR, SS, ST, U, pk, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3 int64
	var S4, S5, Q, pl, pm, S6, S7, S8, S9, Ta, Tb, Tc, R, bu, pn, po int64
	var Td, Te, Tf, Tg, Th, Ti, pp, Tj, Tk, Tl, Tm, Tn, To, cv, pq, Tp int64
	var Tq, Tr, Ts, Tt, Tu, bv, Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD, TE int64
	var TF, TG, TH, TI, TJ, TK, TL, TM, TN, pr, ps, TO, pt, TP, TQ, TR int64
	var TS, TT, TU, TV, TW, TX, TY, bw, TZ, T0, T1, T2, T3, T4, T5, T6 int64
	var T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh, pu, pv, Ui, pw, Uj int64
	var Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, hg, hh, Uu, Uv, Uw, Ux int64
	var d8, px, Uy, Uz, py, pz, UA, UB, UC, UD, hi, UE, UF, UG, pA, pB int64
	var UH, UI, pC, UJ, UK, UL, UM, pD, pE, UN, UO, UP, UQ, UR, hj, US int64
	var UT, UU, UV, UW, UX, pF, bx, pG, pH, UY, UZ, U0, U1, U2, pI, U3 int64
	var hk, U4, U5, U6, U7, U8, U9, Va, aS, Vb, Vc, Vd, Ve, Vf, Vg, Vh int64
	var Vi, Vj, Vk, Vl, Vm, Vn, Vo, V, pJ, pK, Vp, Vq, pL, pM, Vr, pN int64
	var Vs, Vt, Vu, Vv, Vw, Vx, J, by, pO, pP, Vy, Vz, VA, VB, VC, VD int64
	var pQ, VE, VF, VG, VH, VI, VJ, cw, pR, VK, VL, VM, VN, VO, VP, bz int64
	var VQ, VR, VS, VT, VU, VV, VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5 int64
	var V6, V7, V8, pS, pT, V9, pU, Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi int64
	var Wj, Wk, Wl, Wm, hl, hm, Wn, Wo, Wp, Wq, d9, pV, Wr, Ws, pW, hn int64
	var Wt, Wu, Wv, Ww, Wx, Wy, Wz, pX, pY, WA, WB, WC, WD, ho, WE, WF int64
	var WG, pZ, WH, WI, WJ, WK, WL, WM, W, p0, WN, WO, WP, WQ, WR, WS int64
	var WT, WU, WV, WW, WX, WY, K, p1, p2, WZ, W0, W1, W2, W3, W4, W5 int64
	var j, bA, p3, p4, W6, W7, W8, W9, Xa, Xb, p5, Xc, Xd, Xe, Xf, Xg int64
	var Xh, cx, p6, Xi, Xj, Xk, Xl, Xm, Xn, bB, Xo, Xp, Xq, Xr, Xs, Xt int64
	var Xu, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, XF, XG, p7, p8, XH int64
	var p9, XI, XJ, XK, XL, XM, XN, XO, XP, XQ, XR, bC, XS, XT, XU, XV int64
	var XW, XX, XY, XZ, X0, X1, X2, X3, X4, X5, X6, X7, X8, X9, Ya, qa int64
	var qb, Yb, qc, Yc, Yd, Ye, Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, hp, hq int64
	var Yn, Yo, Yp, Yq, ea, qd, Yr, Ys, qe, qf, Yt, Yu, qg, Yv, Yw, qh int64
	var Yx, Yy, qi, Yz, YA, YB, YC, qj, YD, YE, YF, YG, YH, YI, YJ, qk int64
	var YK, YL, ql, YM, YN, YO, YP, qm, YQ, YR, YS, YT, YU, YV, YW, qn int64
	var YX, YY, qo, qp, YZ, Y0, qq, qr, qs, qt, qu, qv, qw, qx, qy, eb int64
	var qz, aT, qA, qB, qC, Y1, qD, qE, L, Y2, Y3, qF, qG, Y4, Y5, Y6 int64
	var Y7, aU, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl int64
	var k, Zm, Zn, Zo, Zp, Zq, Zr, qH, qI, Zs, Zt, ec, ed, Zu, qJ, Zv int64
	var Zw, Zx, Zy, Zz, ZA, G, bD, qK, qL, ZB, ZC, ZD, ZE, ZF, ZG, qM int64
	var ZH, ZI, ZJ, ZK, ZL, ZM, cy, qN, ZN, ZO, ZP, ZQ, ZR, ZS, bE, ZT int64
	var ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9 int64
	var aaa, aab, qO, qP, aac, qQ, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam int64
	var aan, aao, aap, hr, hs, aaq, aar, aas, aat, ee, qR, aau, aav, qS, qT, aaw int64
	var aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, qU, qV, aaI, aaJ, aaK int64
	var aaL, ef, qW, aaM, aaN, X, qX, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW int64
	var aaX, aaY, aaZ, H, qY, qZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6, q, bF, q0 int64
	var q1, aa7, aa8, aa9, aba, abb, abc, q2, abd, abe, abf, abg, abh, abi, cz, q3 int64
	var abj, abk, abl, abm, abn, abo, bG, abp, abq, abr, abs, abt, abu, abv, abw, abx int64
	var aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, q4, q5, abI, q6, abJ, abK int64
	var abL, abM, abN, abO, abP, abQ, abR, abS, bH, abT, abU, abV, abW, abX, abY, abZ int64
	var ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, q7, q8, acc, q9 int64
	var acd, ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, ht, hu, aco, acp, acq int64
	var acr, eg, ra, acs, act, rb, rc, acu, acv, rd, acw, acx, acy, acz, acA, acB int64
	var acC, acD, re, rf, rg, rh, acE, acF, acG, acH, acI, acJ, ri, rj, acK, acL int64
	var acM, acN, acO, acP, acQ, acR, acS, acT, rk, acU, acV, rl, rm, acW, acX, acY int64
	var acZ, aV, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add int64
	var r, ade, hv, adf, adg, adh, adi, adj, adk, rn, adl, adm, eh, ro, adn, ado int64
	var adp, adq, adr, rp, ads, adt, rq, adu, adv, rr, adw, adx, rs, ady, adz, ei int64
	var rt, adA, adB, adC, adD, adE, adF, adG, adH, adI, ru, adJ, adK, rv, rw, adL int64
	var adM, cA, rx, ry, adN, adO, adP, adQ, adR, adS, adT, adU, adV, rz, rA, adW int64
	var adX, rB, adY, adZ, ad0, ad1, ad2, ad3, ad4, Y, bI, rC, rD, ad5, ad6, ad7 int64
	var ad8, ad9, aea, rE, aeb, aec, aed, aee, aef, aeg, cB, rF, aeh, aei, aej, aek int64
	var ael, aem, bJ, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez int64
	var aeA, aeB, aeC, aeD, aeE, aeF, rG, rH, aeG, rI, aeH, aeI, aeJ, aeK, aeL, aeM int64
	var aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, aeX, aeY, aeZ, ej, rJ, ae0 int64
	var ae1, rK, hw, ae2, ae3, ae4, ae5, ae6, ae7, ae8, rL, rM, ae9, afa, afb, afc int64
	var hx, afd, afe, aff, hy, afg, afh, afi, afj, afk, Z, rN, afl, afm, afn, afo int64
	var afp, afq, afr, afs, aft, afu, afv, afw, aa, rO, rP, afx, afy, afz, afA, afB int64
	var afC, afD, N, bK, rQ, rR, afE, afF, afG, afH, afI, afJ, rS, afK, afL, afM int64
	var afN, afO, afP, cC, rT, afQ, afR, afS, afT, afU, afV, bL, afW, afX, afY, afZ int64
	var af0, af1, af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, rU int64
	var rV, agf, rW, agg, agh, agi, agj, agk, agl, agm, agn, ago, agp, bM, agq, agr int64
	var ags, agt, agu, agv, agw, agx, agy, agz, agA, agB, agC, agD, agE, agF, agG, agH int64
	var agI, rX, rY, agJ, rZ, agK, agL, agM, agN, agO, agP, agQ, agR, agS, agT, agU int64
	var r0, r1, agV, agW, agX, agY, ek, r2, agZ, ag0, r3, r4, ag1, ag2, ag3, ag4 int64
	var hz, ag5, ag6, ag7, r5, r6, ag8, ag9, r7, aha, ahb, ahc, ahd, ahe, ahf, r8 int64
	var r9, sa, sb, sc, sd, se, sf, el, sg, ahg, ahh, sh, si, sj, sk, sl int64
	var em, sm, aW, sn, so, sp, ahi, sq, sr, O, ahj, ahk, aX, ahl, ahm, ahn int64
	var aho, ahp, ahq, ahr, ahs, aht, ahu, ahv, ahw, ahx, ahy, S, ahz, ahA, ss, ahB int64
	var ahC, st, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, bN, su, sv, ahK, ahL, ahM, ahN int64
	var ahO, ahP, sw, ahQ, ahR, ahS, ahT, ahU, ahV, cD, sx, ahW, ahX, ahY, ahZ, ah0 int64
	var ah1, bO, ah2, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia, aib, aic, aid, aie, aif int64
	var aig, aih, aii, aij, aik, sy, sz, ail, sA, aim, ain, aio, aip, aiq, air, ais int64
	var ait, aiu, aiv, aiw, aix, aiy, sB, sC, aiz, aiA, aiB, aiC, en, sD, aiD, aiE int64
	var hA, aiF, aiG, aiH, aiI, aiJ, aiK, aiL, sE, sF, aiM, aiN, aiO, aiP, hB, aiQ int64
	var aiR, aiS, hC, aiT, aiU, aiV, aiW, aiX, aiY, aiZ, eo, ai0, ai1, ai2, ai3, ai4 int64
	var ai5, ai6, ai7, ai8, ai9, aja, ajb, sG, ajc, ajd, aje, ajf, ajg, ajh, aji, bP int64
	var sH, sI, ajj, ajk, ajl, ajm, ajn, ajo, sJ, ajp, ajq, ajr, ajs, ajt, aju, cE int64
	var sK, ajv, ajw, ajx, ajy, ajz, ajA, bQ, ajB, ajC, ajD, ajE, ajF, ajG, ajH, ajI int64
	var ajJ, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR, ajS, ajT, sL, sM, ajU, sN, ajV int64
	var ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, bR, aj5, aj6, aj7, aj8, aj9, aka int64
	var akb, akc, akd, ake, akf, akg, akh, aki, akj, akk, akl, akm, akn, sO, sP, ako int64
	var sQ, akp, akq, akr, aks, akt, aku, akv, akw, akx, aky, akz, sR, sS, akA, akB int64
	var akC, akD, hD, akE, akF, akG, sT, sU, akH, akI, akJ, akK, hE, akL, akM, akN int64
	var akO, akP, hF, akQ, akR, akS, akT, akU, akV, akW, akX, akY, akZ, ak0, ak1, ak2 int64
	var ak3, ak4, ak5, ak6, sV, ak7, ak8, ak9, ala, alb, alc, ald, ab, bS, sW, sX int64
	var ale, alf, alg, alh, ali, alj, sY, alk, all, alm, aln, alo, alp, cF, sZ, alq int64
	var alr, als, alt, alu, alv, bT, alw, alx, aly, alz, alA, alB, alC, alD, alE, alF int64
	var alG, alH, alI, alJ, alK, alL, alM, alN, alO, s0, s1, alP, s2, alQ, alR, alS int64
	var alT, alU, alV, alW, alX, alY, alZ, al0, al1, al2, s3, s4, al3, al4, al5, al6 int64
	var ep, s5, al7, al8, s6, hG, al9, ama, amb, amc, amd, ame, amf, s7, s8, amg int64
	var amh, ami, amj, hH, amk, aml, amm, hI, amn, amo, amp, amq, amr, ac, s9, ams int64
	var amt, amu, amv, amw, amx, amy, amz, amA, amB, amC, amD, ad, ta, tb, amE, amF int64
	var amG, amH, amI, amJ, amK, af, bU, tc, td, amL, amM, amN, amO, amP, amQ, te int64
	var amR, amS, amT, amU, amV, amW, cG, tf, amX, amY, amZ, am0, am1, am2, bV, am3 int64
	var am4, am5, am6, am7, am8, am9, ana, anb, anc, and, ane, anf, ang, anh, ani, anj int64
	var ank, anl, tg, th, anm, ti, ann, ano, anp, anq, anr, ans, ant, anu, anv, anw int64
	var bW, anx, anz, anA, anB, anC, anD, anE, anF, anG, anH, anI, anJ, anK, anL, anM int64
	var anN, anO, anP, anQ, tj, tk, anR, tl, anS, anT, anU, anV, anW, anX, anY, anZ int64
	var an0, an1, an2, tm, tn, an3, an4, an5, an6, hJ, an7, an8, an9, to, tp, aoa int64
	var aob, aoc, aod, hK, aoe, aof, aog, tq, tr, aoh, aoi, hL, aoj, aok, aol, aom int64
	var aon, aY, aoo, aop, aoq, aor, aos, aot, aou, aov, aow, aox, aoy, aoz, aoA, aoB int64
	var aZ, ts int64
	var aoC, aoD, aoE, tt, tu, aoF, aoG, aoH, tv, aoI, cH, aoJ, tw, tx, aoK, ty float64
	var tz, aoL, aoM, b1, aoN, tA, tB, aoO, aoP, aoQ, tC, aoR, cI, aoS, cJ, aoT float64
	var tD, tE, tF, aoU, aoV, aoW, aoX, aoY, aoZ, tG, ao0, ao1, ao2, ao3, ao4, tH float64
	var ao5, ao6, ao7, ao8, ao9, tI, apa, apb, apc, apd, ape, tJ, apf, ag, ah, apg float64
	var aph, api, apj, tK, apk, eq, er, tL, tM, apl, apm, apn, apo, tN, app, apq float64
	var apr, tO, tP, aps, apt, apu, tQ, apv, cK, apw, tR, tS, apx, tT, tU, tV float64
	var tW, tX, tY, tZ, apy, apz, apA, t0, t1, apB, apC, apD, t2, apE, cL, apF float64
	var cM, apG, t3, t4, t5, t6, t7, t8, apH, es, t9, apI, ua, ub, uc, ud float64
	var ue, uf, ug, apJ, apK, uh, ui, uj, apL, apM, uk, ul, apN, apO, apP, um float64
	var apQ, cN, apR, un, uo, apS, up, uq, ur, us, ut, uu, uv, apT, apU, uw float64
	var apV, ux, uy, apW, apX, apY, uz, apZ, cO, ap0, cP, ap1, uA, uB, ap2, et float64
	var uC, ap3, uD, uE, uF, ap4, ap5, ap6, ap7, ap8, uG, ap9, aqa, aqb, aqc, uH float64
	var aqd, ai, eu, ev, uI, uJ, aqe, aqf, uK, uL, aqg, aqh, aqi, uM, aqj, cQ float64
	var aqk, uN, uO, aql, uP, uQ, uR, uS, uT, aqm, aqn, hM, aqo, uU, uV, aqp float64
	var aqq, aqr, uW, aqs, cR, aqt, cS, aqu, uX, uY, aqv, ew, uZ, aqw, u0, u1 float64
	var u2, ex, ey, ez, eA, u3, u4, eB, eC, u5, u6, u7, u8, eD, eE, u9 float64
	var va, aqx, vb, vc, vd, ve, vf, vg, vh, aqy, vi, vj, vk, vl, hN, vm float64
	var vn, eF, aqz, aqA, vo, vp, aqB, aqC, aqD, vq, aqE, cT, aqF, vr, vs, aqG float64
	var vt, vu, vv, vw, vx, vy, vz, aqH, aqI, aqJ, vA, vB, aqK, aqL, aqM, vC float64
	var aqN, cU, aqO, cV, aqP, vD, vE, vF, vG, vH, vI, aqQ, eG, vJ, aqR, vK float64
	var vL, vM, aqS, aj, ak, vN, vO, aqT, aqU, vP, vQ, aqV, aqW, aqX, vR, aqY float64
	var cW, aqZ, vS, vT, aq0, vU, vV, vW, vX, vY, vZ, v0, aq1, aq2, aq3, v1 float64
	var v2, aq4, aq5, aq6, v3, aq7, cX, aq8, cY, aq9, v4, v5, hO, v6, v7, v8 float64
	var v9, wa, ara, wb, arb, wc, wd, we, arc, ard, wf, wg, are, arf, arg, wh float64
	var arh, cZ, ari, wi, wj, arj, wk, wl, wm, wn, wo, wp, wq, ark, arl, arm float64
	var wr, ws, arn, aro, arp, wt, arq, c0, arr, c1, ars, wu, wv, hP, ww, wx float64
	var wy, wz, wA, art, aru, wB, wC, wD float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xf, xm, x5, yc, yS, zI, zW, z3, AO, AV, B0, B7, CR, CY, D8, Eg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = En, E6, Fd, FX, FZ, F1, F3, Go, Gv, He, Hl, Is, Iz, Jf, Jm, J8
	_, _, _ = Kf, KX, K4
	wE = m.G0
	b = wE - 15424
	m.G0 = b
	if 33030144 <= uint32(b+13376) {
		goto cP
	}
	wF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(wF-(b+13376)) < 131073 {
		goto cP
	}
	Fn935(m, b+13376)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
cP:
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	aoC = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = c + base.I32_trunc_sat_f64_u(aoC)
	wH = *(*int32)(unsafe.Add(a, uint32(o)))
	switch wH + -1 {
	case 0:
		goto eK
	case 1:
		goto eL
	case 2:
		goto eM
	case 3:
		goto eN
	case 4:
		goto eO
	case 5:
		goto eP
	default:
	case 7:
		goto eQ
	}
b:
	ahz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ahz
	ahA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ahA
	Fn755(m, b+11008, b+2224)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if 1 < uint64(ss+-1) {
		goto eR
	}
	me = *(*int32)(unsafe.Add(a, _consts[57]))
	vN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	vO = float64(0)
	if base.F64_gt(vN, vO)|base.F64_lt(vN, vO) == 1 {
		i = me
		goto cQ
	}
	e = me
p:
	sV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sV
	ak7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ak7
	mL = 0
	if base.I32_wrap_i64(sV) != 7 {
		dX = mL
		goto aI
	}
	arc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cp = base.I32_trunc_sat_f64_u(arc)
	mM = e + cp
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(mM)+6)))
	if dW == 0 {
		dX = cp
		goto aI
	}
	ak8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ak8
	ak9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak9
	J6 = Fn1189(m, b+1136)
	a = m.M
	J7 = m.ExcPending
	if J7 != 0 {
		goto a
	}
	if J6 != 0 {
		dX = cp
		goto aI
	}
	J8 = 0
	J9 = *(*int32)(unsafe.Add(a, _consts[57]))
	Ka = *(*int32)(unsafe.Add(a, _consts[60]))
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(J9+Ka+dW*24)+22)))
	if Kb == 0 {
		goto eS
	}
	dX = cp
aI:
	ala = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ala
	alb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = alb
	Fn1036(m, b+12528, b+1120)
	a = m.M
	Kc = m.ExcPending
	if Kc != 0 {
		goto a
	}
	alc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = alc
	ald = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ald
	ard = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	mN = base.I32_trunc_sat_f64_u(ard)
	Kd = *(*int32)(unsafe.Add(a, uint32(e+mN)))
	mO = mN
	gK = mL
	gL = dX
	dY = 65536
	gM = Kd
eT:
	Kj = *(*int32)(unsafe.Add(a, _consts[63]))
	if gM != 0 {
		goto eU
	}
	m1 = gK
	ta = 0
eV:
	tb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tb
	amE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = amE
	if base.I32_wrap_i64(tb) != 7 {
		d1 = 0
		goto aJ
	}
	ark = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cq = base.I32_trunc_sat_f64_u(ark)
	m2 = e + cq
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(m2)+6)))
	if d0 == 0 {
		d1 = cq
		goto aJ
	}
	amF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = amG
	KV = Fn1189(m, b+592)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	if KV != 0 {
		d1 = cq
		goto aJ
	}
	KX = 0
	KY = *(*int32)(unsafe.Add(a, _consts[57]))
	KZ = *(*int32)(unsafe.Add(a, _consts[60]))
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(KY+KZ+d0*24)+22)))
	if K0 == 0 {
		goto eW
	}
	d1 = cq
aJ:
	amH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = amH
	amI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = amI
	Fn1036(m, b+12528, b+576)
	a = m.M
	K1 = m.ExcPending
	if K1 != 0 {
		goto a
	}
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = amJ
	amK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = amK
	arl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	K2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(arl))))
	m3 = m1
	gV = K2
	d2 = 65536
	gW = d1
eX:
	K8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if gV == 0 {
		goto i
	}
	m4 = e + gW
	K9 = 0
	La = *(*int32)(unsafe.Add(a, _consts[64]))
	aO = m3 + e + 9
	aP = K9
	gX = e
	af = ta
eY:
	if d2 != 65536 {
		goto eZ
	}
	arm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gY = e + base.I32_trunc_sat_f64_u(arm)
	Lb = *(*int32)(unsafe.Add(a, uint32(gY)))
	if uint32(Lb) <= uint32(aP) {
		goto aK
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	if uint32(Lc) <= uint32(aP) {
		goto aK
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(gX+Ld)))
	if bU == 0 {
		goto aK
	}
	if 18444492273895866367 < uint64(bU) {
		goto e0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bU
aL:
	amL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = amM
e1:
	Lg = int32(*(*uint16)(unsafe.Add(a, uint32(m4)+6)))
	if d2 == Lg {
		goto K
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Lh != 7 {
		goto e2
	}
	Li = *(*int32)(unsafe.Add(a, _consts[63]))
	if Li == K8 {
		goto K
	}
e2:
	amN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = amN
	amO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = amP
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = amQ
	Fn1554(m, b+10816, b+560, b+544)
	a = m.M
	Lj = m.ExcPending
	if Lj != 0 {
		goto a
	}
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if 1 < uint64(te+-1) {
		goto e3
	}
	wr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	ws = float64(0)
	if base.F64_gt(wr, ws)|base.F64_lt(wr, ws) == 1 {
		goto K
	}
	aZ = af
H:
	nj = aP + 1
	if gV != nj {
		aO = aO + 12
		aP = nj
		gX = gX + 8
		af = aZ
		goto eY
	}
i:
	ts = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ts
	*(*int64)(unsafe.Add(a, uint32(l0))) = ts
	m.G0 = b + 15424
	return
a:
	return
f:
	rB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rB
	adY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = adY
	ln = 0
	if base.I32_wrap_i64(rB) != 7 {
		dF = ln
		goto aM
	}
	aqz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cl = base.I32_trunc_sat_f64_u(aqz)
	lo = c + cl
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(lo)+6)))
	if dE == 0 {
		dF = cl
		goto aM
	}
	adZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = adZ
	ad0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ad0
	Gm = Fn1189(m, b+3648)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	if Gm != 0 {
		dF = cl
		goto aM
	}
	Go = 0
	Gp = *(*int32)(unsafe.Add(a, _consts[57]))
	Gq = *(*int32)(unsafe.Add(a, _consts[60]))
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(Gp+Gq+dE*24)+22)))
	if Gr == 0 {
		goto e4
	}
	dF = cl
aM:
	ad1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ad2
	Fn1036(m, b+12528, b+3632)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	ad3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ad4
	aqA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	lp = base.I32_trunc_sat_f64_u(aqA)
	Gt = *(*int32)(unsafe.Add(a, uint32(c+lp)))
	lq = lp
	f3 = ln
	f4 = dF
	dG = 65536
	f5 = Gt
e5:
	Gz = *(*int32)(unsafe.Add(a, _consts[63]))
	if f5 != 0 {
		goto e6
	}
	lD = f3
	rO = 0
e7:
	rP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rP
	afx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = afx
	if base.I32_wrap_i64(rP) != 7 {
		dJ = 0
		goto aN
	}
	aqH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cm = base.I32_trunc_sat_f64_u(aqH)
	lE = c + cm
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(lE)+6)))
	if dI == 0 {
		dJ = cm
		goto aN
	}
	afy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = afz
	Hc = Fn1189(m, b+3104)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	if Hc != 0 {
		dJ = cm
		goto aN
	}
	He = 0
	Hf = *(*int32)(unsafe.Add(a, _consts[57]))
	Hg = *(*int32)(unsafe.Add(a, _consts[60]))
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(Hf+Hg+dI*24)+22)))
	if Hh == 0 {
		goto e8
	}
	dJ = cm
aN:
	afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = afB
	Fn1036(m, b+12528, b+3088)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	afC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = afC
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = afD
	aqI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Hj = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aqI))))
	lF = lD
	ge = dJ
	gf = Hj
	dK = 65536
e9:
	Hp = *(*int32)(unsafe.Add(a, _consts[63]))
	if gf == 0 {
		goto i
	}
	lG = c + ge
	Hq = 0
	Hr = *(*int32)(unsafe.Add(a, _consts[64]))
	aI = lF + c + 9
	aJ = Hq
	N = rO
	gg = c
fa:
	if dK != 65536 {
		goto fb
	}
	aqJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gh = c + base.I32_trunc_sat_f64_u(aqJ)
	Hs = *(*int32)(unsafe.Add(a, uint32(gh)))
	if uint32(Hs) <= uint32(aJ) {
		goto aO
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	if uint32(Ht) <= uint32(aJ) {
		goto aO
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	bK = *(*int64)(unsafe.Add(a, uint32(gg+Hu)))
	if bK == 0 {
		goto aO
	}
	if 18444492273895866367 < uint64(bK) {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bK
aP:
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = afE
	afF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = afF
fd:
	Hx = int32(*(*uint16)(unsafe.Add(a, uint32(lG)+6)))
	if dK == Hx {
		goto L
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Hy != 7 {
		goto fe
	}
	Hz = *(*int32)(unsafe.Add(a, _consts[63]))
	if Hz == Hp {
		goto L
	}
fe:
	afG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = afG
	afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = afJ
	Fn1554(m, b+11232, b+3072, b+3056)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if 1 < uint64(rS+-1) {
		goto ff
	}
	vA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	vB = float64(0)
	if base.F64_gt(vA, vB)|base.F64_lt(vA, vB) == 1 {
		goto L
	}
	S = N
k:
	md = aJ + 1
	if gf != md {
		aI = aI + 12
		aJ = md
		N = S
		gg = gg + 8
		goto fa
	}
	goto i
fg:
	qH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qH
	qI = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qI
	Zs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Zt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = qH
	Ed = Fn2625(m, b+7696, b+7680)
	a = m.M
	if Ed == 0 {
		goto fh
	}
	ec = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ec
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ec
	Zu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Zu
	qJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qJ
	kx = 0
	if base.I32_wrap_i64(qJ) != 7 {
		du = kx
		goto aQ
	}
	aqe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ci = base.I32_trunc_sat_f64_u(aqe)
	ky = c + ci
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ky)+6)))
	if dt == 0 {
		du = ci
		goto aQ
	}
	Zv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Zw
	Ee = Fn1189(m, b+7664)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	if Ee != 0 {
		du = ci
		goto aQ
	}
	Eg = 0
	Eh = *(*int32)(unsafe.Add(a, _consts[57]))
	Ei = *(*int32)(unsafe.Add(a, _consts[60]))
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(Eh+Ei+dt*24)+22)))
	if Ej == 0 {
		goto fi
	}
	du = ci
aQ:
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Zy
	Fn1036(m, b+12528, b+7648)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ZA
	aqf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	kz = base.I32_trunc_sat_f64_u(aqf)
	El = *(*int32)(unsafe.Add(a, uint32(c+kz)))
	kA = kz
	fH = kx
	fI = du
	dv = 65536
	fJ = El
fj:
	Er = *(*int32)(unsafe.Add(a, _consts[63]))
	if fJ != 0 {
		goto fk
	}
	kN = fH
	qY = 0
fl:
	qZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aa0
	if base.I32_wrap_i64(qZ) != 7 {
		dy = 0
		goto aR
	}
	aqm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cj = base.I32_trunc_sat_f64_u(aqm)
	kO = c + cj
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(kO)+6)))
	if dx == 0 {
		dy = cj
		goto aR
	}
	aa1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aa1
	aa2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aa2
	E4 = Fn1189(m, b+7104)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	if E4 != 0 {
		dy = cj
		goto aR
	}
	E6 = 0
	E7 = *(*int32)(unsafe.Add(a, _consts[57]))
	E8 = *(*int32)(unsafe.Add(a, _consts[60]))
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(E7+E8+dx*24)+22)))
	if E9 == 0 {
		goto fm
	}
	dy = cj
aR:
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa3
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aa4
	Fn1036(m, b+12528, b+7088)
	a = m.M
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aa5
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa6
	aqn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Fb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aqn))))
	kP = kN
	fR = dy
	fS = Fb
	dz = 65536
fn:
	Fh = *(*int32)(unsafe.Add(a, _consts[63]))
	if fS != 0 {
		goto fo
	}
	hv = 7
fp:
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = adi
	adj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = adj
	adk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = adk
	if hv == 0 {
		goto cR
	}
	if hv != 7 {
		goto fq
	}
	aqx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(aqx) == 0 {
		goto cR
	}
fq:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(rn+-1) {
		goto fr
	}
	vb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	vc = float64(0)
	fZ = base.F64_gt(vb, vc) | base.F64_lt(vb, vc)
cS:
	eh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eh
	ro = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_s(fZ)
	adn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ado
	adp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = adp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = eh
	adq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = adq
	adr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = adr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eh
	Fn167(m, b+13248, l1, b+6352, b+6336, b+6320, b+6304)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	goto i
fs:
	pJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = pJ
	pK = 4681147115756322816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = pK
	Vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = Vq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = pJ
	BX = Fn2625(m, b+10704, b+10688)
	a = m.M
	if BX == 0 {
		goto b
	}
	pL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pL
	pM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pL
	Vr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Vr
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pN
	jI = 0
	if base.I32_wrap_i64(pN) != 7 {
		dk = jI
		goto aS
	}
	apL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cc = base.I32_trunc_sat_f64_u(apL)
	jJ = c + cc
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(jJ)+6)))
	if dj == 0 {
		dk = cc
		goto aS
	}
	Vs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Vt
	BY = Fn1189(m, b+10672)
	a = m.M
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	if BY != 0 {
		dk = cc
		goto aS
	}
	B0 = 0
	B1 = *(*int32)(unsafe.Add(a, _consts[57]))
	B2 = *(*int32)(unsafe.Add(a, _consts[60]))
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(B1+B2+dj*24)+22)))
	if B3 == 0 {
		goto ft
	}
	dk = cc
aS:
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Vv
	Fn1036(m, b+12528, b+10656)
	a = m.M
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Vx
	apM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	jK = base.I32_trunc_sat_f64_u(apM)
	B5 = *(*int32)(unsafe.Add(a, uint32(c+jK)))
	jL = jK
	fm = jI
	fn = dk
	dl = 65536
	fo = B5
fu:
	Cb = *(*int32)(unsafe.Add(a, _consts[63]))
	if fo != 0 {
		goto fv
	}
	jY = fm
	p1 = 0
fw:
	p2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p2
	WZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = WZ
	if base.I32_wrap_i64(p2) != 7 {
		do = 0
		goto aT
	}
	apT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cd = base.I32_trunc_sat_f64_u(apT)
	jZ = c + cd
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+6)))
	if dn == 0 {
		do = cd
		goto aT
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = W1
	CP = Fn1189(m, b+10096)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	if CP != 0 {
		do = cd
		goto aT
	}
	CR = 0
	CS = *(*int32)(unsafe.Add(a, _consts[57]))
	CT = *(*int32)(unsafe.Add(a, _consts[60]))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(CS+CT+dn*24)+22)))
	if CU == 0 {
		goto fx
	}
	do = cd
aT:
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = W3
	Fn1036(m, b+12528, b+10080)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = W5
	apU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	CW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(apU))))
	j0 = jY
	fx = do
	fy = CW
	dp = 65536
fy:
	C2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if fy == 0 {
		goto fz
	}
	dq = c + l1
	j1 = c + fx
	C3 = 0
	C4 = *(*int32)(unsafe.Add(a, _consts[64]))
	uw = base.F64_convert_i32_u(l1)
	aA = j0 + c + 9
	aB = C3
	j = p1
	fz = c
fA:
	if dp != 65536 {
		goto fB
	}
	apV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fA = c + base.I32_trunc_sat_f64_u(apV)
	C5 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if uint32(C5) <= uint32(aB) {
		goto aU
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if uint32(C6) <= uint32(aB) {
		goto aU
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(fz+C7)))
	if bA == 0 {
		goto aU
	}
	if 18444492273895866367 < uint64(bA) {
		goto fC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bA
aV:
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = W7
fD:
	Da = int32(*(*uint16)(unsafe.Add(a, uint32(j1)+6)))
	if dp == Da {
		goto M
	}
	Db = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Db != 7 {
		goto fE
	}
	Dc = *(*int32)(unsafe.Add(a, _consts[63]))
	if Dc == C2 {
		goto M
	}
fE:
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Xb
	Fn1554(m, b+11792, b+10064, b+10048)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if 1 < uint64(p5+-1) {
		goto fF
	}
	ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	uy = float64(0)
	if base.F64_gt(ux, uy)|base.F64_lt(ux, uy) == 1 {
		goto M
	}
	k = j
d:
	kw = aB + 1
	if fy != kw {
		aA = aA + 12
		aB = kw
		j = k
		fz = fz + 8
		goto fA
	}
fz:
	Zm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Zn
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Zp
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Zr
	Fn753(m, b+12528, l1, b+9152, b+9136, b+9120)
	a = m.M
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	goto i
fG:
	o5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = o5
	o6 = 4681440685360939008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = o6
	Ru = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = o5
	zT = Fn2625(m, b+9072, b+9056)
	a = m.M
	if zT == 0 {
		goto b
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o7
	Rw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Rw
	i3 = 0
	if base.I32_wrap_i64(o7) != 7 {
		dc = i3
		goto aW
	}
	apq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ca = base.I32_trunc_sat_f64_u(apq)
	i4 = c + ca
	db = int32(*(*uint16)(unsafe.Add(a, uint32(i4)+6)))
	if db == 0 {
		dc = ca
		goto aW
	}
	Rx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Ry
	zU = Fn1189(m, b+9040)
	a = m.M
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if zU != 0 {
		dc = ca
		goto aW
	}
	zW = 0
	zX = *(*int32)(unsafe.Add(a, _consts[57]))
	zY = *(*int32)(unsafe.Add(a, _consts[60]))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(zX+zY+db*24)+22)))
	if zZ == 0 {
		goto fH
	}
	dc = ca
aW:
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = RA
	Fn1036(m, b+12528, b+9024)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = RC
	apr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	i5 = base.I32_trunc_sat_f64_u(apr)
	z1 = *(*int32)(unsafe.Add(a, uint32(c+i5)))
	i6 = i5
	e2 = i3
	e3 = dc
	dd = 65536
	e4 = z1
fI:
	z7 = *(*int32)(unsafe.Add(a, _consts[63]))
	if e4 != 0 {
		goto fJ
	}
	jj = e2
	pl = 0
fK:
	pm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pm
	S6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S6
	if base.I32_wrap_i64(pm) != 7 {
		dg = 0
		goto aX
	}
	apy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cb = base.I32_trunc_sat_f64_u(apy)
	jk = c + cb
	df = int32(*(*uint16)(unsafe.Add(a, uint32(jk)+6)))
	if df == 0 {
		dg = cb
		goto aX
	}
	S7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = S8
	AM = Fn1189(m, b+8448)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	if AM != 0 {
		dg = cb
		goto aX
	}
	AO = 0
	AP = *(*int32)(unsafe.Add(a, _consts[57]))
	AQ = *(*int32)(unsafe.Add(a, _consts[60]))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(AP+AQ+df*24)+22)))
	if AR == 0 {
		goto fL
	}
	dg = cb
aX:
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Ta
	Fn1036(m, b+12528, b+8432)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Tc
	apz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	AT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(apz))))
	jl = jj
	fd = dg
	fe = AT
	dh = 65536
fM:
	AZ = *(*int32)(unsafe.Add(a, _consts[63]))
	if fe == 0 {
		goto i
	}
	jm = c + l1
	jn = c + fd
	A0 = 0
	A1 = *(*int32)(unsafe.Add(a, _consts[64]))
	ax = jl + c + 9
	ay = A0
	R = pl
	ff = c
fN:
	if dh != 65536 {
		goto fO
	}
	apA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fg = c + base.I32_trunc_sat_f64_u(apA)
	A2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if uint32(A2) <= uint32(ay) {
		goto aY
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if uint32(A3) <= uint32(ay) {
		goto aY
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(ff+A4)))
	if bu == 0 {
		goto aY
	}
	if 18444492273895866367 < uint64(bu) {
		goto fP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bu
aZ:
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Te
fQ:
	A7 = int32(*(*uint16)(unsafe.Add(a, uint32(jn)+6)))
	if dh == A7 {
		goto N
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if A8 != 7 {
		goto fR
	}
	A9 = *(*int32)(unsafe.Add(a, _consts[63]))
	if A9 == AZ {
		goto N
	}
fR:
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = Ti
	Fn1554(m, b+11408, b+8416, b+8400)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if 1 < uint64(pp+-1) {
		goto fS
	}
	t0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	t1 = float64(0)
	if base.F64_gt(t0, t1)|base.F64_lt(t0, t1) == 1 {
		goto N
	}
	V = R
m:
	jH = ay + 1
	if fe != jH {
		ax = ax + 12
		ay = jH
		R = V
		ff = ff + 8
		goto fN
	}
	goto i
fT:
	o3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = o3
	o4 = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = o4
	Rs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Rt
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = o3
	zS = Fn2625(m, b+3680, b+3664)
	a = m.M
	if zS == 0 {
		goto b
	}
	goto f
fU:
	o1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = o1
	o2 = 4681428590733033472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = o2
	Rq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Rr
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = o1
	zR = Fn2625(m, b+2288, b+2272)
	a = m.M
	if zR != 0 {
		e = c
		goto p
	}
	goto b
fV:
	oZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = oZ
	o0 = 4680659482349404160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = o0
	Ro = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Rp
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = oZ
	zQ = Fn2625(m, b+2256, b+2240)
	a = m.M
	if zQ == 0 {
		goto b
	}
	e = c
	goto p
fW:
	nQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = nQ
	nR = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = nR
	Mr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = Ms
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = nQ
	xc = Fn2625(m, b+5952, b+5936)
	a = m.M
	if xc == 0 {
		goto b
	}
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bl
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bm
	Mt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Mt
	nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nS
	hY = 0
	if base.I32_wrap_i64(nS) != 7 {
		c3 = hY
		goto a0
	}
	aoD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	b2 = base.I32_trunc_sat_f64_u(aoD)
	hZ = c + b2
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ)+6)))
	if c2 == 0 {
		c3 = b2
		goto a0
	}
	Mu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Mv
	xd = Fn1189(m, b+5920)
	a = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	if xd != 0 {
		c3 = b2
		goto a0
	}
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[57]))
	xh = *(*int32)(unsafe.Add(a, _consts[60]))
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(xg+xh+c2*24)+22)))
	if xi == 0 {
		goto fX
	}
	c3 = b2
a0:
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Mx
	Fn1036(m, b+13216, b+5904)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	aoE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	h0 = base.I32_trunc_sat_f64_u(aoE)
	xk = *(*int32)(unsafe.Add(a, uint32(c+h0)))
	h1 = h0
	eH = hY
	eI = c3
	c4 = 65536
	eJ = xk
fY:
	xq = *(*int32)(unsafe.Add(a, _consts[63]))
	if eJ != 0 {
		goto fZ
	}
	ie = eH
	n5 = 0
f0:
	n6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = n6
	NW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = NW
	if base.I32_wrap_i64(n6) != 7 {
		c7 = 0
		goto a1
	}
	aoL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	b3 = base.I32_trunc_sat_f64_u(aoL)
	ig = c + b3
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ig)+6)))
	if c6 == 0 {
		c7 = b3
		goto a1
	}
	NX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = NY
	x3 = Fn1189(m, b+5360)
	a = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	if x3 != 0 {
		c7 = b3
		goto a1
	}
	x5 = 0
	x6 = *(*int32)(unsafe.Add(a, _consts[57]))
	x7 = *(*int32)(unsafe.Add(a, _consts[60]))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(x6+x7+c6*24)+22)))
	if x8 == 0 {
		goto f1
	}
	c7 = b3
a1:
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = N0
	Fn1036(m, b+12528, b+5344)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = N2
	aoM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ya = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aoM))))
	ih = ie
	eR = ya
	c8 = 65536
	eS = c7
f2:
	yg = *(*int32)(unsafe.Add(a, _consts[63]))
	if eR == 0 {
		goto f3
	}
	bX = c + l1
	ii = c + eS
	yh = 0
	yi = *(*int32)(unsafe.Add(a, _consts[64]))
	b1 = base.F64_convert_i32_u(l1)
	an = ih + c + 9
	ao = yh
	f = n5
	eT = c
f4:
	if c8 != 65536 {
		goto f5
	}
	aoN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eU = c + base.I32_trunc_sat_f64_u(aoN)
	yj = *(*int32)(unsafe.Add(a, uint32(eU)))
	if uint32(yj) <= uint32(ao) {
		goto a2
	}
	yk = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if uint32(yk) <= uint32(ao) {
		goto a2
	}
	yl = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(eT+yl)))
	if bp == 0 {
		goto a2
	}
	if 18444492273895866367 < uint64(bp) {
		goto f6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bp
a3:
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = N4
f7:
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+6)))
	if c8 == yo {
		goto O
	}
	yp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if yp != 7 {
		goto f8
	}
	yq = *(*int32)(unsafe.Add(a, _consts[63]))
	if yq == yg {
		goto O
	}
f8:
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = N8
	Fn1554(m, b+12432, b+5328, b+5312)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if 1 < uint64(n9+-1) {
		goto f9
	}
	tA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	tB = float64(0)
	if base.F64_gt(tA, tB)|base.F64_lt(tA, tB) == 1 {
		goto O
	}
	h = f
c:
	i2 = ao + 1
	if eR != i2 {
		an = an + 12
		ao = i2
		f = h
		eT = eT + 8
		goto f4
	}
f3:
	Q8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Rn
	Fn750(m, b+12528, l1, b+4160, b+4144, b+4128, b+4112, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	goto i
eQ:
	if al != 195 {
		goto ga
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hX = w9
gb:
	switch hX&65535 + -109 {
	case 0:
		goto gc
	default:
		goto b
	case 7:
		goto fs
	}
eP:
	if al != 195 {
		goto gd
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hW = w6
ge:
	switch hW&65535 + -107 {
	case 0:
		goto gf
	default:
		goto b
	case 4:
		goto fG
	case 8:
		goto fg
	}
eO:
	if al != 195 {
		goto gg
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hV = w1
gh:
	switch hV&65535 + -101 {
	case 0:
		goto gi
	default:
		goto b
	case 4:
		goto fW
	case 11:
		goto gj
	case 15:
		goto gk
	}
eL:
	if al != 195 {
		goto gl
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hU = wW
gm:
	switch hU&65535 + -98 {
	case 0:
		goto gn
	default:
		goto b
	case 6:
		goto gp
	case 10:
		goto gq
	}
eK:
	if al != 195 {
		goto gr
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hS = wU
gs:
	hT = hS&65535 + -97
	if 15 < uint32(hT) {
		goto b
	}
	if int32(1)<<(uint(hT)%32)&32833 == 0 {
		goto b
	}
	e = c
	goto p
eN:
	if al != 195 {
		goto gt
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hR = wM
gu:
	switch hR&65535 + -97 {
	case 0:
		goto gv
	case 1:
		goto gw
	default:
		goto b
	case 11:
		goto gx
	case 12:
		goto gy
	case 15:
		goto gz
	case 18:
		goto gA
	}
eM:
	if al != 195 {
		goto gB
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	hQ = wI
gC:
	switch hQ&65535 + -99 {
	case 0:
		goto gD
	case 1:
		goto fV
	default:
		goto b
	case 6:
		goto fT
	case 16:
		goto fU
	case 20:
		goto gE
	}
gB:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hQ = wJ
	goto gC
gE:
	nm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nm
	nn = 4681430240000475136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = nn
	LS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = LT
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nm
	wL = Fn2625(m, b+3744, b+3728)
	a = m.M
	if wL != 0 {
		goto f
	}
	goto b
gD:
	nk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = nk
	nl = 4681429690244661248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = nl
	LQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = LR
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = nk
	wK = Fn2625(m, b+3712, b+3696)
	a = m.M
	if wK != 0 {
		goto f
	}
	goto b
gt:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hR = wN
	goto gu
gy:
	ny = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = ny
	nz = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = nz
	L9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = L9
	Ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Ma
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ny
	wT = Fn2625(m, b+3936, b+3920)
	a = m.M
	if wT != 0 {
		goto f
	}
	goto b
gw:
	nw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = nw
	nx = 4681431889267916800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = nx
	L3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = L5
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = nw
	wS = Fn2625(m, b+3904, b+3888)
	a = m.M
	if wS != 0 {
		goto f
	}
	goto b
gv:
	nu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = nu
	nv = 4681431339512102912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = nv
	L0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = L2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = nu
	wR = Fn2625(m, b+3872, b+3856)
	a = m.M
	if wR != 0 {
		goto f
	}
	goto b
gx:
	ns = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ns
	nt = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = nt
	LY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = LZ
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ns
	wQ = Fn2625(m, b+3840, b+3824)
	a = m.M
	if wQ != 0 {
		goto f
	}
	goto b
gz:
	nq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = nq
	nr = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = nr
	LW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = LX
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = nq
	wP = Fn2625(m, b+3808, b+3792)
	a = m.M
	if wP == 0 {
		goto b
	}
	e = c
	goto p
gA:
	no = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = no
	np = 4681097087977259008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = np
	LU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = LV
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = np
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = no
	wO = Fn2625(m, b+3776, b+3760)
	a = m.M
	if wO == 0 {
		goto b
	}
	e = c
	goto p
gr:
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hS = wV
	goto gs
gl:
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hU = wX
	goto gm
gp:
	nE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = nE
	nF = 4681433538535358464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = nF
	Mf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Mg
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = nE
	w0 = Fn2625(m, b+4032, b+4016)
	a = m.M
	if w0 != 0 {
		goto f
	}
	goto b
gn:
	nC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = nC
	nD = 4681432988779544576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = nD
	Md = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Me
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = nC
	wZ = Fn2625(m, b+4000, b+3984)
	a = m.M
	if wZ != 0 {
		goto f
	}
	goto b
gq:
	nA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = nA
	nB = 4681432439023730688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = nB
	Mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = Mc
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = nA
	wY = Fn2625(m, b+3968, b+3952)
	a = m.M
	if wY == 0 {
		goto b
	}
	e = c
	goto p
gg:
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hV = w2
	goto gh
gk:
	nK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = nK
	nL = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = nL
	Ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = Mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = nK
	w5 = Fn2625(m, b+6048, b+6032)
	a = m.M
	if w5 != 0 {
		goto f
	}
	goto b
gj:
	nI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = nI
	nJ = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = nJ
	Mj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = Mk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = nI
	w4 = Fn2625(m, b+6016, b+6000)
	a = m.M
	if w4 != 0 {
		goto f
	}
	goto b
gi:
	nG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = nG
	nH = 4681437386826055680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = nH
	Mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = Mi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = nG
	w3 = Fn2625(m, b+5984, b+5968)
	a = m.M
	if w3 != 0 {
		goto f
	}
	goto b
gd:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hW = w7
	goto ge
gf:
	nM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = nM
	nN = 4681443983895822336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = nN
	Mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = Mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = nM
	w8 = Fn2625(m, b+9104, b+9088)
	a = m.M
	if w8 != 0 {
		goto f
	}
	goto b
ga:
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	hX = xa
	goto gb
gc:
	nO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = nO
	nP = 4681445083407450112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = nP
	Mp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = Mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = nO
	xb = Fn2625(m, b+10736, b+10720)
	a = m.M
	if xb != 0 {
		goto f
	}
	goto b
fX:
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
	xm = 0
	xn = *(*int32)(unsafe.Add(a, _consts[57]))
	xo = *(*int32)(unsafe.Add(a, _consts[60]))
	xp = *(*int32)(unsafe.Add(a, uint32(xn+xo+c2*24)+8))
	h1 = 0
	eH = xp + 8
	eI = b2
	c4 = c2
	eJ = xl
	goto fY
fZ:
	eK = c + h1
	h2 = c + eI
	h3 = 0
	xr = *(*int32)(unsafe.Add(a, _consts[64]))
	am = h3
	c5 = eH
	l = 0
	eL = h3
gF:
	if c4 != 65536 {
		goto gG
	}
	xs = *(*int32)(unsafe.Add(a, uint32(eK)))
	if uint32(xs) <= uint32(am) {
		goto a4
	}
	xt = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if uint32(xt) <= uint32(am) {
		goto a4
	}
	xu = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(c+(eL+xu))))
	if bn == 0 {
		goto a4
	}
	if 18444492273895866367 < uint64(bn) {
		goto gH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bn
a5:
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Mz
gI:
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+6)))
	if c4 == xx {
		goto P
	}
	xy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if xy != 7 {
		goto gJ
	}
	xz = *(*int32)(unsafe.Add(a, _consts[63]))
	if xz == xq {
		goto P
	}
gJ:
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = MD
	Fn1554(m, b+12512, b+5888, b+5872)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if 1 < uint64(nV+-1) {
		goto gK
	}
	tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	tu = float64(0)
	if base.F64_gt(tt, tu)|base.F64_lt(tt, tu) == 1 {
		goto P
	}
	n = l
g:
	ic = c5 + 12
	id = am + 1
	if eJ != id {
		am = id
		c5 = ic
		l = n
		eL = eL + 8
		goto gF
	}
	ie = ic
	n5 = n
	goto f0
a4:
	nU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nU
	goto a5
gG:
	eM = c + c5
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(eM+8))))
	if xv&4 == 0 {
		n = l
		goto g
	}
	nT = int64(*(*uint8)(unsafe.Add(a, uint32(eM+9))))
	if nT == 5 {
		n = l
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nT
	xw = *(*int32)(unsafe.Add(a, uint32(eM+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(xw)
	goto gI
gH:
	if bn&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bn)), float64(2.251799813685248e+15))
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bn))
	goto a5
P:
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = MH
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eN == 72 {
		goto gL
	}
	if eN != 7 {
		goto gM
	}
	aoF = *(*float64)(unsafe.Add(a, uint32(l4)))
	if eI != base.I32_trunc_sat_f64_u(aoF) {
		goto q
	}
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+6)))
	if c4 != xC {
		goto q
	}
	eO = c + c5
	xD = *(*int32)(unsafe.Add(a, uint32(eO+4)))
	aoG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if xD != base.I32_trunc_sat_f64_u(aoG) {
		goto q
	}
	xE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(eO+9))))
	if xE != xF {
		goto q
	}
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(eO+8))))
	if xG&1 != 0 {
		goto q
	}
	MI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = MJ
	xH = m.G0
	s = xH - 48
	m.G0 = s
	h4 = *(*int32)(unsafe.Add(a, _consts[57]))
	aoH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	h5 = h4 + base.I32_trunc_sat_f64_u(aoH)
	xI = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	eP = h4 + xI
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(h5)+6)))
	if xJ != 0 {
		goto gN
	}
	h6 = eP + am*20
	tv = *(*float64)(unsafe.Add(a, uint32(h6)+8))
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(h6)+17)))
	if cr != 58 {
		goto gO
	}
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cr
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = tv
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = cr
	nW = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = nW
	*(*int64)(unsafe.Add(a, uint32(s))) = nW
	Fn2622(m, s+32, s)
	a = m.M
	MK = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ML
cT:
	m.G0 = s + 48
gP:
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Nk
	Fn2643(m, b+12528, b+5712, 67016, 1472552)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = g4
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = No
	Fn1713(m, b+12528, b+5696, b+5680, b+5664)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g6
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Np
	if 1 < uint64(g6+-1) {
		goto gQ
	}
	tw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	tx = float64(0)
	if base.F64_gt(tw, tx)|base.F64_lt(tw, tx) == 1 {
		goto cU
	}
	n = l
	goto g
gK:
	if nV == 0 {
		n = l
		goto g
	}
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = MF
	xB = Fn2518(m, b+5856)
	a = m.M
	if xB == 0 {
		n = l
		goto g
	}
	goto P
Q:
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Ne
	goto gP
R:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nY
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = M7
	if base.I32_wrap_i64(nY) != 0 {
		goto gR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = base.F64_convert_i32_u(h9)
	nZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = nZ
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = M8
	Fn1614(m, b+12528, b+5808, a0)
	a = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Na
gR:
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Nc
	goto Q
a6:
	nX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nX
	goto R
q:
	M1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = M4
	Fn1714(m, b+12528, b+5776, b+5760)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = M6
	goto Q
gM:
	if eN&-129 != 67 {
		goto q
	}
	MU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if MU != 1 {
		goto q
	}
	MV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = MY
	Fn1117(m, b+12528, b+5744, b+5728)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = M0
	goto Q
gL:
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if MN != 1 {
		goto q
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.F64_gt(cH, float64(-1)) == 0 {
		goto cV
	}
	if base.F64_lt(cH, float64(4.294967296e+09)) == 0 {
		goto cV
	}
	a0 = base.I32_trunc_sat_f64_u(cH)
gS:
	if 2147483646 < uint32(a0) {
		goto cW
	}
	if base.F64_ne(cH, base.F64_convert_i32_u(a0)) != 0 {
		goto cW
	}
	aoJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	h9 = base.I32_trunc_sat_f64_u(aoJ)
	eQ = c + h9
	xK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if uint32(xK) <= uint32(a0) {
		goto a6
	}
	xL = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if uint32(xL) <= uint32(a0) {
		goto a6
	}
	xM = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	bo = *(*int64)(unsafe.Add(a, uint32(c+xM+a0<<3)))
	if bo == 0 {
		goto a6
	}
	if 18444492273895866367 < uint64(bo) {
		goto gT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bo
	goto R
gN:
	h7 = am << 3
	MM = int64(*(*uint8)(unsafe.Add(a, uint32(eP+am+h7&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MM
	aoI = *(*float64)(unsafe.Add(a, uint32(eP+h7+am&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aoI
	goto cT
gO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = tv
	goto cT
cV:
	if base.F64_gt(cH, float64(0)) != 0 {
		goto gU
	}
	h8 = 0
gV:
	a0 = h8
	goto gS
gU:
	h8 = -1
	goto gV
cW:
	MO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = MR
	Fn1714(m, b+12528, b+5840, b+5824)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = MT
	goto Q
gT:
	if bo&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bo)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bo))
	goto R
cU:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if n0 == 0 {
		n = l
		goto g
	}
	if n0 != 7 {
		goto gW
	}
	aoK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(aoK) == 0 {
		n = l
		goto g
	}
gW:
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = Nt
	xU = Fn2624(m, b+5632, 94136, 7)
	a = m.M
	if xU != 0 {
		n = l
		goto g
	}
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = Nv
	xV = Fn2624(m, b+5616, 4392, 5)
	a = m.M
	if xV != 0 {
		n = l
		goto g
	}
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = Nx
	xW = Fn2624(m, b+5600, 93024, 12)
	a = m.M
	if xW == 0 {
		goto gX
	}
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Nz
gX:
	NA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = ND
	Fn2643(m, b+13088, b+5584, 67016, 1472624)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = n1
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = NH
	Fn1713(m, b+12528, b+5568, b+5552, b+5536)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d4
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d4
	if 1 < uint64(d4+-1) {
		goto gY
	}
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	tz = float64(0)
	if base.F64_gt(ty, tz)|base.F64_lt(ty, tz) != 1 {
		goto a7
	}
	n = l
	goto g
gQ:
	if g6 == 0 {
		n = l
		goto g
	}
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Nr
	xT = Fn2518(m, b+5648)
	a = m.M
	if xT == 0 {
		n = l
		goto g
	}
	goto cU
a7:
	if l == 6 {
		goto gZ
	}
	x0 = 0
	ia = Fn2512(m, x0, 6)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, _consts[57]))
	ib = ia + x1
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ib))) = xr + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ia)
gZ:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = T
	n4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = T
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = NL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = T
	NM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = NR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = T
	NS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = NV
	Fn869(m, b+12528, b+5504, l1, b+5488, b+5472, b+5456, b+5440, b+5424, b+5408, b+5392, b+5376)
	a = m.M
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	n = 6
	goto g
gY:
	if d4 == 0 {
		goto a7
	}
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = NJ
	xZ = Fn2518(m, b+5520)
	a = m.M
	if xZ != 0 {
		n = l
		goto g
	}
	goto a7
f1:
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(ig))))
	yc = 0
	yd = *(*int32)(unsafe.Add(a, _consts[57]))
	ye = *(*int32)(unsafe.Add(a, _consts[60]))
	yf = *(*int32)(unsafe.Add(a, uint32(yd+ye+c6*24)+8))
	ih = yf + 8
	eR = yb
	c8 = c6
	eS = b3
	goto f2
a2:
	n8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = n8
	goto a3
f5:
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if ym&4 == 0 {
		h = f
		goto c
	}
	n7 = int64(*(*uint8)(unsafe.Add(a, uint32(an))))
	if n7 == 5 {
		h = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = n7
	yn = *(*int32)(unsafe.Add(a, uint32(an+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(yn)
	goto f7
f6:
	if bp&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bp)), float64(2.251799813685248e+15))
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bp))
	goto a3
O:
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Oc
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eV == 72 {
		goto g0
	}
	if eV != 7 {
		goto g1
	}
	aoO = *(*float64)(unsafe.Add(a, uint32(l5)))
	if eS != base.I32_trunc_sat_f64_u(aoO) {
		goto r
	}
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+6)))
	if c8 != yt {
		goto r
	}
	yu = *(*int32)(unsafe.Add(a, uint32(an+-5)))
	aoP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if yu != base.I32_trunc_sat_f64_u(aoP) {
		goto r
	}
	yv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if yv != yw {
		goto r
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if yx&1 != 0 {
		goto r
	}
	Od = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = Oe
	yy = m.G0
	t = yy - 48
	m.G0 = t
	ij = *(*int32)(unsafe.Add(a, _consts[57]))
	aoQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	ik = ij + base.I32_trunc_sat_f64_u(aoQ)
	yz = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	eW = ij + yz
	yA = int32(*(*uint16)(unsafe.Add(a, uint32(ik)+6)))
	if yA != 0 {
		goto g2
	}
	il = eW + ao*20
	tC = *(*float64)(unsafe.Add(a, uint32(il)+8))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(il)+17)))
	if cs != 58 {
		goto g3
	}
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cs
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = tC
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = cs
	oa = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = oa
	*(*int64)(unsafe.Add(a, uint32(t))) = oa
	Fn2622(m, t+32, t)
	a = m.M
	Of = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Og
cX:
	m.G0 = t + 48
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Oj
g4:
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ON
	ip = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ip != 72 {
		goto g5
	}
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if OO != 1 {
		goto a8
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.F64_gt(cJ, float64(-1)) == 0 {
		goto cY
	}
	if base.F64_lt(cJ, float64(4.294967296e+09)) == 0 {
		goto cY
	}
	a2 = base.I32_trunc_sat_f64_u(cJ)
g6:
	if 2147483646 < uint32(a2) {
		goto cZ
	}
	if base.F64_ne(cJ, base.F64_convert_i32_u(a2)) != 0 {
		goto cZ
	}
	aoT = *(*float64)(unsafe.Add(a, uint32(l4)))
	ir = base.I32_trunc_sat_f64_u(aoT)
	eY = c + ir
	yI = *(*int32)(unsafe.Add(a, uint32(eY)))
	if uint32(yI) <= uint32(a2) {
		goto a9
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if uint32(yJ) <= uint32(a2) {
		goto a9
	}
	yK = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	br = *(*int64)(unsafe.Add(a, uint32(c+yK+a2<<3)))
	if br == 0 {
		goto a9
	}
	if 18444492273895866367 < uint64(br) {
		goto g7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = br
ba:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = of
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = O8
	if base.I32_wrap_i64(of) != 0 {
		goto g8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.F64_convert_i32_u(ir)
	og = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = og
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = O9
	Fn1614(m, b+12528, b+5056, a2)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Pb
g8:
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Pd
bb:
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = Pj
	Fn2643(m, b+12528, b+5040, 67016, 1472696)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = g7
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = Pn
	Fn1713(m, b+12528, b+5024, b+5008, b+4992)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g9
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Po
	if 1 < uint64(g9+-1) {
		goto g9
	}
	tD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	tE = float64(0)
	if base.F64_gt(tD, tE)|base.F64_lt(tD, tE) == 1 {
		goto c0
	}
	h = f
	goto c
f9:
	if n9 == 0 {
		h = f
		goto c
	}
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Oa
	ys = Fn2518(m, b+5296)
	a = m.M
	if ys == 0 {
		h = f
		goto c
	}
	goto O
S:
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = OL
	goto g4
T:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oc
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = OE
	if base.I32_wrap_i64(oc) != 0 {
		goto ha
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = base.F64_convert_i32_u(io)
	od = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = od
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = OF
	Fn1614(m, b+12528, b+5248, a1)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = OH
ha:
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = OJ
	goto S
bc:
	ob = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ob
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ob
	goto T
r:
	Oy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = OB
	Fn1714(m, b+12528, b+5216, b+5200)
	a = m.M
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = OD
	goto S
g1:
	if eV&-129 != 67 {
		goto r
	}
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if Or != 1 {
		goto r
	}
	Os = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Ov
	Fn1117(m, b+12528, b+5184, b+5168)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ox
	goto S
g0:
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if Ok != 1 {
		goto r
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.F64_gt(cI, float64(-1)) == 0 {
		goto c1
	}
	if base.F64_lt(cI, float64(4.294967296e+09)) == 0 {
		goto c1
	}
	a1 = base.I32_trunc_sat_f64_u(cI)
hb:
	if 2147483646 < uint32(a1) {
		goto c2
	}
	if base.F64_ne(cI, base.F64_convert_i32_u(a1)) != 0 {
		goto c2
	}
	aoS = *(*float64)(unsafe.Add(a, uint32(l5)))
	io = base.I32_trunc_sat_f64_u(aoS)
	eX = c + io
	yB = *(*int32)(unsafe.Add(a, uint32(eX)))
	if uint32(yB) <= uint32(a1) {
		goto bc
	}
	yC = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if uint32(yC) <= uint32(a1) {
		goto bc
	}
	yD = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	bq = *(*int64)(unsafe.Add(a, uint32(c+yD+a1<<3)))
	if bq == 0 {
		goto bc
	}
	if 18444492273895866367 < uint64(bq) {
		goto hc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bq
	goto T
g2:
	im = ao << 3
	Oh = int64(*(*uint8)(unsafe.Add(a, uint32(eW+ao+im&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Oh
	aoR = *(*float64)(unsafe.Add(a, uint32(eW+im+ao&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aoR
	goto cX
g3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tC
	goto cX
c1:
	if base.F64_gt(cI, float64(0)) != 0 {
		goto hd
	}
	in = 0
he:
	a1 = in
	goto hb
hd:
	in = -1
	goto he
c2:
	Ol = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = Oo
	Fn1714(m, b+12528, b+5280, b+5264)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Oq
	goto S
hc:
	if bq&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bq)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bq))
	goto T
a9:
	oe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oe
	goto ba
a8:
	O2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = O5
	Fn1714(m, b+12528, b+5120, b+5104)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = O7
	goto bb
g5:
	if ip&-129 != 67 {
		goto a8
	}
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if OV != 1 {
		goto a8
	}
	OW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = OZ
	Fn1117(m, b+12528, b+5152, b+5136)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = O1
	goto bb
cY:
	if base.F64_gt(cJ, float64(0)) != 0 {
		goto hf
	}
	iq = 0
hg:
	a2 = iq
	goto g6
hf:
	iq = -1
	goto hg
cZ:
	OP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = OS
	Fn1714(m, b+12528, b+5088, b+5072)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = OU
	goto bb
g7:
	if br&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(br)), float64(2.251799813685248e+15))
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(br)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(br))
	goto ba
c0:
	tF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	yS = base.B2i32(ct == 0)
	if ct == 0 {
		goto hh
	}
	if ct != 7 {
		goto bd
	}
	if base.I32_trunc_sat_f64_u(tF) != 0 {
		goto bd
	}
hh:
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if oh == 0 {
		h = f
		goto c
	}
	if oh != 7 {
		goto bd
	}
	aoU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(aoU) == 0 {
		h = f
		goto c
	}
bd:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if ap|128 != 195 {
		goto e
	}
	aoV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	p = c + base.I32_trunc_sat_f64_u(aoV)
	yT = *(*int32)(unsafe.Add(a, uint32(p)))
	switch yT + -4 {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	case 3:
		goto hk
	case 4:
		goto hl
	case 8:
		goto hm
	case 10:
		goto hn
	case 19:
		goto ho
	}
e:
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if oX != 1 {
		goto hp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	iU = base.B2i32(oW != 1) | base.F64_ne(eq, er)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(iU)
	if iU != 0 {
		goto U
	}
	h = f
	goto c
g9:
	if g9 == 0 {
		h = f
		goto c
	}
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = Pq
	yR = Fn2518(m, b+4976)
	a = m.M
	if yR == 0 {
		h = f
		goto c
	}
	goto c0
hq:
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = Q0
	zM = m.G0
	av = zM - 32
	m.G0 = av
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	if oY != 1 {
		goto hr
	}
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	apl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	apm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	b9 = base.B2i32(Q1 == 1) & base.F64_eq(apl, apm)
be:
	m.G0 = av + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b9 != 0 {
		goto hs
	}
	tN = float64(1)
ht:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tN
	if b9 != 0 {
		goto hu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	app = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	zO = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(app))+912)) = uint8(zO)
hu:
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q7
	h = f
	goto c
hv:
	oU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = oU
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = QE
	oV = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = oU
	zH = Fn2625(m, b+4400, b+4384)
	a = m.M
	if zH != 0 {
		goto hq
	}
	goto e
hw:
	oR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = oR
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = Qr
	oS = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = oR
	zD = Fn2625(m, b+4464, b+4448)
	a = m.M
	if zD == 0 {
		goto e
	}
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Qv
	zE = m.G0
	au = zE - 32
	m.G0 = au
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	if oT != 1 {
		goto hx
	}
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	apg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	aph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	b8 = base.B2i32(Qw == 1) & base.F64_eq(apg, aph)
bf:
	m.G0 = au + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b8 != 0 {
		goto hy
	}
	tK = float64(1)
hz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tK
	if b8 != 0 {
		goto hA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	apk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	zG = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(apk))+912)) = uint8(zG)
hA:
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = QC
	h = f
	goto c
c3:
	if ct == 0 {
		h = f
		goto c
	}
	if ct != 7 {
		goto hB
	}
	if base.I32_trunc_sat_f64_u(tF) == 0 {
		h = f
		goto c
	}
hB:
	iH = 72
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(iI<<1)+uint32(_consts[370]))))
	eZ = iI * 12
	c9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[371])))
	zq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[372])))
	if uint32(zq) <= uint32(c9) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[371]))) = c9 + iJ
	zr = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(zr+int32(uint32(c9)>>4)))) = uint8(iH)
	bY = c9
hD:
	da = c + bY
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bY + 16
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	oy = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = oy
	oz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = oy
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	oB = oA + -1
	if 3 < uint64(oB) {
		goto bg
	}
	switch base.I32_wrap_i64(oB) {
	default:
	case 1, 2:
		goto bg
	case 3:
		goto hE
	}
	oC = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(oC) {
		goto hF
	}
	oD = oC
hG:
	d5 = oD
c4:
	zv = 0
	zw = *(*int32)(unsafe.Add(a, _consts[57]))
	iN = zw + bY
	*(*int32)(unsafe.Add(a, uint32(iN))) = 1
	if d5 == 0 {
		goto hH
	}
	oF = d5
hI:
	*(*int64)(unsafe.Add(a, uint32(iN+zv)+16)) = oF
	Ql = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = Qm
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	oH = oG + -1
	if 3 < uint64(oH) {
		goto bh
	}
	switch base.I32_wrap_i64(oH) {
	default:
	case 1, 2:
		goto bh
	case 3:
		goto hJ
	}
	oI = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(oI) {
		goto hK
	}
	oJ = oI
hL:
	d6 = oJ
c5:
	zz = *(*int32)(unsafe.Add(a, _consts[57]))
	iR = zz + bY
	*(*int32)(unsafe.Add(a, uint32(iR))) = 2
	if d6 == 0 {
		goto hM
	}
	oL = d6
hN:
	*(*int64)(unsafe.Add(a, uint32(iR+8)+16)) = oL
	*(*int32)(unsafe.Add(a, uint32(da))) = 2
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = aQ
	oM = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = oM
	oN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = oN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = base.F64_convert_i32_u(bY)
	oO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = oO
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Qn
	Fn798(m, b+12528, b+4864, b+4848, b+4832, b+4816)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oQ
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = I
	Fn1015(m, b+12176, b+4800, b+4784, b+4768, b+4752)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Qp
	Fn2530(m, b+4736)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	if ap != 195 {
		goto hO
	}
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	iG = zn
hP:
	if iG != 100 {
		goto e
	}
	ow = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ow
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = Qk
	ox = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = ow
	zp = Fn2625(m, b+4960, b+4944)
	a = m.M
	if zp == 0 {
		goto e
	}
	goto c3
hl:
	if ap != 195 {
		goto hQ
	}
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	iF = zk
hR:
	if iF != 99 {
		goto e
	}
	ou = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = ou
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = Qi
	ov = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = ou
	zm = Fn2625(m, b+4928, b+4912)
	a = m.M
	if zm != 0 {
		goto c3
	}
	goto e
hm:
	if ap != 195 {
		goto hS
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	iC = ze
hT:
	if iC != 100 {
		goto e
	}
	or = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = or
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = P5
	os = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = or
	zg = Fn2625(m, b+4720, b+4704)
	a = m.M
	if zg == 0 {
		goto e
	}
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = P9
	zh = m.G0
	at = zh - 32
	m.G0 = at
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	if ot != 1 {
		goto hU
	}
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	apb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	apc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	b7 = base.B2i32(Qa == 1) & base.F64_eq(apb, apc)
bi:
	m.G0 = at + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b7 != 0 {
		goto hV
	}
	tJ = float64(1)
hW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tJ
	if b7 != 0 {
		goto hX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	apf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	zj = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(apf))+912)) = uint8(zj)
hX:
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Qg
	h = f
	goto c
hj:
	if ap != 195 {
		goto hY
	}
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	iz = y8
hZ:
	if iz != 118 {
		goto e
	}
	oo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = oo
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = PS
	op = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = op
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = op
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = oo
	za = Fn2625(m, b+4656, b+4640)
	a = m.M
	if za == 0 {
		goto e
	}
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = PW
	zb = m.G0
	as = zb - 32
	m.G0 = as
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	if oq != 1 {
		goto h0
	}
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	ao6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	ao7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	b6 = base.B2i32(PX == 1) & base.F64_eq(ao6, ao7)
bj:
	m.G0 = as + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b6 != 0 {
		goto h1
	}
	tI = float64(1)
h2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tI
	if b6 != 0 {
		goto h3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	apa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	zd = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(apa))+912)) = uint8(zd)
h3:
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = P3
	h = f
	goto c
hn:
	if ap != 195 {
		goto h4
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	iw = y2
h5:
	if iw != 100 {
		goto e
	}
	ol = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = ol
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = PF
	om = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ol
	y4 = Fn2625(m, b+4592, b+4576)
	a = m.M
	if y4 == 0 {
		goto e
	}
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = PJ
	y5 = m.G0
	ar = y5 - 32
	m.G0 = ar
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	if on != 1 {
		goto h6
	}
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	ao1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	ao2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	b5 = base.B2i32(PK == 1) & base.F64_eq(ao1, ao2)
bk:
	m.G0 = ar + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b5 != 0 {
		goto h7
	}
	tH = float64(1)
h8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tH
	if b5 != 0 {
		goto h9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	ao5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	y7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ao5))+912)) = uint8(y7)
h9:
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = PQ
	h = f
	goto c
hk:
	if ap != 195 {
		goto ia
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	it = yW
ib:
	if it != 99 {
		goto e
	}
	oi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = oi
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Ps
	oj = 4681205389872594944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = oi
	yY = Fn2625(m, b+4528, b+4512)
	a = m.M
	if yY == 0 {
		goto e
	}
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = Pw
	yZ = m.G0
	aq = yZ - 32
	m.G0 = aq
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	if ok != 1 {
		goto ic
	}
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	aoW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	aoX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	b4 = base.B2i32(Px == 1) & base.F64_eq(aoW, aoX)
bl:
	m.G0 = aq + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if b4 != 0 {
		goto id
	}
	tG = float64(1)
ie:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tG
	if b4 != 0 {
		goto ig
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b1
	*(*int64)(unsafe.Add(a, uint32(bX)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	ao0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	y1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ao0))+912)) = uint8(y1)
ig:
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = PD
	h = f
	goto c
hi:
	if ap != 195 {
		goto ih
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	is = yU
ii:
	switch is&65535 + -110 {
	case 0:
		goto hw
	default:
		goto e
	case 6:
		goto hv
	}
ih:
	yV = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	is = yV
	goto ii
ia:
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	it = yX
	goto ib
ic:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	iv = base.I32_wrap_i64(ok)
	if iv&-129 != 67 {
		goto ij
	}
	if iu&-129 == 67 {
		Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
		*(*int64)(unsafe.Add(a, uint32(aq)+24)) = Py
		Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
		*(*int64)(unsafe.Add(a, uint32(aq)+16)) = Pz
		PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
		*(*int64)(unsafe.Add(a, uint32(aq))) = PA
		PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = PB
		y0 = Fn2625(m, aq+16, aq)
		a = m.M
		b4 = y0
		goto bl
	}
ij:
	if iv != iu {
		b4 = 0
		goto bl
	}
	aoY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	aoZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	b4 = base.B2i32(base.I32_trunc_sat_f64_u(aoY) == base.I32_trunc_sat_f64_u(aoZ))
	goto bl
id:
	tG = float64(0)
	goto ie
h4:
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	iw = y3
	goto h5
h6:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	iy = base.I32_wrap_i64(on)
	if iy&-129 != 67 {
		goto ik
	}
	if ix&-129 == 67 {
		PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
		*(*int64)(unsafe.Add(a, uint32(ar)+24)) = PL
		PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
		*(*int64)(unsafe.Add(a, uint32(ar)+16)) = PM
		PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
		*(*int64)(unsafe.Add(a, uint32(ar))) = PN
		PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = PO
		y6 = Fn2625(m, ar+16, ar)
		a = m.M
		b5 = y6
		goto bk
	}
ik:
	if iy != ix {
		b5 = 0
		goto bk
	}
	ao3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	ao4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	b5 = base.B2i32(base.I32_trunc_sat_f64_u(ao3) == base.I32_trunc_sat_f64_u(ao4))
	goto bk
h7:
	tH = float64(0)
	goto h8
hY:
	y9 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	iz = y9
	goto hZ
h0:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	iB = base.I32_wrap_i64(oq)
	if iB&-129 != 67 {
		goto il
	}
	if iA&-129 == 67 {
		PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
		*(*int64)(unsafe.Add(a, uint32(as)+24)) = PY
		PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
		*(*int64)(unsafe.Add(a, uint32(as)+16)) = PZ
		P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
		*(*int64)(unsafe.Add(a, uint32(as))) = P0
		P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = P1
		zc = Fn2625(m, as+16, as)
		a = m.M
		b6 = zc
		goto bj
	}
il:
	if iB != iA {
		b6 = 0
		goto bj
	}
	ao8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	ao9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	b6 = base.B2i32(base.I32_trunc_sat_f64_u(ao8) == base.I32_trunc_sat_f64_u(ao9))
	goto bj
h1:
	tI = float64(0)
	goto h2
hS:
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	iC = zf
	goto hT
hU:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	iE = base.I32_wrap_i64(ot)
	if iE&-129 != 67 {
		goto im
	}
	if iD&-129 == 67 {
		Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = Qb
		Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = Qc
		Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
		*(*int64)(unsafe.Add(a, uint32(at))) = Qd
		Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = Qe
		zi = Fn2625(m, at+16, at)
		a = m.M
		b7 = zi
		goto bi
	}
im:
	if iE != iD {
		b7 = 0
		goto bi
	}
	apd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	ape = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	b7 = base.B2i32(base.I32_trunc_sat_f64_u(apd) == base.I32_trunc_sat_f64_u(ape))
	goto bi
hV:
	tJ = float64(0)
	goto hW
hQ:
	zl = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	iF = zl
	goto hR
hO:
	zo = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	iG = zo
	goto hP
hC:
	zs = Fn2534(m, iJ, iH)
	a = m.M
	bY = zs
	goto hD
bg:
	d5 = oA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto c4
hE:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto in
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto bg
	}
in:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto c6
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto c6
	}
	iM = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
io:
	d5 = base.I64_extend_i32_u(iM) | -2212217395085312
	goto c4
hF:
	oD = 9221120237041090560
	goto hG
c6:
	zt = 0
	iK = Fn2512(m, zt, 4)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, _consts[57]))
	e0 = iK + zu
	oE = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = oE
	*(*int32)(unsafe.Add(a, uint32(e0))) = base.F64_lt(ag, float64(0))
	if uint64(oE) < 4294967296 {
		goto ip
	}
	iL = 2
iq:
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = iL
	iM = iK
	goto io
ip:
	iL = 1
	goto iq
hH:
	oF = -2243003720663040
	goto hI
bh:
	d6 = oG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto c5
hJ:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto ir
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto bh
	}
ir:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto c7
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto c7
	}
	iQ = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
is:
	d6 = base.I64_extend_i32_u(iQ) | -2212217395085312
	goto c5
hK:
	oJ = 9221120237041090560
	goto hL
c7:
	zx = 0
	iO = Fn2512(m, zx, 4)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, _consts[57]))
	e1 = iO + zy
	oK = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(e1))) = base.F64_lt(ah, float64(0))
	if uint64(oK) < 4294967296 {
		goto it
	}
	iP = 2
iu:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = iP
	iQ = iO
	goto is
it:
	iP = 1
	goto iu
hM:
	oL = -2243003720663040
	goto hN
hx:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	iT = base.I32_wrap_i64(oT)
	if iT&-129 != 67 {
		goto iv
	}
	if iS&-129 == 67 {
		Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
		*(*int64)(unsafe.Add(a, uint32(au)+24)) = Qx
		Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
		*(*int64)(unsafe.Add(a, uint32(au)+16)) = Qy
		Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
		*(*int64)(unsafe.Add(a, uint32(au))) = Qz
		QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = QA
		zF = Fn2625(m, au+16, au)
		a = m.M
		b8 = zF
		goto bf
	}
iv:
	if iT != iS {
		b8 = 0
		goto bf
	}
	api = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	apj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	b8 = base.B2i32(base.I32_trunc_sat_f64_u(api) == base.I32_trunc_sat_f64_u(apj))
	goto bf
hy:
	tK = float64(0)
	goto hz
U:
	if f == 6 {
		goto iw
	}
	zJ = 0
	iY = Fn2512(m, zJ, 6)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, _consts[57]))
	iZ = iY + zK
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = yi + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(iY)
iw:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = aR
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = QK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = aR
	QL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = QW
	Fn869(m, b+12528, b+4304, l1, b+4288, b+4272, b+4256, b+4240, b+4224, b+4208, b+4192, b+4176)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	h = 6
	goto c
hp:
	iV = base.I32_wrap_i64(oW)
	iW = base.I32_wrap_i64(oX)
	if iW&-129 != 67 {
		goto ix
	}
	if iV&-129 == 67 {
		goto iy
	}
ix:
	if iW == iV {
		goto iz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4607182418800017408
	goto U
iy:
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = QI
	iX = Fn2625(m, b+4336, b+4320)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if iX != 0 {
		goto iA
	}
	tM = float64(1)
iB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tM
	if iX != 0 {
		h = f
		goto c
	}
	goto U
iz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	zI = base.B2i32(base.I32_trunc_sat_f64_u(eq) != base.I32_trunc_sat_f64_u(er))
	if base.I32_trunc_sat_f64_u(eq) != base.I32_trunc_sat_f64_u(er) {
		goto iC
	}
	tL = float64(0)
iD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = tL
	if base.I32_trunc_sat_f64_u(eq) != base.I32_trunc_sat_f64_u(er) {
		goto U
	}
	h = f
	goto c
iC:
	tL = float64(1)
	goto iD
iA:
	tM = float64(0)
	goto iB
hr:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	i1 = base.I32_wrap_i64(oY)
	if i1&-129 != 67 {
		goto iE
	}
	if i0&-129 == 67 {
		Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = Q2
		Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = Q3
		Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
		*(*int64)(unsafe.Add(a, uint32(av))) = Q4
		Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = Q5
		zN = Fn2625(m, av+16, av)
		a = m.M
		b9 = zN
		goto be
	}
iE:
	if i1 != i0 {
		b9 = 0
		goto be
	}
	apn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	apo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	b9 = base.B2i32(base.I32_trunc_sat_f64_u(apn) == base.I32_trunc_sat_f64_u(apo))
	goto be
hs:
	tN = float64(0)
	goto ht
fH:
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(i4))))
	z3 = 0
	z4 = *(*int32)(unsafe.Add(a, _consts[57]))
	z5 = *(*int32)(unsafe.Add(a, _consts[60]))
	z6 = *(*int32)(unsafe.Add(a, uint32(z4+z5+db*24)+8))
	i6 = 0
	e2 = z6 + 8
	e3 = ca
	dd = db
	e4 = z2
	goto fI
iF:
	Fn2532(m, 42, 67560)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	e5 = c + i6
	i7 = c + e3
	i8 = 0
	z8 = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = i8
	de = e2
	P = 0
	e6 = i8
iG:
	if dd != 65536 {
		goto iH
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if uint32(z9) <= uint32(aw) {
		goto bm
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if uint32(Aa) <= uint32(aw) {
		goto bm
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bs = *(*int64)(unsafe.Add(a, uint32(c+(e6+Ab))))
	if bs == 0 {
		goto bm
	}
	if 18444492273895866367 < uint64(bs) {
		goto iI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bs
bn:
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = RE
iJ:
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(i7)+6)))
	if dd == Ae {
		goto V
	}
	Af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Af != 7 {
		goto iK
	}
	Ag = *(*int32)(unsafe.Add(a, _consts[63]))
	if Ag == z7 {
		goto V
	}
iK:
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = RI
	Fn1554(m, b+11504, b+9008, b+8992)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	if 1 < uint64(pa+-1) {
		goto iL
	}
	tO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	tP = float64(0)
	if base.F64_gt(tO, tP)|base.F64_lt(tO, tP) == 1 {
		goto V
	}
	Q = P
n:
	jh = de + 12
	ji = aw + 1
	if e4 != ji {
		aw = ji
		de = jh
		P = Q
		e6 = e6 + 8
		goto iG
	}
	jj = jh
	pl = Q
	goto fK
bm:
	o9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = o9
	goto bn
iH:
	e7 = c + de
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(e7+8))))
	if Ac&4 == 0 {
		Q = P
		goto n
	}
	o8 = int64(*(*uint8)(unsafe.Add(a, uint32(e7+9))))
	if o8 == 5 {
		Q = P
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = o8
	Ad = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Ad)
	goto iJ
iI:
	if bs&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bs)), float64(2.251799813685248e+15))
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bs))
	goto bn
V:
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = RM
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e8 == 72 {
		goto iM
	}
	if e8 != 7 {
		goto iN
	}
	aps = *(*float64)(unsafe.Add(a, uint32(l4)))
	if e3 != base.I32_trunc_sat_f64_u(aps) {
		goto s
	}
	Aj = int32(*(*uint16)(unsafe.Add(a, uint32(i7)+6)))
	if dd != Aj {
		goto s
	}
	e9 = c + de
	Ak = *(*int32)(unsafe.Add(a, uint32(e9+4)))
	apt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if Ak != base.I32_trunc_sat_f64_u(apt) {
		goto s
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(e9+9))))
	if Al != Am {
		goto s
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(e9+8))))
	if An&1 != 0 {
		goto s
	}
	RN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = RO
	Ao = m.G0
	u = Ao - 48
	m.G0 = u
	i9 = *(*int32)(unsafe.Add(a, _consts[57]))
	apu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	ja = i9 + base.I32_trunc_sat_f64_u(apu)
	Ap = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	fa = i9 + Ap
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(ja)+6)))
	if Aq != 0 {
		goto iO
	}
	jb = fa + aw*20
	tQ = *(*float64)(unsafe.Add(a, uint32(jb)+8))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(jb)+17)))
	if cu != 58 {
		goto iP
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cu
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = tQ
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = cu
	pb = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = pb
	*(*int64)(unsafe.Add(a, uint32(u))) = pb
	Fn2622(m, u+32, u)
	a = m.M
	RP = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = RQ
c8:
	m.G0 = u + 48
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = RT
iQ:
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Sr
	Fn2643(m, b+12528, b+8832, 67016, 1473200)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ha
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = Sv
	Fn1713(m, b+12528, b+8816, b+8800, b+8784)
	a = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d7
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d7
	if 1 < uint64(d7+-1) {
		goto iR
	}
	tR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	tS = float64(0)
	if base.F64_gt(tR, tS)|base.F64_lt(tR, tS) == 1 {
		goto c9
	}
bo:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hc
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Sy
	if 1 < uint64(hc+-1) {
		goto iS
	}
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	tV = float64(0)
	if base.F64_gt(tU, tV)|base.F64_lt(tU, tV) == 1 {
		goto da
	}
bp:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(ph+-1) {
		goto iT
	}
	tY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	tZ = float64(0)
	if base.F64_gt(tY, tZ)|base.F64_lt(tY, tZ) == 1 {
		goto db
	}
	Q = P
	goto n
iL:
	if pa == 0 {
		Q = P
		goto n
	}
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = RK
	Ai = Fn2518(m, b+8976)
	a = m.M
	if Ai == 0 {
		Q = P
		goto n
	}
	goto V
W:
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Sl
	goto iQ
X:
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Se
	if base.I32_wrap_i64(pd) != 0 {
		goto iU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = base.F64_convert_i32_u(je)
	pe = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = pe
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = Sf
	Fn1614(m, b+12528, b+8928, a3)
	a = m.M
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Sh
iU:
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Sj
	goto W
bq:
	pc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pc
	goto X
s:
	R8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = Sb
	Fn1714(m, b+12528, b+8896, b+8880)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Sd
	goto W
iN:
	if e8&-129 != 67 {
		goto s
	}
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if R1 != 1 {
		goto s
	}
	R2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = R5
	Fn1117(m, b+12528, b+8864, b+8848)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = R7
	goto W
iM:
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if RU != 1 {
		goto s
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.F64_gt(cK, float64(-1)) == 0 {
		goto dc
	}
	if base.F64_lt(cK, float64(4.294967296e+09)) == 0 {
		goto dc
	}
	a3 = base.I32_trunc_sat_f64_u(cK)
iV:
	if 2147483646 < uint32(a3) {
		goto dd
	}
	if base.F64_ne(cK, base.F64_convert_i32_u(a3)) != 0 {
		goto dd
	}
	apw = *(*float64)(unsafe.Add(a, uint32(l4)))
	je = base.I32_trunc_sat_f64_u(apw)
	fb = c + je
	Ar = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(Ar) <= uint32(a3) {
		goto bq
	}
	As = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if uint32(As) <= uint32(a3) {
		goto bq
	}
	At = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(c+At+a3<<3)))
	if bt == 0 {
		goto bq
	}
	if 18444492273895866367 < uint64(bt) {
		goto iW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bt
	goto X
iO:
	jc = aw << 3
	RR = int64(*(*uint8)(unsafe.Add(a, uint32(fa+aw+jc&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = RR
	apv = *(*float64)(unsafe.Add(a, uint32(fa+jc+aw&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apv
	goto c8
iP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tQ
	goto c8
dc:
	if base.F64_gt(cK, float64(0)) != 0 {
		goto iX
	}
	jd = 0
iY:
	a3 = jd
	goto iV
iX:
	jd = -1
	goto iY
dd:
	RV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = RY
	Fn1714(m, b+12528, b+8960, b+8944)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = R0
	goto W
iW:
	if bt&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bt)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bt))
	goto X
c9:
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(pg == 0) == 0 {
		goto iZ
	}
	tT = float64(0)
i0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tT
	goto bo
iR:
	if d7 == 0 {
		goto bo
	}
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = Sx
	AA = Fn2518(m, b+8768)
	a = m.M
	if AA == 0 {
		goto bo
	}
	goto c9
iZ:
	apx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	tT = base.F64_convert_i32_u(base.B2i32(pg != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apx) != 0))
	goto i0
da:
	SB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = SE
	Fn2643(m, b+12528, b+8736, 67016, 1473272)
	a = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = hd
	SF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = SI
	Fn1713(m, b+12528, b+8720, b+8704, b+8688)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hf
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = SJ
	if 1 < uint64(hf+-1) {
		goto i1
	}
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	tX = float64(0)
	fc = base.F64_gt(tW, tX) | base.F64_lt(tW, tX) ^ 1
de:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(fc)
	goto bp
iS:
	if hc == 0 {
		goto bp
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = SA
	AB = Fn2518(m, b+8752)
	a = m.M
	if AB == 0 {
		goto bp
	}
	goto da
i1:
	if base.B2i32(hf == 0) != 0 {
		fc = 1
		goto de
	}
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = SL
	AE = Fn2518(m, b+8672)
	a = m.M
	fc = base.B2i32(AE == 0)
	goto de
db:
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = SP
	AG = Fn2624(m, b+8640, 94352, 8)
	a = m.M
	if AG == 0 {
		goto i2
	}
	AH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if AH == 0 {
		goto iF
	}
	pi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = pi
	pj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = pj
	SQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	SR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = SR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = SQ
	Fn1562(m, b+12528, b+8624, 94352, b+8608, 1214072, 1)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ST
	Q = P
	goto n
iT:
	if ph == 0 {
		Q = P
		goto n
	}
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = SN
	AF = Fn2518(m, b+8656)
	a = m.M
	if AF == 0 {
		Q = P
		goto n
	}
	goto db
i2:
	if P == 6 {
		goto i3
	}
	AJ = 0
	jf = Fn2512(m, AJ, 6)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, _consts[57]))
	jg = jf + AK
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jg))) = z8 + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(jf)
i3:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = U
	pk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = U
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = SV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = U
	SW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = S1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = U
	S2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = S5
	Fn869(m, b+12528, b+8592, l1, b+8576, b+8560, b+8544, b+8528, b+8512, b+8496, b+8480, b+8464)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	Q = 6
	goto n
fL:
	AU = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	AV = 0
	AW = *(*int32)(unsafe.Add(a, _consts[57]))
	AX = *(*int32)(unsafe.Add(a, _consts[60]))
	AY = *(*int32)(unsafe.Add(a, uint32(AW+AX+df*24)+8))
	jl = AY + 8
	fd = cb
	fe = AU
	dh = df
	goto fM
i4:
	Fn2532(m, 42, 67560)
	a = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	po = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = po
	goto aZ
fO:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+-1))))
	if A5&4 == 0 {
		V = R
		goto m
	}
	pn = int64(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if pn == 5 {
		V = R
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pn
	A6 = *(*int32)(unsafe.Add(a, uint32(ax+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(A6)
	goto fQ
fP:
	if bu&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto aZ
N:
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Tm
	fh = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fh == 72 {
		goto i5
	}
	if fh != 7 {
		goto i6
	}
	apB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fd != base.I32_trunc_sat_f64_u(apB) {
		goto t
	}
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(jn)+6)))
	if dh != Bc {
		goto t
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(ax+-5)))
	apC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if Bd != base.I32_trunc_sat_f64_u(apC) {
		goto t
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if Be != Bf {
		goto t
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(ax+-1))))
	if Bg&1 != 0 {
		goto t
	}
	Tn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = To
	Bh = m.G0
	v = Bh - 48
	m.G0 = v
	jo = *(*int32)(unsafe.Add(a, _consts[57]))
	apD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	jp = jo + base.I32_trunc_sat_f64_u(apD)
	Bi = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	fi = jo + Bi
	Bj = int32(*(*uint16)(unsafe.Add(a, uint32(jp)+6)))
	if Bj != 0 {
		goto i7
	}
	jq = fi + ay*20
	t2 = *(*float64)(unsafe.Add(a, uint32(jq)+8))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(jq)+17)))
	if cv != 58 {
		goto i8
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cv
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = t2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = cv
	pq = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = pq
	*(*int64)(unsafe.Add(a, uint32(v))) = pq
	Fn2622(m, v+32, v)
	a = m.M
	Tp = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Tq
df:
	m.G0 = v + 48
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Tt
i9:
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = TX
	ju = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ju != 72 {
		goto ja
	}
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if TY != 1 {
		goto br
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_gt(cM, float64(-1)) == 0 {
		goto dg
	}
	if base.F64_lt(cM, float64(4.294967296e+09)) == 0 {
		goto dg
	}
	a5 = base.I32_trunc_sat_f64_u(cM)
jb:
	if 2147483646 < uint32(a5) {
		goto dh
	}
	if base.F64_ne(cM, base.F64_convert_i32_u(a5)) != 0 {
		goto dh
	}
	apG = *(*float64)(unsafe.Add(a, uint32(l4)))
	jw = base.I32_trunc_sat_f64_u(apG)
	fk = c + jw
	Br = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(Br) <= uint32(a5) {
		goto bs
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if uint32(Bs) <= uint32(a5) {
		goto bs
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(c+Bt+a5<<3)))
	if bw == 0 {
		goto bs
	}
	if 18444492273895866367 < uint64(bw) {
		goto jc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bw
bt:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pv
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ui
	if base.I32_wrap_i64(pv) != 0 {
		goto jd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = base.F64_convert_i32_u(jw)
	pw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = pw
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = Uj
	Fn1614(m, b+12528, b+8144, a5)
	a = m.M
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ul
jd:
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Un
bu:
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = Ut
	Fn2643(m, b+12528, b+8128, 67016, 1473344)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = hg
	Uu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = Ux
	Fn1713(m, b+12528, b+8112, b+8096, b+8080)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d8
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d8
	if 1 < uint64(d8+-1) {
		goto je
	}
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	t4 = float64(0)
	if base.F64_gt(t3, t4)|base.F64_lt(t3, t4) == 1 {
		goto di
	}
bv:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hi
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = UE
	if 1 < uint64(hi+-1) {
		goto jf
	}
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	t8 = float64(0)
	if base.F64_gt(t7, t8)|base.F64_lt(t7, t8) == 1 {
		goto dj
	}
bw:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if 1 < uint64(pC+-1) {
		goto jg
	}
	ub = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	uc = float64(0)
	if base.F64_gt(ub, uc)|base.F64_lt(ub, uc) == 1 {
		goto dk
	}
	V = R
	goto m
fS:
	if pp == 0 {
		V = R
		goto m
	}
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = Tk
	Bb = Fn2518(m, b+8384)
	a = m.M
	if Bb == 0 {
		V = R
		goto m
	}
	goto N
Y:
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = TV
	goto i9
Z:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ps
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TO
	if base.I32_wrap_i64(ps) != 0 {
		goto jh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = base.F64_convert_i32_u(jt)
	pt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = pt
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = TP
	Fn1614(m, b+12528, b+8336, a4)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TR
jh:
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TT
	goto Y
bx:
	pr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pr
	goto Z
t:
	TI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = TL
	Fn1714(m, b+12528, b+8304, b+8288)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TN
	goto Y
i6:
	if fh&-129 != 67 {
		goto t
	}
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if TB != 1 {
		goto t
	}
	TC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = TF
	Fn1117(m, b+12528, b+8272, b+8256)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TH
	goto Y
i5:
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if Tu != 1 {
		goto t
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_gt(cL, float64(-1)) == 0 {
		goto dl
	}
	if base.F64_lt(cL, float64(4.294967296e+09)) == 0 {
		goto dl
	}
	a4 = base.I32_trunc_sat_f64_u(cL)
ji:
	if 2147483646 < uint32(a4) {
		goto dm
	}
	if base.F64_ne(cL, base.F64_convert_i32_u(a4)) != 0 {
		goto dm
	}
	apF = *(*float64)(unsafe.Add(a, uint32(l5)))
	jt = base.I32_trunc_sat_f64_u(apF)
	fj = c + jt
	Bk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(Bk) <= uint32(a4) {
		goto bx
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if uint32(Bl) <= uint32(a4) {
		goto bx
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(c+Bm+a4<<3)))
	if bv == 0 {
		goto bx
	}
	if 18444492273895866367 < uint64(bv) {
		goto jj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bv
	goto Z
i7:
	jr = ay << 3
	Tr = int64(*(*uint8)(unsafe.Add(a, uint32(fi+ay+jr&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Tr
	apE = *(*float64)(unsafe.Add(a, uint32(fi+jr+ay&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apE
	goto df
i8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t2
	goto df
dl:
	if base.F64_gt(cL, float64(0)) != 0 {
		goto jk
	}
	js = 0
jl:
	a4 = js
	goto ji
jk:
	js = -1
	goto jl
dm:
	Tv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Ty
	Fn1714(m, b+12528, b+8368, b+8352)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TA
	goto Y
jj:
	if bv&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bv))
	goto Z
bs:
	pu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pu
	goto bt
br:
	Uc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = Uf
	Fn1714(m, b+12528, b+8208, b+8192)
	a = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Uh
	goto bu
ja:
	if ju&-129 != 67 {
		goto br
	}
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if T5 != 1 {
		goto br
	}
	T6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = T9
	Fn1117(m, b+12528, b+8240, b+8224)
	a = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ub
	goto bu
dg:
	if base.F64_gt(cM, float64(0)) != 0 {
		goto jm
	}
	jv = 0
jn:
	a5 = jv
	goto jb
jm:
	jv = -1
	goto jn
dh:
	TZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = T2
	Fn1714(m, b+12528, b+8176, b+8160)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = T4
	goto bu
jc:
	if bw&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bw))
	goto bt
di:
	t5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	t6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if pz != 1 {
		goto jo
	}
	di = base.B2i32(py != 1) | base.F64_ne(t5, t6)
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(di)
	goto bv
je:
	if d8 == 0 {
		goto bv
	}
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Uz
	BA = Fn2518(m, b+8064)
	a = m.M
	if BA == 0 {
		goto bv
	}
	goto di
jo:
	jx = base.I32_wrap_i64(py)
	jy = base.I32_wrap_i64(pz)
	if jy&-129 != 67 {
		goto jp
	}
	if jx&-129 == 67 {
		UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = UA
		UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = UB
		UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = UC
		UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = UD
		BB = Fn2625(m, b+8048, b+8032)
		a = m.M
		di = base.B2i32(BB == 0)
		goto by
	}
jp:
	if jy != jx {
		di = 1
		goto by
	}
	di = base.B2i32(base.I32_trunc_sat_f64_u(t5) != base.I32_trunc_sat_f64_u(t6))
	goto by
dj:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(pA == 0) == 0 {
		goto jq
	}
	es = float64(0)
jr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = es
	t9 = float64(0)
	if base.F64_gt(es, t9)|base.F64_lt(es, t9) != 0 {
		goto js
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(pB == 0) == 0 {
		goto jt
	}
	ua = float64(0)
ju:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ua
js:
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = UI
	goto bw
jf:
	if hi == 0 {
		goto bw
	}
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = UG
	BC = Fn2518(m, b+8016)
	a = m.M
	if BC == 0 {
		goto bw
	}
	goto dj
jq:
	apH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	es = base.F64_convert_i32_u(base.B2i32(pA != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apH) != 0))
	goto jr
jt:
	apI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ua = base.F64_convert_i32_u(base.B2i32(pB != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apI) != 0))
	goto ju
dk:
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = UM
	BE = Fn2624(m, b+7984, 94352, 8)
	a = m.M
	if BE == 0 {
		goto jv
	}
	ud = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	ue = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if pE != 1 {
		goto jw
	}
	if pD != 1 {
		goto J
	}
	if base.F64_ne(ud, ue) != 0 {
		goto J
	}
bz:
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = UR
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hj
	US = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = UT
	if 1 < uint64(hj+-1) {
		goto jx
	}
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ug = float64(0)
	if base.F64_gt(uf, ug)|base.F64_lt(uf, ug) == 1 {
		goto dn
	}
bA:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hk
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = U4
	if 1 < uint64(hk+-1) {
		goto jy
	}
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	ui = float64(0)
	if base.F64_gt(uh, ui)|base.F64_lt(uh, ui) == 1 {
		goto do
	}
bB:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if BQ == 0 {
		goto i4
	}
	U7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Va
	Fn1562(m, b+12528, b+7872, 94352, b+7856, 1214144, 1)
	a = m.M
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	V = R
	goto m
jg:
	if pC == 0 {
		V = R
		goto m
	}
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = UK
	BD = Fn2518(m, b+8000)
	a = m.M
	if BD == 0 {
		V = R
		goto m
	}
	goto dk
jv:
	if R == 6 {
		goto jz
	}
	BS = 0
	jF = Fn2512(m, BS, 6)
	a = m.M
	BT = *(*int32)(unsafe.Add(a, _consts[57]))
	jG = jF + BT
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jG))) = A1 + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(jF)
jz:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = aS
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Vc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = aS
	Vd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = Vg
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = Vo
	Fn869(m, b+12528, b+7840, l1, b+7824, b+7808, b+7792, b+7776, b+7760, b+7744, b+7728, b+7712)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	V = 6
	goto m
J:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(l1)
	BG = 2
	*(*uint8)(unsafe.Add(a, uint32(jm)+912)) = uint8(BG)
	*(*int64)(unsafe.Add(a, uint32(jm)+904)) = 4607182418800017408
	goto bz
jw:
	jz = base.I32_wrap_i64(pD)
	jA = base.I32_wrap_i64(pE)
	if jA&-129 != 67 {
		goto jA
	}
	if jz&-129 == 67 {
		goto jB
	}
jA:
	if jA != jz {
		goto J
	}
	if base.I32_trunc_sat_f64_u(ud) != base.I32_trunc_sat_f64_u(ue) {
		goto J
	}
	goto bz
jB:
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = UQ
	BF = Fn2625(m, b+7968, b+7952)
	a = m.M
	if BF != 0 {
		goto bz
	}
	goto J
dn:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if jB != 33 {
		goto jC
	}
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = UX
	BI = 0
	BJ = m.G0
	g = BJ - 48
	m.G0 = g
	jC = *(*int32)(unsafe.Add(a, _consts[57]))
	apJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	fl = jC + base.I32_trunc_sat_f64_u(apJ)
	BK = *(*int32)(unsafe.Add(a, uint32(fl)))
	if BK == BI {
		goto jD
	}
	BL = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if BL != 0 {
		goto jE
	}
jD:
	pF = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = pF
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = pF
aa:
	pH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = pH
	UY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = UY
	jD = base.I32_wrap_i64(pH)
	if jD == 33 {
		goto jF
	}
	if jD != 6 {
		goto jG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = 4665034322607079424
dp:
	m.G0 = g + 48
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = U2
	BN = Fn2624(m, b+7904, 7560, 8)
	a = m.M
	jE = base.B2i32(BN == 0)
jH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(jE)
	pI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pI
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = U3
	goto bA
jx:
	if hj == 0 {
		goto bA
	}
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = UV
	BH = Fn2518(m, b+7936)
	a = m.M
	if BH == 0 {
		goto bA
	}
	goto dn
jC:
	jE = base.B2i32(jB != 6)
	goto jH
jE:
	BM = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	bx = *(*int64)(unsafe.Add(a, uint32(jC+BM)))
	if bx == 0 {
		pG = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = pG
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = pG
		goto aa
	}
	if !(18444492273895866367 < uint64(bx)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bx
		goto aa
	}
	if bx&4398046511104 != 0 {
		Fn2513(m, g+32, bx)
		a = m.M
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(bx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bx))
	goto aa
jG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = 4665051914793123840
	goto dp
jF:
	UZ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U0
	Fn1314(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	apK = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(apK))
	goto dp
do:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	BP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if BP != 5 {
		goto jI
	}
	uj = float64(0)
jJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uj
	goto bB
jy:
	if hk == 0 {
		goto bB
	}
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = U6
	BO = Fn2518(m, b+7888)
	a = m.M
	if BO == 0 {
		goto bB
	}
	goto do
jI:
	uj = float64(1)
	goto jJ
ft:
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
	B7 = 0
	B8 = *(*int32)(unsafe.Add(a, _consts[57]))
	B9 = *(*int32)(unsafe.Add(a, _consts[60]))
	Ca = *(*int32)(unsafe.Add(a, uint32(B8+B9+dj*24)+8))
	jL = 0
	fm = Ca + 8
	fn = cc
	dl = dj
	fo = B6
	goto fu
fv:
	fp = c + jL
	jM = c + fn
	jN = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[64]))
	az = jN
	dm = fm
	J = 0
	fq = jN
jK:
	if dl != 65536 {
		goto jL
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(Cd) <= uint32(az) {
		goto bC
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if uint32(Ce) <= uint32(az) {
		goto bC
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	by = *(*int64)(unsafe.Add(a, uint32(c+(fq+Cf))))
	if by == 0 {
		goto bC
	}
	if 18444492273895866367 < uint64(by) {
		goto jM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = by
bD:
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Vz
jN:
	Ci = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+6)))
	if dl == Ci {
		goto ab
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Cj != 7 {
		goto jO
	}
	Ck = *(*int32)(unsafe.Add(a, _consts[63]))
	if Ck == Cb {
		goto ab
	}
jO:
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = VD
	Fn1554(m, b+11872, b+10640, b+10624)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	if 1 < uint64(pQ+-1) {
		goto jP
	}
	uk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	ul = float64(0)
	if base.F64_gt(uk, ul)|base.F64_lt(uk, ul) == 1 {
		goto ab
	}
	K = J
l:
	jW = dm + 12
	jX = az + 1
	if fo != jX {
		az = jX
		dm = jW
		J = K
		fq = fq + 8
		goto jK
	}
	jY = jW
	p1 = K
	goto fw
bC:
	pP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pP
	goto bD
jL:
	fr = c + dm
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(fr+8))))
	if Cg&4 == 0 {
		K = J
		goto l
	}
	pO = int64(*(*uint8)(unsafe.Add(a, uint32(fr+9))))
	if pO == 5 {
		K = J
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pO
	Ch = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Ch)
	goto jN
jM:
	if by&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(by)), float64(2.251799813685248e+15))
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(by)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(by))
	goto bD
ab:
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = VH
	fs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fs == 72 {
		goto jQ
	}
	if fs != 7 {
		goto jR
	}
	apN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fn != base.I32_trunc_sat_f64_u(apN) {
		goto u
	}
	Cn = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+6)))
	if dl != Cn {
		goto u
	}
	ft = c + dm
	Co = *(*int32)(unsafe.Add(a, uint32(ft+4)))
	apO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if Co != base.I32_trunc_sat_f64_u(apO) {
		goto u
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(ft+9))))
	if Cp != Cq {
		goto u
	}
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(ft+8))))
	if Cr&1 != 0 {
		goto u
	}
	VI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = VJ
	Cs = m.G0
	w = Cs - 48
	m.G0 = w
	jO = *(*int32)(unsafe.Add(a, _consts[57]))
	apP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	jP = jO + base.I32_trunc_sat_f64_u(apP)
	Ct = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	fu = jO + Ct
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(jP)+6)))
	if Cu != 0 {
		goto jS
	}
	jQ = fu + az*20
	um = *(*float64)(unsafe.Add(a, uint32(jQ)+8))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(jQ)+17)))
	if cw != 58 {
		goto jT
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cw
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = um
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = cw
	pR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = pR
	*(*int64)(unsafe.Add(a, uint32(w))) = pR
	Fn2622(m, w+32, w)
	a = m.M
	VK = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = VL
dq:
	m.G0 = w + 48
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = VO
jU:
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Wm
	Fn2643(m, b+12528, b+10464, 67016, 1472984)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = hl
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = Wq
	Fn1713(m, b+12528, b+10448, b+10432, b+10416)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d9
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d9
	if 1 < uint64(d9+-1) {
		goto jV
	}
	un = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	uo = float64(0)
	if base.F64_gt(un, uo)|base.F64_lt(un, uo) == 1 {
		goto dr
	}
bE:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hn
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Wt
	if 1 < uint64(hn+-1) {
		goto jW
	}
	uq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ur = float64(0)
	if base.F64_gt(uq, ur)|base.F64_lt(uq, ur) == 1 {
		goto ds
	}
bF:
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(pZ+-1) {
		goto jX
	}
	uu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	uv = float64(0)
	if base.F64_gt(uu, uv)|base.F64_lt(uu, uv) == 1 {
		goto dt
	}
	K = J
	goto l
jP:
	if pQ == 0 {
		K = J
		goto l
	}
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = VF
	Cm = Fn2518(m, b+10608)
	a = m.M
	if Cm == 0 {
		K = J
		goto l
	}
	goto ab
ac:
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Wg
	goto jU
ad:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pT
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V9
	if base.I32_wrap_i64(pT) != 0 {
		goto jY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = base.F64_convert_i32_u(jT)
	pU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = pU
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = Wa
	Fn1614(m, b+12528, b+10560, a6)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Wc
jY:
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = We
	goto ac
bG:
	pS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pS
	goto ad
u:
	V3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = V6
	Fn1714(m, b+12528, b+10528, b+10512)
	a = m.M
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	V7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V8
	goto ac
jR:
	if fs&-129 != 67 {
		goto u
	}
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if VW != 1 {
		goto u
	}
	VX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = V0
	Fn1117(m, b+12528, b+10496, b+10480)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V2
	goto ac
jQ:
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if VP != 1 {
		goto u
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_gt(cN, float64(-1)) == 0 {
		goto du
	}
	if base.F64_lt(cN, float64(4.294967296e+09)) == 0 {
		goto du
	}
	a6 = base.I32_trunc_sat_f64_u(cN)
jZ:
	if 2147483646 < uint32(a6) {
		goto dv
	}
	if base.F64_ne(cN, base.F64_convert_i32_u(a6)) != 0 {
		goto dv
	}
	apR = *(*float64)(unsafe.Add(a, uint32(l4)))
	jT = base.I32_trunc_sat_f64_u(apR)
	fv = c + jT
	Cv = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(Cv) <= uint32(a6) {
		goto bG
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if uint32(Cw) <= uint32(a6) {
		goto bG
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(c+Cx+a6<<3)))
	if bz == 0 {
		goto bG
	}
	if 18444492273895866367 < uint64(bz) {
		goto j0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bz
	goto ad
jS:
	jR = az << 3
	VM = int64(*(*uint8)(unsafe.Add(a, uint32(fu+az+jR&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = VM
	apQ = *(*float64)(unsafe.Add(a, uint32(fu+jR+az&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apQ
	goto dq
jT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = um
	goto dq
du:
	if base.F64_gt(cN, float64(0)) != 0 {
		goto j1
	}
	jS = 0
j2:
	a6 = jS
	goto jZ
j1:
	jS = -1
	goto j2
dv:
	VQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = VT
	Fn1714(m, b+12528, b+10592, b+10576)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = VV
	goto ac
j0:
	if bz&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto ad
dr:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.B2i32(pW == 0) == 0 {
		goto j3
	}
	up = float64(0)
j4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = up
	goto bE
jV:
	if d9 == 0 {
		goto bE
	}
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = Ws
	CE = Fn2518(m, b+10400)
	a = m.M
	if CE == 0 {
		goto bE
	}
	goto dr
j3:
	apS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	up = base.F64_convert_i32_u(base.B2i32(pW != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apS) != 0))
	goto j4
ds:
	Ww = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = Wz
	Fn2643(m, b+13024, b+10368, 67016, 1473056)
	a = m.M
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = pX
	WA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	WB = *(*int64)(unsafe.Add(a, uint32(l5)))
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = WD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = WB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = WA
	Fn1713(m, b+12528, b+10352, b+10336, b+10320)
	a = m.M
	CH = m.ExcPending
	if CH != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ho
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = WE
	if 1 < uint64(ho+-1) {
		goto j5
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ut = float64(0)
	fw = base.F64_gt(us, ut) | base.F64_lt(us, ut) ^ 1
dw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(fw)
	goto bF
jW:
	if hn == 0 {
		goto bF
	}
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = Wv
	CF = Fn2518(m, b+10384)
	a = m.M
	if CF == 0 {
		goto bF
	}
	goto ds
j5:
	if base.B2i32(ho == 0) != 0 {
		fw = 1
		goto dw
	}
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = WG
	CI = Fn2518(m, b+10304)
	a = m.M
	fw = base.B2i32(CI == 0)
	goto dw
dt:
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = WJ
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = WK
	CK = Fn2624(m, b+10272, 4392, 5)
	a = m.M
	if CK != 0 {
		K = J
		goto l
	}
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = WL
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = WM
	CL = Fn2624(m, b+10256, 69488, 8)
	a = m.M
	if CL != 0 {
		K = J
		goto l
	}
	if J == 6 {
		goto j6
	}
	CM = 0
	jU = Fn2512(m, CM, 6)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, _consts[57]))
	jV = jU + CN
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jV))) = Cc + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(jU)
j6:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = W
	p0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = W
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = WO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = W
	WP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = WR
	WS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = WU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = W
	WV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = WY
	Fn869(m, b+12528, b+10240, l1, b+10224, b+10208, b+10192, b+10176, b+10160, b+10144, b+10128, b+10112)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	K = 6
	goto l
jX:
	if pZ == 0 {
		K = J
		goto l
	}
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = WH
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = WI
	CJ = Fn2518(m, b+10288)
	a = m.M
	if CJ == 0 {
		K = J
		goto l
	}
	goto dt
fx:
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(jZ))))
	CY = 0
	CZ = *(*int32)(unsafe.Add(a, _consts[57]))
	C0 = *(*int32)(unsafe.Add(a, _consts[60]))
	C1 = *(*int32)(unsafe.Add(a, uint32(CZ+C0+dn*24)+8))
	j0 = C1 + 8
	fx = cd
	fy = CX
	dp = dn
	goto fy
aU:
	p4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = p4
	goto aV
fB:
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
	if C8&4 == 0 {
		k = j
		goto d
	}
	p3 = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if p3 == 5 {
		k = j
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = p3
	C9 = *(*int32)(unsafe.Add(a, uint32(aA+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(C9)
	goto fD
fC:
	if bA&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto aV
M:
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Xf
	fB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fB == 72 {
		goto j7
	}
	if fB != 7 {
		goto j8
	}
	apW = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fx != base.I32_trunc_sat_f64_u(apW) {
		goto v
	}
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(j1)+6)))
	if dp != Df {
		goto v
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(aA+-5)))
	apX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if Dg != base.I32_trunc_sat_f64_u(apX) {
		goto v
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if Dh != Di {
		goto v
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
	if Dj&1 != 0 {
		goto v
	}
	Xg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = Xh
	Dk = m.G0
	x = Dk - 48
	m.G0 = x
	j2 = *(*int32)(unsafe.Add(a, _consts[57]))
	apY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	j3 = j2 + base.I32_trunc_sat_f64_u(apY)
	Dl = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	fC = j2 + Dl
	Dm = int32(*(*uint16)(unsafe.Add(a, uint32(j3)+6)))
	if Dm != 0 {
		goto j9
	}
	j4 = fC + aB*20
	uz = *(*float64)(unsafe.Add(a, uint32(j4)+8))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(j4)+17)))
	if cx != 58 {
		goto ka
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cx
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = uz
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = cx
	p6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = p6
	*(*int64)(unsafe.Add(a, uint32(x))) = p6
	Fn2622(m, x+32, x)
	a = m.M
	Xi = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Xj
dx:
	m.G0 = x + 48
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Xl
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Xm
kb:
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = XQ
	j8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j8 != 72 {
		goto kc
	}
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if XR != 1 {
		goto bH
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_gt(cP, float64(-1)) == 0 {
		goto dy
	}
	if base.F64_lt(cP, float64(4.294967296e+09)) == 0 {
		goto dy
	}
	a8 = base.I32_trunc_sat_f64_u(cP)
kd:
	if 2147483646 < uint32(a8) {
		goto dz
	}
	if base.F64_ne(cP, base.F64_convert_i32_u(a8)) != 0 {
		goto dz
	}
	ap1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ka = base.I32_trunc_sat_f64_u(ap1)
	fE = c + ka
	Du = *(*int32)(unsafe.Add(a, uint32(fE)))
	if uint32(Du) <= uint32(a8) {
		goto bI
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	if uint32(Dv) <= uint32(a8) {
		goto bI
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	bC = *(*int64)(unsafe.Add(a, uint32(c+Dw+a8<<3)))
	if bC == 0 {
		goto bI
	}
	if 18444492273895866367 < uint64(bC) {
		goto ke
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bC
bJ:
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qb
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Yb
	if base.I32_wrap_i64(qb) != 0 {
		goto kf
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = base.F64_convert_i32_u(ka)
	qc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = qc
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = Yc
	Fn1614(m, b+12528, b+9792, a8)
	a = m.M
	DA = m.ExcPending
	if DA != 0 {
		goto a
	}
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Yd
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ye
kf:
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Yg
bK:
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Yi
	Yj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Yk
	Yl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = Ym
	Fn2643(m, b+12528, b+9776, 67016, 1473128)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = hp
	Yn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = Yq
	Fn1713(m, b+12528, b+9760, b+9744, b+9728)
	a = m.M
	DC = m.ExcPending
	if DC != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ea
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ea
	if 1 < uint64(ea+-1) {
		goto kg
	}
	uA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uB = float64(0)
	if base.F64_gt(uA, uB)|base.F64_lt(uA, uB) == 1 {
		goto dA
	}
bL:
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(qg+-1) {
		goto kh
	}
	uE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	uF = float64(0)
	if base.F64_gt(uE, uF)|base.F64_lt(uE, uF) == 1 {
		goto dB
	}
	k = j
	goto d
fF:
	if p5 == 0 {
		k = j
		goto d
	}
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = Xd
	De = Fn2518(m, b+10032)
	a = m.M
	if De == 0 {
		k = j
		goto d
	}
	goto M
ae:
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = XO
	goto kb
af:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p8
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = XH
	if base.I32_wrap_i64(p8) != 0 {
		goto ki
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = base.F64_convert_i32_u(j7)
	p9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = p9
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = XI
	Fn1614(m, b+12528, b+9984, a7)
	a = m.M
	Dt = m.ExcPending
	if Dt != 0 {
		goto a
	}
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = XK
ki:
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = XM
	goto ae
bM:
	p7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = p7
	goto af
v:
	XB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = XC
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = XD
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = XE
	Fn1714(m, b+12528, b+9952, b+9936)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = XG
	goto ae
j8:
	if fB&-129 != 67 {
		goto v
	}
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Xu != 1 {
		goto v
	}
	Xv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = Xy
	Fn1117(m, b+12528, b+9920, b+9904)
	a = m.M
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = XA
	goto ae
j7:
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Xn != 1 {
		goto v
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_gt(cO, float64(-1)) == 0 {
		goto dC
	}
	if base.F64_lt(cO, float64(4.294967296e+09)) == 0 {
		goto dC
	}
	a7 = base.I32_trunc_sat_f64_u(cO)
kj:
	if 2147483646 < uint32(a7) {
		goto dD
	}
	if base.F64_ne(cO, base.F64_convert_i32_u(a7)) != 0 {
		goto dD
	}
	ap0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	j7 = base.I32_trunc_sat_f64_u(ap0)
	fD = c + j7
	Dn = *(*int32)(unsafe.Add(a, uint32(fD)))
	if uint32(Dn) <= uint32(a7) {
		goto bM
	}
	Do = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if uint32(Do) <= uint32(a7) {
		goto bM
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	bB = *(*int64)(unsafe.Add(a, uint32(c+Dp+a7<<3)))
	if bB == 0 {
		goto bM
	}
	if 18444492273895866367 < uint64(bB) {
		goto kk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bB
	goto af
j9:
	j5 = aB << 3
	Xk = int64(*(*uint8)(unsafe.Add(a, uint32(fC+aB+j5&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Xk
	apZ = *(*float64)(unsafe.Add(a, uint32(fC+j5+aB&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apZ
	goto dx
ka:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uz
	goto dx
dC:
	if base.F64_gt(cO, float64(0)) != 0 {
		goto kl
	}
	j6 = 0
km:
	a7 = j6
	goto kj
kl:
	j6 = -1
	goto km
dD:
	Xo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = Xr
	Fn1714(m, b+12528, b+10016, b+10000)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Xt
	goto ae
kk:
	if bB&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bB)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bB))
	goto af
bI:
	qa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qa
	goto bJ
bH:
	X5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = X8
	Fn1714(m, b+12528, b+9856, b+9840)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ya
	goto bK
kc:
	if j8&-129 != 67 {
		goto bH
	}
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if XY != 1 {
		goto bH
	}
	XZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = X2
	Fn1117(m, b+12528, b+9888, b+9872)
	a = m.M
	Dy = m.ExcPending
	if Dy != 0 {
		goto a
	}
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = X4
	goto bK
dy:
	if base.F64_gt(cP, float64(0)) != 0 {
		goto kn
	}
	j9 = 0
ko:
	a8 = j9
	goto kd
kn:
	j9 = -1
	goto ko
dz:
	XS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = XV
	Fn1714(m, b+12528, b+9824, b+9808)
	a = m.M
	Dx = m.ExcPending
	if Dx != 0 {
		goto a
	}
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = XX
	goto bK
ke:
	if bC&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bC)), float64(2.251799813685248e+15))
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bC))
	goto bJ
dA:
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.B2i32(qe == 0) == 0 {
		goto kp
	}
	et = float64(0)
kq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = et
	uC = float64(0)
	if base.F64_gt(et, uC)|base.F64_lt(et, uC) != 0 {
		goto kr
	}
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.B2i32(qf == 0) == 0 {
		goto ks
	}
	uD = float64(0)
kt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uD
kr:
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Yu
	goto bL
kg:
	if ea == 0 {
		goto bL
	}
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = Ys
	DD = Fn2518(m, b+9712)
	a = m.M
	if DD == 0 {
		goto bL
	}
	goto dA
kp:
	ap2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	et = base.F64_convert_i32_u(base.B2i32(qe != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ap2) != 0))
	goto kq
ks:
	ap3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	uD = base.F64_convert_i32_u(base.B2i32(qf != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ap3) != 0))
	goto kt
dB:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ce|128 != 195 {
		goto o
	}
	ap4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ae = c + base.I32_trunc_sat_f64_u(ap4)
	DF = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch DF + -5 {
	case 0:
		goto ku
	default:
	case 3:
		goto kv
	case 7:
		goto kw
	case 18:
		goto kx
	}
o:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if qG != 1 {
		goto ky
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	kq = base.B2i32(qF != 1) | base.F64_ne(eu, ev)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(kq)
	if kq != 0 {
		goto ag
	}
	k = j
	goto d
kh:
	if qg == 0 {
		k = j
		goto d
	}
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = Yv
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = Yw
	DE = Fn2518(m, b+9696)
	a = m.M
	if DE == 0 {
		k = j
		goto d
	}
	goto dB
kx:
	if ce != 195 {
		goto kz
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ki = DV
kA:
	if ki != 100 {
		goto o
	}
	qp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = qp
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Y0
	qq = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = qp
	DX = Fn2625(m, b+9680, b+9664)
	a = m.M
	if DX == 0 {
		goto o
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if qr == 0 {
		k = j
		goto d
	}
	if qr != 7 {
		goto kB
	}
	aqd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(aqd) == 0 {
		k = j
		goto d
	}
kB:
	kj = 72
	kk = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk<<1)+uint32(_consts[370]))))
	fF = kk * 12
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[371])))
	DY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[372])))
	if uint32(DY) <= uint32(dr) {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[371]))) = dr + kl
	DZ = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(DZ+int32(uint32(dr)>>4)))) = uint8(kj)
	ch = dr
kD:
	ds = c + ch
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = ch + 16
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	qs = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = qs
	qt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = qs
	ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	qv = qu + -1
	if 3 < uint64(qv) {
		goto bN
	}
	switch base.I32_wrap_i64(qv) {
	default:
	case 1, 2:
		goto bN
	case 3:
		goto kE
	}
	qw = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(qw) {
		goto kF
	}
	qx = qw
kG:
	eb = qx
dE:
	D3 = 0
	D4 = *(*int32)(unsafe.Add(a, _consts[57]))
	kp = D4 + ch
	*(*int32)(unsafe.Add(a, uint32(kp))) = 1
	if eb == 0 {
		goto kH
	}
	qz = eb
kI:
	*(*int64)(unsafe.Add(a, uint32(kp+D3)+16)) = qz
	*(*int32)(unsafe.Add(a, uint32(ds))) = 1
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = aT
	qA = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = qA
	qB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = qB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = base.F64_convert_i32_u(ch)
	qC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = qC
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = Y1
	Fn798(m, b+12528, b+9632, b+9616, b+9600, b+9584)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qE
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = L
	Fn1015(m, b+11600, b+9568, b+9552, b+9536, b+9520)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = Y3
	Fn2530(m, b+9504)
	a = m.M
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	if ce != 195 {
		goto kJ
	}
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	kh = DS
kK:
	if kh != 99 {
		goto o
	}
	qn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = qn
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = YY
	qo = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = qn
	DU = Fn2625(m, b+9488, b+9472)
	a = m.M
	if DU != 0 {
		k = j
		goto d
	}
	goto o
kw:
	if ce != 195 {
		goto kL
	}
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ke = DM
kM:
	if ke != 100 {
		goto o
	}
	qk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = qk
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = YK
	YL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = YL
	ql = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = qk
	DO = Fn2625(m, b+9456, b+9440)
	a = m.M
	if DO == 0 {
		goto o
	}
	YM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = YO
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = YP
	DP = m.G0
	aD = DP - 32
	m.G0 = aD
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	if qm != 1 {
		goto kN
	}
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	ap9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	aqa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	cg = base.B2i32(YQ == 1) & base.F64_eq(ap9, aqa)
bO:
	m.G0 = aD + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if cg != 0 {
		goto kO
	}
	uH = float64(1)
kP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uH
	if cg != 0 {
		goto kQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uw
	DR = 2
	*(*uint8)(unsafe.Add(a, uint32(dq)+912)) = uint8(DR)
	*(*int64)(unsafe.Add(a, uint32(dq)+904)) = 4607182418800017408
kQ:
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = YW
	k = j
	goto d
ku:
	if ce != 195 {
		goto kR
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	kb = DG
kS:
	if kb != 118 {
		goto o
	}
	qh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = qh
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = Yy
	qi = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = qh
	DI = Fn2625(m, b+9392, b+9376)
	a = m.M
	if DI == 0 {
		goto o
	}
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = Yz
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = YA
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = YC
	DJ = m.G0
	aC = DJ - 32
	m.G0 = aC
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862])))
	if qj != 1 {
		goto kT
	}
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	ap5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	ap6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	cf = base.B2i32(YD == 1) & base.F64_eq(ap5, ap6)
bP:
	m.G0 = aC + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if cf != 0 {
		goto kU
	}
	uG = float64(1)
kV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uG
	if cf != 0 {
		goto kW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uw
	DL = 2
	*(*uint8)(unsafe.Add(a, uint32(dq)+912)) = uint8(DL)
	*(*int64)(unsafe.Add(a, uint32(dq)+904)) = 4607182418800017408
kW:
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = YI
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = YJ
	k = j
	goto d
kR:
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	kb = DH
	goto kS
kT:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	kd = base.I32_wrap_i64(qj)
	if kd&-129 != 67 {
		goto kX
	}
	if kc&-129 == 67 {
		YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862])))
		*(*int64)(unsafe.Add(a, uint32(aC)+24)) = YE
		YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
		*(*int64)(unsafe.Add(a, uint32(aC)+16)) = YF
		YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
		*(*int64)(unsafe.Add(a, uint32(aC))) = YG
		YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = YH
		DK = Fn2625(m, aC+16, aC)
		a = m.M
		cf = DK
		goto bP
	}
kX:
	if kd != kc {
		cf = 0
		goto bP
	}
	ap7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	ap8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	cf = base.B2i32(base.I32_trunc_sat_f64_u(ap7) == base.I32_trunc_sat_f64_u(ap8))
	goto bP
kU:
	uG = float64(0)
	goto kV
kL:
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	ke = DN
	goto kM
kN:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	kg = base.I32_wrap_i64(qm)
	if kg&-129 != 67 {
		goto kY
	}
	if kf&-129 == 67 {
		YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
		*(*int64)(unsafe.Add(a, uint32(aD)+24)) = YR
		YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
		*(*int64)(unsafe.Add(a, uint32(aD)+16)) = YS
		YT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
		*(*int64)(unsafe.Add(a, uint32(aD))) = YT
		YU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = YU
		DQ = Fn2625(m, aD+16, aD)
		a = m.M
		cg = DQ
		goto bO
	}
kY:
	if kg != kf {
		cg = 0
		goto bO
	}
	aqb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	aqc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	cg = base.B2i32(base.I32_trunc_sat_f64_u(aqb) == base.I32_trunc_sat_f64_u(aqc))
	goto bO
kO:
	uH = float64(0)
	goto kP
kJ:
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	kh = DT
	goto kK
kz:
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	ki = DW
	goto kA
kC:
	D0 = Fn2534(m, kl, kj)
	a = m.M
	ch = D0
	goto kD
bN:
	eb = qu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto dE
kE:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto kZ
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto bN
	}
kZ:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto dF
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto dF
	}
	ko = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
k0:
	eb = base.I64_extend_i32_u(ko) | -2212217395085312
	goto dE
kF:
	qx = 9221120237041090560
	goto kG
dF:
	D1 = 0
	km = Fn2512(m, D1, 4)
	a = m.M
	D2 = *(*int32)(unsafe.Add(a, _consts[57]))
	fG = km + D2
	qy = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(fG)+8)) = qy
	*(*int32)(unsafe.Add(a, uint32(fG))) = base.F64_lt(ai, float64(0))
	if uint64(qy) < 4294967296 {
		goto k1
	}
	kn = 2
k2:
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = kn
	ko = km
	goto k0
k1:
	kn = 1
	goto k2
kH:
	qz = -2243003720663040
	goto kI
ag:
	if j == 6 {
		goto k3
	}
	D9 = 0
	ku = Fn2512(m, D9, 6)
	a = m.M
	Ea = *(*int32)(unsafe.Add(a, _consts[57]))
	kv = ku + Ea
	*(*int32)(unsafe.Add(a, uint32(kv)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(kv))) = C4 + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ku)
k3:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = aU
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = Y9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = aU
	Za = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = Zd
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = Zf
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = Zj
	Zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = Zl
	Fn869(m, b+12528, b+9296, l1, b+9280, b+9264, b+9248, b+9232, b+9216, b+9200, b+9184, b+9168)
	a = m.M
	Eb = m.ExcPending
	if Eb != 0 {
		goto a
	}
	k = 6
	goto d
ky:
	kr = base.I32_wrap_i64(qF)
	ks = base.I32_wrap_i64(qG)
	if ks&-129 != 67 {
		goto k4
	}
	if kr&-129 == 67 {
		goto k5
	}
k4:
	if ks == kr {
		goto k6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ag
k5:
	Y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = Y7
	kt = Fn2625(m, b+9328, b+9312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if kt != 0 {
		goto k7
	}
	uJ = float64(1)
k8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uJ
	if kt != 0 {
		k = j
		goto d
	}
	goto ag
k6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	D8 = base.B2i32(base.I32_trunc_sat_f64_u(eu) != base.I32_trunc_sat_f64_u(ev))
	if base.I32_trunc_sat_f64_u(eu) != base.I32_trunc_sat_f64_u(ev) {
		goto k9
	}
	uI = float64(0)
la:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uI
	if base.I32_trunc_sat_f64_u(eu) != base.I32_trunc_sat_f64_u(ev) {
		goto ag
	}
	k = j
	goto d
k9:
	uI = float64(1)
	goto la
k7:
	uJ = float64(0)
	goto k8
fh:
	rz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = rz
	rA = 4674738612233830400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = rA
	adW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = adW
	adX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = adX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = rz
	Gl = Fn2625(m, b+6080, b+6064)
	a = m.M
	if Gl == 0 {
		goto b
	}
	goto f
fi:
	Em = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	En = 0
	Eo = *(*int32)(unsafe.Add(a, _consts[57]))
	Ep = *(*int32)(unsafe.Add(a, _consts[60]))
	Eq = *(*int32)(unsafe.Add(a, uint32(Eo+Ep+dt*24)+8))
	kA = 0
	fH = Eq + 8
	fI = ci
	dv = dt
	fJ = Em
	goto fj
fk:
	fK = c + kA
	kB = c + fI
	kC = 0
	Es = *(*int32)(unsafe.Add(a, _consts[64]))
	aE = kC
	dw = fH
	G = 0
	fL = kC
lb:
	if dv != 65536 {
		goto lc
	}
	Et = *(*int32)(unsafe.Add(a, uint32(fK)))
	if uint32(Et) <= uint32(aE) {
		goto bQ
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	if uint32(Eu) <= uint32(aE) {
		goto bQ
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	bD = *(*int64)(unsafe.Add(a, uint32(c+(fL+Ev))))
	if bD == 0 {
		goto bQ
	}
	if 18444492273895866367 < uint64(bD) {
		goto ld
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bD
bR:
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ZC
le:
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(kB)+6)))
	if dv == Ey {
		goto ah
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Ez != 7 {
		goto lf
	}
	EA = *(*int32)(unsafe.Add(a, _consts[63]))
	if EA == Er {
		goto ah
	}
lf:
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = ZE
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = ZG
	Fn1554(m, b+12080, b+7632, b+7616)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	if 1 < uint64(qM+-1) {
		goto lg
	}
	uK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	uL = float64(0)
	if base.F64_gt(uK, uL)|base.F64_lt(uK, uL) == 1 {
		goto ah
	}
	H = G
j:
	kL = dw + 12
	kM = aE + 1
	if fJ != kM {
		aE = kM
		dw = kL
		G = H
		fL = fL + 8
		goto lb
	}
	kN = kL
	qY = H
	goto fl
bQ:
	qL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qL
	goto bR
lc:
	fM = c + dw
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(fM+8))))
	if Ew&4 == 0 {
		H = G
		goto j
	}
	qK = int64(*(*uint8)(unsafe.Add(a, uint32(fM+9))))
	if qK == 5 {
		H = G
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qK
	Ex = *(*int32)(unsafe.Add(a, uint32(fM+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Ex)
	goto le
ld:
	if bD&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bD)), float64(2.251799813685248e+15))
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bD))
	goto bR
ah:
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ZK
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fN == 72 {
		goto lh
	}
	if fN != 7 {
		goto li
	}
	aqg = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fI != base.I32_trunc_sat_f64_u(aqg) {
		goto w
	}
	ED = int32(*(*uint16)(unsafe.Add(a, uint32(kB)+6)))
	if dv != ED {
		goto w
	}
	fO = c + dw
	EE = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	aqh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if EE != base.I32_trunc_sat_f64_u(aqh) {
		goto w
	}
	EF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(fO+9))))
	if EF != EG {
		goto w
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(fO+8))))
	if EH&1 != 0 {
		goto w
	}
	ZL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = ZM
	EI = m.G0
	y = EI - 48
	m.G0 = y
	kD = *(*int32)(unsafe.Add(a, _consts[57]))
	aqi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	kE = kD + base.I32_trunc_sat_f64_u(aqi)
	EJ = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	fP = kD + EJ
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(kE)+6)))
	if EK != 0 {
		goto lj
	}
	kF = fP + aE*20
	uM = *(*float64)(unsafe.Add(a, uint32(kF)+8))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(kF)+17)))
	if cy != 58 {
		goto lk
	}
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cy
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = uM
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = cy
	qN = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = qN
	*(*int64)(unsafe.Add(a, uint32(y))) = qN
	Fn2622(m, y+32, y)
	a = m.M
	ZN = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ZN
	ZO = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ZO
dG:
	m.G0 = y + 48
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ZR
ll:
	aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aal
	aam = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aam
	aan = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aan
	aao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = aap
	Fn2643(m, b+12528, b+7456, 67016, 1472768)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = hr
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = aar
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = aat
	Fn1713(m, b+12528, b+7440, b+7424, b+7408)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ee
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ee
	if 1 < uint64(ee+-1) {
		goto lm
	}
	uN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	uO = float64(0)
	if base.F64_gt(uN, uO)|base.F64_lt(uN, uO) == 1 {
		goto dH
	}
bS:
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if 1 < uint64(qT+-1) {
		goto ln
	}
	uQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uR = float64(0)
	if base.F64_gt(uQ, uR)|base.F64_lt(uQ, uR) == 1 {
		goto dI
	}
	H = G
	goto j
lg:
	if qM == 0 {
		H = G
		goto j
	}
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = ZI
	EC = Fn2518(m, b+7600)
	a = m.M
	if EC == 0 {
		H = G
		goto j
	}
	goto ah
ai:
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aai
	aaj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aaj
	goto ll
aj:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qP
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aac
	if base.I32_wrap_i64(qP) != 0 {
		goto lo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = base.F64_convert_i32_u(kI)
	qQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = qQ
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = aad
	Fn1614(m, b+12528, b+7552, a9)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	aae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aaf
lo:
	aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aah
	goto ai
bT:
	qO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qO
	goto aj
w:
	Z6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = Z9
	Fn1714(m, b+12528, b+7520, b+7504)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aab
	goto ai
li:
	if fN&-129 != 67 {
		goto w
	}
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ZZ != 1 {
		goto w
	}
	Z0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = Z3
	Fn1117(m, b+12528, b+7488, b+7472)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Z5
	goto ai
lh:
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ZS != 1 {
		goto w
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_gt(cQ, float64(-1)) == 0 {
		goto dJ
	}
	if base.F64_lt(cQ, float64(4.294967296e+09)) == 0 {
		goto dJ
	}
	a9 = base.I32_trunc_sat_f64_u(cQ)
lp:
	if 2147483646 < uint32(a9) {
		goto dK
	}
	if base.F64_ne(cQ, base.F64_convert_i32_u(a9)) != 0 {
		goto dK
	}
	aqk = *(*float64)(unsafe.Add(a, uint32(l4)))
	kI = base.I32_trunc_sat_f64_u(aqk)
	fQ = c + kI
	EL = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if uint32(EL) <= uint32(a9) {
		goto bT
	}
	EM = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if uint32(EM) <= uint32(a9) {
		goto bT
	}
	EN = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	bE = *(*int64)(unsafe.Add(a, uint32(c+EN+a9<<3)))
	if bE == 0 {
		goto bT
	}
	if 18444492273895866367 < uint64(bE) {
		goto lq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bE
	goto aj
lj:
	kG = aE << 3
	ZP = int64(*(*uint8)(unsafe.Add(a, uint32(fP+aE+kG&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ZP
	aqj = *(*float64)(unsafe.Add(a, uint32(fP+kG+aE&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aqj
	goto dG
lk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uM
	goto dG
dJ:
	if base.F64_gt(cQ, float64(0)) != 0 {
		goto lr
	}
	kH = 0
ls:
	a9 = kH
	goto lp
lr:
	kH = -1
	goto ls
dK:
	ZT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = ZW
	Fn1714(m, b+12528, b+7584, b+7568)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ZY
	goto ai
lq:
	if bE&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bE)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bE))
	goto aj
dH:
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.B2i32(qS == 0) == 0 {
		goto lt
	}
	uP = float64(0)
lu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = uP
	goto bS
lm:
	if ee == 0 {
		goto bS
	}
	aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = aav
	EU = Fn2518(m, b+7392)
	a = m.M
	if EU == 0 {
		goto bS
	}
	goto dH
lt:
	aql = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	uP = base.F64_convert_i32_u(base.B2i32(qS != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aql) != 0))
	goto lu
dI:
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = aay
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = aaz
	EW = Fn2624(m, b+7360, 4392, 5)
	a = m.M
	if EW != 0 {
		H = G
		goto j
	}
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = aaA
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = aaB
	EX = Fn2624(m, b+7344, 92168, 8)
	a = m.M
	if EX == 0 {
		goto lv
	}
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aaC
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aaD
lv:
	aaE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aaF
	aaG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = aaH
	Fn2643(m, b+13056, b+7328, 67016, 1472840)
	a = m.M
	EY = m.ExcPending
	if EY != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = qU
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = aaJ
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = aaL
	Fn1713(m, b+12528, b+7312, b+7296, b+7280)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ef
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ef
	if 1 < uint64(ef+-1) {
		goto lw
	}
	uS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	uT = float64(0)
	if base.F64_gt(uS, uT)|base.F64_lt(uS, uT) != 1 {
		goto bU
	}
	H = G
	goto j
ln:
	if qT == 0 {
		H = G
		goto j
	}
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = aax
	EV = Fn2518(m, b+7376)
	a = m.M
	if EV == 0 {
		H = G
		goto j
	}
	goto dI
bU:
	if G == 6 {
		goto lx
	}
	E1 = 0
	kJ = Fn2512(m, E1, 6)
	a = m.M
	E2 = *(*int32)(unsafe.Add(a, _consts[57]))
	kK = kJ + E2
	*(*int32)(unsafe.Add(a, uint32(kK)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Es + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(kJ)
lx:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = X
	qX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = X
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = aaP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = X
	aaQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = aaQ
	aaR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = aaU
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = aaV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = X
	aaW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = aaX
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = aaZ
	Fn869(m, b+12528, b+7248, l1, b+7232, b+7216, b+7200, b+7184, b+7168, b+7152, b+7136, b+7120)
	a = m.M
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	H = 6
	goto j
lw:
	if ef == 0 {
		goto bU
	}
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = aaM
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = aaN
	E0 = Fn2518(m, b+7264)
	a = m.M
	if E0 != 0 {
		H = G
		goto j
	}
	goto bU
fm:
	Fc = int32(*(*uint16)(unsafe.Add(a, uint32(kO))))
	Fd = 0
	Fe = *(*int32)(unsafe.Add(a, _consts[57]))
	Ff = *(*int32)(unsafe.Add(a, _consts[60]))
	Fg = *(*int32)(unsafe.Add(a, uint32(Fe+Ff+dx*24)+8))
	kP = Fg + 8
	fR = cj
	fS = Fc
	dz = dx
	goto fn
fo:
	bZ = c + l1
	kQ = c + fR
	Fi = 0
	Fj = *(*int32)(unsafe.Add(a, _consts[64]))
	hM = base.F64_convert_i32_u(l1)
	aF = kP + c + 9
	aG = Fi
	q = qY
	fT = c
ly:
	if dz != 65536 {
		goto lz
	}
	aqo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fU = c + base.I32_trunc_sat_f64_u(aqo)
	Fk = *(*int32)(unsafe.Add(a, uint32(fU)))
	if uint32(Fk) <= uint32(aG) {
		goto bV
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	if uint32(Fl) <= uint32(aG) {
		goto bV
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	bF = *(*int64)(unsafe.Add(a, uint32(fT+Fm)))
	if bF == 0 {
		goto bV
	}
	if 18444492273895866367 < uint64(bF) {
		goto lA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bF
bW:
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aa7
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aa8
lB:
	Fp = int32(*(*uint16)(unsafe.Add(a, uint32(kQ)+6)))
	if dz == Fp {
		goto ak
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Fq != 7 {
		goto lC
	}
	Fr = *(*int32)(unsafe.Add(a, _consts[63]))
	if Fr == Fh {
		goto ak
	}
lC:
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = aa9
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = abb
	abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = abc
	Fn1554(m, b+12000, b+7072, b+7056)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	if 1 < uint64(q2+-1) {
		goto lD
	}
	uU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	uV = float64(0)
	if base.F64_gt(uU, uV)|base.F64_lt(uU, uV) == 1 {
		goto ak
	}
	r = q
h:
	li = aG + 1
	if fS != li {
		aF = aF + 12
		aG = li
		q = r
		fT = fT + 8
		goto ly
	}
	ade = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	hv = ade
	goto fp
bV:
	q1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = q1
	goto bW
lz:
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
	if Fn&4 == 0 {
		r = q
		goto h
	}
	q0 = int64(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if q0 == 5 {
		r = q
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = q0
	Fo = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Fo)
	goto lB
lA:
	if bF&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bF)), float64(2.251799813685248e+15))
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bF))
	goto bW
ak:
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = abg
	fV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fV == 72 {
		goto lE
	}
	if fV != 7 {
		goto lF
	}
	aqp = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fR != base.I32_trunc_sat_f64_u(aqp) {
		goto x
	}
	Fu = int32(*(*uint16)(unsafe.Add(a, uint32(kQ)+6)))
	if dz != Fu {
		goto x
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	aqq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if Fv != base.I32_trunc_sat_f64_u(aqq) {
		goto x
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if Fw != Fx {
		goto x
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
	if Fy&1 != 0 {
		goto x
	}
	abh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = abi
	Fz = m.G0
	z = Fz - 48
	m.G0 = z
	kR = *(*int32)(unsafe.Add(a, _consts[57]))
	aqr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[980])))
	kS = kR + base.I32_trunc_sat_f64_u(aqr)
	FA = *(*int32)(unsafe.Add(a, uint32(kS)+12))
	fW = kR + FA
	FB = int32(*(*uint16)(unsafe.Add(a, uint32(kS)+6)))
	if FB != 0 {
		goto lG
	}
	kT = fW + aG*20
	uW = *(*float64)(unsafe.Add(a, uint32(kT)+8))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(kT)+17)))
	if cz != 58 {
		goto lH
	}
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cz
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = uW
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = cz
	q3 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = q3
	*(*int64)(unsafe.Add(a, uint32(z))) = q3
	Fn2622(m, z+32, z)
	a = m.M
	abj = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = abk
dL:
	m.G0 = z + 48
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = abn
lI:
	abQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = abR
	kX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kX != 72 {
		goto lJ
	}
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if abS != 1 {
		goto bX
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(cS, float64(-1)) == 0 {
		goto dM
	}
	if base.F64_lt(cS, float64(4.294967296e+09)) == 0 {
		goto dM
	}
	bb = base.I32_trunc_sat_f64_u(cS)
lK:
	if 2147483646 < uint32(bb) {
		goto dN
	}
	if base.F64_ne(cS, base.F64_convert_i32_u(bb)) != 0 {
		goto dN
	}
	aqu = *(*float64)(unsafe.Add(a, uint32(l4)))
	kZ = base.I32_trunc_sat_f64_u(aqu)
	fY = c + kZ
	FJ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if uint32(FJ) <= uint32(bb) {
		goto bY
	}
	FK = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if uint32(FK) <= uint32(bb) {
		goto bY
	}
	FL = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	bH = *(*int64)(unsafe.Add(a, uint32(c+FL+bb<<3)))
	if bH == 0 {
		goto bY
	}
	if 18444492273895866367 < uint64(bH) {
		goto lL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bH
bZ:
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = q8
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = acc
	if base.I32_wrap_i64(q8) != 0 {
		goto lM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = base.F64_convert_i32_u(kZ)
	q9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = q9
	acd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = acd
	Fn1614(m, b+12528, b+6800, bb)
	a = m.M
	FP = m.ExcPending
	if FP != 0 {
		goto a
	}
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = acf
lM:
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = acg
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ach
b0:
	aci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aci
	acj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = acj
	ack = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ack
	acl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = acm
	acn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = acn
	Fn2643(m, b+12528, b+6784, 67016, 1472912)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = ht
	aco = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = acp
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = acr
	Fn1713(m, b+12528, b+6768, b+6752, b+6736)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eg
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eg
	if 1 < uint64(eg+-1) {
		goto lN
	}
	uX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uY = float64(0)
	if base.F64_gt(uX, uY)|base.F64_lt(uX, uY) == 1 {
		goto dO
	}
b1:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(rd+-1) {
		goto lO
	}
	u1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	u2 = float64(0)
	if base.F64_gt(u1, u2)|base.F64_lt(u1, u2) == 1 {
		goto dP
	}
	r = q
	goto h
lD:
	if q2 == 0 {
		r = q
		goto h
	}
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = abd
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = abe
	Ft = Fn2518(m, b+7040)
	a = m.M
	if Ft == 0 {
		r = q
		goto h
	}
	goto ak
al:
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = abP
	goto lI
am:
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = q5
	abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = abI
	if base.I32_wrap_i64(q5) != 0 {
		goto lP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = base.F64_convert_i32_u(kW)
	q6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = q6
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = abJ
	Fn1614(m, b+12528, b+6992, ba)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = abL
lP:
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = abN
	goto al
b2:
	q4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = q4
	goto am
x:
	abC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = abE
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = abF
	Fn1714(m, b+12528, b+6960, b+6944)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = abH
	goto al
lF:
	if fV&-129 != 67 {
		goto x
	}
	abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if abv != 1 {
		goto x
	}
	abw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = abz
	Fn1117(m, b+12528, b+6928, b+6912)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = abB
	goto al
lE:
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if abo != 1 {
		goto x
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(cR, float64(-1)) == 0 {
		goto dQ
	}
	if base.F64_lt(cR, float64(4.294967296e+09)) == 0 {
		goto dQ
	}
	ba = base.I32_trunc_sat_f64_u(cR)
lQ:
	if 2147483646 < uint32(ba) {
		goto dR
	}
	if base.F64_ne(cR, base.F64_convert_i32_u(ba)) != 0 {
		goto dR
	}
	aqt = *(*float64)(unsafe.Add(a, uint32(l5)))
	kW = base.I32_trunc_sat_f64_u(aqt)
	fX = c + kW
	FC = *(*int32)(unsafe.Add(a, uint32(fX)))
	if uint32(FC) <= uint32(ba) {
		goto b2
	}
	FD = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if uint32(FD) <= uint32(ba) {
		goto b2
	}
	FE = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bG = *(*int64)(unsafe.Add(a, uint32(c+FE+ba<<3)))
	if bG == 0 {
		goto b2
	}
	if 18444492273895866367 < uint64(bG) {
		goto lR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bG
	goto am
lG:
	kU = aG << 3
	abl = int64(*(*uint8)(unsafe.Add(a, uint32(fW+aG+kU&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = abl
	aqs = *(*float64)(unsafe.Add(a, uint32(fW+kU+aG&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aqs
	goto dL
lH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uW
	goto dL
dQ:
	if base.F64_gt(cR, float64(0)) != 0 {
		goto lS
	}
	kV = 0
lT:
	ba = kV
	goto lQ
lS:
	kV = -1
	goto lT
dR:
	abp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = abs
	Fn1714(m, b+12528, b+7024, b+7008)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = abu
	goto al
lR:
	if bG&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bG)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bG))
	goto am
bY:
	q7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = q7
	goto bZ
bX:
	ab6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = ab7
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = ab9
	Fn1714(m, b+12528, b+6864, b+6848)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aca
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = acb
	goto b0
lJ:
	if kX&-129 != 67 {
		goto bX
	}
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if abZ != 1 {
		goto bX
	}
	ab0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = ab1
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = ab3
	Fn1117(m, b+12528, b+6896, b+6880)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	ab4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ab5
	goto b0
dM:
	if base.F64_gt(cS, float64(0)) != 0 {
		goto lU
	}
	kY = 0
lV:
	bb = kY
	goto lK
lU:
	kY = -1
	goto lV
dN:
	abT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = abV
	abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = abW
	Fn1714(m, b+12528, b+6832, b+6816)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	abX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abX
	abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = abY
	goto b0
lL:
	if bH&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bH)), float64(2.251799813685248e+15))
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bH))
	goto bZ
dO:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.B2i32(rb == 0) == 0 {
		goto lW
	}
	ew = float64(0)
lX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ew
	uZ = float64(0)
	if base.F64_gt(ew, uZ)|base.F64_lt(ew, uZ) != 0 {
		goto lY
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.B2i32(rc == 0) == 0 {
		goto lZ
	}
	u0 = float64(0)
l0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u0
lY:
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = acv
	goto b1
lN:
	if eg == 0 {
		goto b1
	}
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = act
	FS = Fn2518(m, b+6720)
	a = m.M
	if FS == 0 {
		goto b1
	}
	goto dO
lW:
	aqv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ew = base.F64_convert_i32_u(base.B2i32(rb != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aqv) != 0))
	goto lX
lZ:
	aqw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	u0 = base.F64_convert_i32_u(base.B2i32(rc != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aqw) != 0))
	goto l0
dP:
	acy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = acz
	FU = Fn2624(m, b+6688, 4392, 5)
	a = m.M
	if FU != 0 {
		goto l1
	}
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = acB
	FV = Fn2624(m, b+6640, 93024, 12)
	a = m.M
	if FV != 0 {
		goto l2
	}
	acC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = acD
	FW = Fn2624(m, b+6592, 92168, 8)
	a = m.M
	if FW == 0 {
		goto l3
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if rf != 1 {
		goto l4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	k0 = base.B2i32(re != 1) | base.F64_ne(ex, ey)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(k0)
	if k0 != 0 {
		goto an
	}
b3:
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = acV
l3:
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if rm != 1 {
		goto l5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	lc = base.B2i32(rl != 1) | base.F64_ne(eD, eE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(lc)
	if lc != 0 {
		goto ao
	}
	r = q
	goto h
lO:
	if rd == 0 {
		r = q
		goto h
	}
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = acx
	FT = Fn2518(m, b+6704)
	a = m.M
	if FT == 0 {
		r = q
		goto h
	}
	goto dP
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hM
	F2 = 2
	*(*uint8)(unsafe.Add(a, uint32(bZ)+912)) = uint8(F2)
	rk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(bZ)+904)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rk
	goto b3
l4:
	k9 = base.I32_wrap_i64(re)
	la = base.I32_wrap_i64(rf)
	if la&-129 != 67 {
		goto l6
	}
	if k9&-129 == 67 {
		goto l7
	}
l6:
	if la != k9 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	F1 = base.B2i32(base.I32_trunc_sat_f64_u(ex) != base.I32_trunc_sat_f64_u(ey))
	if base.I32_trunc_sat_f64_u(ex) != base.I32_trunc_sat_f64_u(ey) {
		goto l8
	}
	u7 = float64(0)
l9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u7
	if base.I32_trunc_sat_f64_u(ex) != base.I32_trunc_sat_f64_u(ey) {
		goto an
	}
	goto b3
l2:
	eB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if rj != 1 {
		goto ma
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	k5 = base.B2i32(ri != 1) | base.F64_ne(eB, eC)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(k5)
	if k5 != 0 {
		goto ap
	}
b4:
	acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = acP
	r = q
	goto h
l1:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if rh != 1 {
		goto mb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	k1 = base.B2i32(rg != 1) | base.F64_ne(ez, eA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(k1)
	if k1 != 0 {
		goto aq
	}
b5:
	acI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = acJ
	r = q
	goto h
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hM
	FY = 2
	*(*uint8)(unsafe.Add(a, uint32(bZ)+912)) = uint8(FY)
	*(*int64)(unsafe.Add(a, uint32(bZ)+904)) = 4607182418800017408
	goto b5
mb:
	k2 = base.I32_wrap_i64(rg)
	k3 = base.I32_wrap_i64(rh)
	if k3&-129 != 67 {
		goto mc
	}
	if k2&-129 == 67 {
		goto md
	}
mc:
	if k3 == k2 {
		goto me
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto aq
md:
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = acH
	k4 = Fn2625(m, b+6672, b+6656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if k4 != 0 {
		goto mf
	}
	u4 = float64(1)
mg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u4
	if k4 != 0 {
		goto b5
	}
	goto aq
me:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	FX = base.B2i32(base.I32_trunc_sat_f64_u(ez) != base.I32_trunc_sat_f64_u(eA))
	if base.I32_trunc_sat_f64_u(ez) != base.I32_trunc_sat_f64_u(eA) {
		goto mh
	}
	u3 = float64(0)
mi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u3
	if base.I32_trunc_sat_f64_u(ez) != base.I32_trunc_sat_f64_u(eA) {
		goto aq
	}
	goto b5
mh:
	u3 = float64(1)
	goto mi
mf:
	u4 = float64(0)
	goto mg
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hM
	F0 = 2
	*(*uint8)(unsafe.Add(a, uint32(bZ)+912)) = uint8(F0)
	*(*int64)(unsafe.Add(a, uint32(bZ)+904)) = 4607182418800017408
	goto b4
ma:
	k6 = base.I32_wrap_i64(ri)
	k7 = base.I32_wrap_i64(rj)
	if k7&-129 != 67 {
		goto mj
	}
	if k6&-129 == 67 {
		goto mk
	}
mj:
	if k7 == k6 {
		goto ml
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ap
mk:
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = acN
	k8 = Fn2625(m, b+6624, b+6608)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if k8 != 0 {
		goto mm
	}
	u6 = float64(1)
mn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u6
	if k8 != 0 {
		goto b4
	}
	goto ap
ml:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	FZ = base.B2i32(base.I32_trunc_sat_f64_u(eB) != base.I32_trunc_sat_f64_u(eC))
	if base.I32_trunc_sat_f64_u(eB) != base.I32_trunc_sat_f64_u(eC) {
		goto mo
	}
	u5 = float64(0)
mp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u5
	if base.I32_trunc_sat_f64_u(eB) != base.I32_trunc_sat_f64_u(eC) {
		goto ap
	}
	goto b4
mo:
	u5 = float64(1)
	goto mp
mm:
	u6 = float64(0)
	goto mn
l7:
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = acT
	lb = Fn2625(m, b+6576, b+6560)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if lb != 0 {
		goto mq
	}
	u8 = float64(1)
mr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u8
	if lb != 0 {
		goto b3
	}
	goto an
l8:
	u7 = float64(1)
	goto l9
mq:
	u8 = float64(0)
	goto mr
ao:
	if q == 6 {
		goto ms
	}
	F4 = 0
	lg = Fn2512(m, F4, 6)
	a = m.M
	F5 = *(*int32)(unsafe.Add(a, _consts[57]))
	lh = lg + F5
	*(*int32)(unsafe.Add(a, uint32(lh)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(lh))) = Fj + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(lg)
ms:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = aV
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = ac1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = aV
	ac2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = ac3
	ac4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = adc
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = add
	Fn869(m, b+12528, b+6512, l1, b+6496, b+6480, b+6464, b+6448, b+6432, b+6416, b+6400, b+6384)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	r = 6
	goto h
l5:
	ld = base.I32_wrap_i64(rl)
	le = base.I32_wrap_i64(rm)
	if le&-129 != 67 {
		goto mt
	}
	if ld&-129 == 67 {
		goto mu
	}
mt:
	if le == ld {
		goto mv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ao
mu:
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = acX
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = acZ
	lf = Fn2625(m, b+6544, b+6528)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if lf != 0 {
		goto mw
	}
	va = float64(1)
mx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = va
	if lf != 0 {
		r = q
		goto h
	}
	goto ao
mv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	F3 = base.B2i32(base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(eE))
	if base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(eE) {
		goto my
	}
	u9 = float64(0)
mz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u9
	if base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(eE) {
		goto ao
	}
	r = q
	goto h
my:
	u9 = float64(1)
	goto mz
mw:
	va = float64(0)
	goto mx
cR:
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(rp+-1) {
		goto mA
	}
	vd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ve = float64(0)
	dA = base.F64_gt(vd, ve) | base.F64_lt(vd, ve)
dS:
	rq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(rq+-1) {
		goto mB
	}
	vf = *(*float64)(unsafe.Add(a, uint32(l4)))
	vg = float64(0)
	dB = base.F64_gt(vf, vg) | base.F64_lt(vf, vg)
dT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if dB != dA {
		goto mC
	}
	vh = float64(0)
mD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vh
	if dB == dA {
		goto i
	}
	rr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if rr == 0 {
		goto dU
	}
	if rr != 7 {
		goto mE
	}
	aqy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aqy) == 0 {
		goto dU
	}
mE:
	adw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = adw
	adx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = adx
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(rs+-1) {
		goto mF
	}
	vi = *(*float64)(unsafe.Add(a, uint32(l4)))
	vj = float64(0)
	f0 = base.F64_gt(vi, vj) | base.F64_lt(vi, vj)
dV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(f0)
	ei = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ei
	rt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = ei
	adA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = adA
	adB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = adB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = ei
	adC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = adD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = rt
	adE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = adE
	Fn167(m, b+12528, l1, b+6240, b+6224, b+6208, b+6192)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	adF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = adF
	adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = adG
mG:
	adU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = adV
	goto i
fr:
	if base.B2i32(rn == 0) != 0 {
		fZ = 0
		goto cS
	}
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = adm
	F7 = Fn2518(m, b+6368)
	a = m.M
	fZ = F7
	goto cS
mA:
	if base.B2i32(rp == 0) != 0 {
		dA = 0
		goto dS
	}
	ads = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = ads
	adt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = adt
	F9 = Fn2518(m, b+6288)
	a = m.M
	dA = F9
	goto dS
mB:
	if base.B2i32(rq == 0) != 0 {
		dB = 0
		goto dT
	}
	adu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = adv
	Ga = Fn2518(m, b+6272)
	a = m.M
	dB = Ga
	goto dT
mC:
	vh = float64(1)
	goto mD
dU:
	adH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = adH
	adI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = adI
	ru = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ru+-1) {
		goto mH
	}
	vk = *(*float64)(unsafe.Add(a, uint32(l4)))
	vl = float64(0)
	f1 = base.F64_gt(vk, vl) | base.F64_lt(vk, vl)
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(f1)
	rv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(rv+-1) {
		goto mI
	}
	hN = float64(0)
	vm = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(vm, hN)|base.F64_lt(vm, hN) == 1 {
		goto dX
	}
	cA = 195
	eF = hN
b6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cA
	rx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = rx
	ry = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = ry
	adN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = adO
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = adQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = ry
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = adR
	Fn167(m, b+12528, l1, b+6144, b+6128, b+6112, b+6096)
	a = m.M
	Gk = m.ExcPending
	if Gk != 0 {
		goto a
	}
	adS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = adS
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = adT
	goto mG
mF:
	if base.B2i32(rs == 0) != 0 {
		f0 = 0
		goto dV
	}
	ady = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = ady
	adz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = adz
	Gb = Fn2518(m, b+6256)
	a = m.M
	f0 = Gb
	goto dV
mH:
	if base.B2i32(ru == 0) != 0 {
		f1 = 0
		goto dW
	}
	adJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = adK
	Gd = Fn2518(m, b+6176)
	a = m.M
	f1 = Gd
	goto dW
dX:
	lj = int32(*(*uint8)(unsafe.Add(a, _consts[1102])))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj<<1)+uint32(_consts[370]))))
	f2 = lj * 12
	dC = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[371])))
	Gf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[372])))
	if uint32(Gf) <= uint32(dC) {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[371]))) = dC + lk
	Gg = *(*int32)(unsafe.Add(a, _consts[373]))
	Gh = 72
	*(*uint8)(unsafe.Add(a, uint32(Gg+int32(uint32(dC)>>4)))) = uint8(Gh)
	ck = dC
mK:
	Gj = 0
	ll = *(*int32)(unsafe.Add(a, _consts[57]))
	dD = ll + ck
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = Gj
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = 4
	lm = ck + 16
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = lm
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	base.MemoryFill(m, ll+lm, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+ck))) = 0
	cA = 72
	eF = base.F64_convert_i32_u(ck)
	goto b6
mI:
	rw = 195
	vn = float64(0)
	if rv == 0 {
		cA = rw
		eF = vn
		goto b6
	}
	adL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = adM
	Ge = Fn2518(m, b+6160)
	a = m.M
	if Ge == 0 {
		cA = rw
		eF = vn
		goto b6
	}
	goto dX
mJ:
	Gi = Fn2534(m, lk, 72)
	a = m.M
	ck = Gi
	goto mK
e4:
	Gu = int32(*(*uint16)(unsafe.Add(a, uint32(lo))))
	Gv = 0
	Gw = *(*int32)(unsafe.Add(a, _consts[57]))
	Gx = *(*int32)(unsafe.Add(a, _consts[60]))
	Gy = *(*int32)(unsafe.Add(a, uint32(Gw+Gx+dE*24)+8))
	lq = 0
	f3 = Gy + 8
	f4 = cl
	dG = dE
	f5 = Gu
	goto e5
e6:
	f6 = c + lq
	lr = c + f4
	ls = 0
	GA = *(*int32)(unsafe.Add(a, _consts[64]))
	aH = ls
	dH = f3
	Y = 0
	f7 = ls
mL:
	if dG != 65536 {
		goto mM
	}
	GB = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(GB) <= uint32(aH) {
		goto b7
	}
	GC = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if uint32(GC) <= uint32(aH) {
		goto b7
	}
	GD = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	bI = *(*int64)(unsafe.Add(a, uint32(c+(f7+GD))))
	if bI == 0 {
		goto b7
	}
	if 18444492273895866367 < uint64(bI) {
		goto mN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bI
b8:
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad6
mO:
	GG = int32(*(*uint16)(unsafe.Add(a, uint32(lr)+6)))
	if dG == GG {
		goto ar
	}
	GH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if GH != 7 {
		goto mP
	}
	GI = *(*int32)(unsafe.Add(a, _consts[63]))
	if GI == Gz {
		goto ar
	}
mP:
	ad7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aea
	Fn1554(m, b+11312, b+3616, b+3600)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105])))
	if 1 < uint64(rE+-1) {
		goto mQ
	}
	vo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106])))
	vp = float64(0)
	if base.F64_gt(vo, vp)|base.F64_lt(vo, vp) == 1 {
		goto ar
	}
	aa = Y
y:
	lB = dH + 12
	lC = aH + 1
	if f5 != lC {
		aH = lC
		dH = lB
		Y = aa
		f7 = f7 + 8
		goto mL
	}
	lD = lB
	rO = aa
	goto e7
b7:
	rD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rD
	goto b8
mM:
	f8 = c + dH
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(f8+8))))
	if GE&4 == 0 {
		aa = Y
		goto y
	}
	rC = int64(*(*uint8)(unsafe.Add(a, uint32(f8+9))))
	if rC == 5 {
		aa = Y
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rC
	GF = *(*int32)(unsafe.Add(a, uint32(f8+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(GF)
	goto mO
mN:
	if bI&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bI)), float64(2.251799813685248e+15))
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bI))
	goto b8
ar:
	aed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aee
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f9 == 72 {
		goto mR
	}
	if f9 != 7 {
		goto mS
	}
	aqB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if f4 != base.I32_trunc_sat_f64_u(aqB) {
		goto z
	}
	GL = int32(*(*uint16)(unsafe.Add(a, uint32(lr)+6)))
	if dG != GL {
		goto z
	}
	ga = c + dH
	GM = *(*int32)(unsafe.Add(a, uint32(ga+4)))
	aqC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if GM != base.I32_trunc_sat_f64_u(aqC) {
		goto z
	}
	GN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(ga+9))))
	if GN != GO {
		goto z
	}
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(ga+8))))
	if GP&1 != 0 {
		goto z
	}
	aef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aeg
	GQ = m.G0
	A = GQ - 48
	m.G0 = A
	lt = *(*int32)(unsafe.Add(a, _consts[57]))
	aqD = *(*float64)(unsafe.Add(a, uint32(b+3520)))
	lu = lt + base.I32_trunc_sat_f64_u(aqD)
	GR = *(*int32)(unsafe.Add(a, uint32(lu)+12))
	gb = lt + GR
	GS = int32(*(*uint16)(unsafe.Add(a, uint32(lu)+6)))
	if GS != 0 {
		goto mT
	}
	lv = gb + aH*20
	vq = *(*float64)(unsafe.Add(a, uint32(lv)+8))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(lv)+17)))
	if cB != 58 {
		goto mU
	}
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cB
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = vq
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = cB
	rF = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = rF
	*(*int64)(unsafe.Add(a, uint32(A))) = rF
	Fn2622(m, A+32, A)
	a = m.M
	aeh = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aei
dY:
	m.G0 = A + 48
	aek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ael
mV:
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aeO
	aeP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aeR
	aeS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aeS
	aeT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aeT
	Fn2643(m, b+12928, b+3440, 67016, 1473416)
	a = m.M
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
	aeU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aeV
	aeW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aeW
	aeX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aeZ
	Fn1713(m, b+12528, b+3424, b+3408, b+3392)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ej
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ej
	if 1 < uint64(ej+-1) {
		goto mW
	}
	vr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	vs = float64(0)
	if base.F64_gt(vr, vs)|base.F64_lt(vr, vs) == 1 {
		goto dZ
	}
b9:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hw
	ae2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ae2
	if 1 < uint64(hw+-1) {
		goto mX
	}
	vu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	vv = float64(0)
	if base.F64_gt(vu, vv)|base.F64_lt(vu, vv) == 1 {
		goto d0
	}
ca:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hy
	afg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = afg
	if 1 < uint64(hy+-1) {
		goto mY
	}
	vy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	vz = float64(0)
	if base.F64_gt(vy, vz)|base.F64_lt(vy, vz) == 1 {
		goto d1
	}
	aa = Y
	goto y
mQ:
	if rE == 0 {
		aa = Y
		goto y
	}
	aeb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aec
	GK = Fn2518(m, b+3584)
	a = m.M
	if GK == 0 {
		aa = Y
		goto y
	}
	goto ar
as:
	aeM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aeM
	aeN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aeN
	goto mV
at:
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rH
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aeG
	if base.I32_wrap_i64(rH) != 0 {
		goto mZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = base.F64_convert_i32_u(ly)
	rI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rI
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aeH
	Fn1614(m, b+12528, b+3536, bc)
	a = m.M
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	aeI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aeJ
mZ:
	aeK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aeL
	goto as
cb:
	rG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rG
	goto at
z:
	aeA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aeB
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aeD
	Fn1714(m, b+12528, b+3504, b+3488)
	a = m.M
	GY = m.ExcPending
	if GY != 0 {
		goto a
	}
	aeE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aeF
	goto as
mS:
	if f9&-129 != 67 {
		goto z
	}
	aet = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if aet != 1 {
		goto z
	}
	aeu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aex
	Fn1117(m, b+12528, b+3472, b+3456)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	aey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aez
	goto as
mR:
	aem = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if aem != 1 {
		goto z
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if base.F64_gt(cT, float64(-1)) == 0 {
		goto d2
	}
	if base.F64_lt(cT, float64(4.294967296e+09)) == 0 {
		goto d2
	}
	bc = base.I32_trunc_sat_f64_u(cT)
m0:
	if 2147483646 < uint32(bc) {
		goto d3
	}
	if base.F64_ne(cT, base.F64_convert_i32_u(bc)) != 0 {
		goto d3
	}
	aqF = *(*float64)(unsafe.Add(a, uint32(l4)))
	ly = base.I32_trunc_sat_f64_u(aqF)
	gc = c + ly
	GT = *(*int32)(unsafe.Add(a, uint32(gc)))
	if uint32(GT) <= uint32(bc) {
		goto cb
	}
	GU = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if uint32(GU) <= uint32(bc) {
		goto cb
	}
	GV = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bJ = *(*int64)(unsafe.Add(a, uint32(c+GV+bc<<3)))
	if bJ == 0 {
		goto cb
	}
	if 18444492273895866367 < uint64(bJ) {
		goto m1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bJ
	goto at
mT:
	lw = aH << 3
	aej = int64(*(*uint8)(unsafe.Add(a, uint32(gb+aH+lw&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aej
	aqE = *(*float64)(unsafe.Add(a, uint32(gb+lw+aH&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aqE
	goto dY
mU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = vq
	goto dY
d2:
	if base.F64_gt(cT, float64(0)) != 0 {
		goto m2
	}
	lx = 0
m3:
	bc = lx
	goto m0
m2:
	lx = -1
	goto m3
d3:
	aen = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aeq
	Fn1714(m, b+12528, b+3568, b+3552)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	aer = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aes
	goto as
m1:
	if bJ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bJ)), float64(2.251799813685248e+15))
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bJ))
	goto at
dZ:
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(rK == 0) == 0 {
		goto m4
	}
	vt = float64(0)
m5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = vt
	goto b9
mW:
	if ej == 0 {
		goto b9
	}
	ae0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ae1
	G3 = Fn2518(m, b+3376)
	a = m.M
	if G3 == 0 {
		goto b9
	}
	goto dZ
m4:
	aqG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	vt = base.F64_convert_i32_u(base.B2i32(rK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aqG) != 0))
	goto m5
d0:
	ae5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ae5
	ae6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae8
	Fn2643(m, b+12528, b+3344, 67016, 1473488)
	a = m.M
	G5 = m.ExcPending
	if G5 != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = rL
	ae9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	afa = *(*int64)(unsafe.Add(a, uint32(l5)))
	afb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = afb
	afc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = afc
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = afa
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ae9
	Fn1713(m, b+12528, b+3328, b+3312, b+3296)
	a = m.M
	G6 = m.ExcPending
	if G6 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hx
	afd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = afd
	if 1 < uint64(hx+-1) {
		goto m6
	}
	vw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	vx = float64(0)
	gd = base.F64_gt(vw, vx) | base.F64_lt(vw, vx) ^ 1
d4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(gd)
	goto ca
mX:
	if hw == 0 {
		goto ca
	}
	ae3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ae4
	G4 = Fn2518(m, b+3360)
	a = m.M
	if G4 == 0 {
		goto ca
	}
	goto d0
m6:
	if base.B2i32(hx == 0) != 0 {
		gd = 1
		goto d4
	}
	afe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aff
	G7 = Fn2518(m, b+3280)
	a = m.M
	gd = base.B2i32(G7 == 0)
	goto d4
d1:
	if Y == 6 {
		goto m7
	}
	G9 = 0
	lz = Fn2512(m, G9, 6)
	a = m.M
	Ha = *(*int32)(unsafe.Add(a, _consts[57]))
	lA = lz + Ha
	*(*int32)(unsafe.Add(a, uint32(lA)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(lA))) = GA + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(lz)
m7:
	afj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = afj
	afk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = afk
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = Z
	rN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Z
	afl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = afn
	afo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = afp
	afq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = afq
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = rN
	afr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aft
	afu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = afu
	Fn869(m, b+12528, b+3248, l1, b+3232, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	Hb = m.ExcPending
	if Hb != 0 {
		goto a
	}
	afv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = afv
	afw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = afw
	aa = 6
	goto y
mY:
	if hy == 0 {
		aa = Y
		goto y
	}
	afh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = afh
	afi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = afi
	G8 = Fn2518(m, b+3264)
	a = m.M
	if G8 == 0 {
		aa = Y
		goto y
	}
	goto d1
e8:
	Hk = int32(*(*uint16)(unsafe.Add(a, uint32(lE))))
	Hl = 0
	Hm = *(*int32)(unsafe.Add(a, _consts[57]))
	Hn = *(*int32)(unsafe.Add(a, _consts[60]))
	Ho = *(*int32)(unsafe.Add(a, uint32(Hm+Hn+dI*24)+8))
	lF = Ho + 8
	ge = cm
	gf = Hk
	dK = dI
	goto e9
aO:
	rR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rR
	goto aP
fb:
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-1))))
	if Hv&4 == 0 {
		S = N
		goto k
	}
	rQ = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if rQ == 5 {
		S = N
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rQ
	Hw = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Hw)
	goto fd
fc:
	if bK&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bK)), float64(2.251799813685248e+15))
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bK))
	goto aP
L:
	afM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = afN
	gi = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gi == 72 {
		goto m8
	}
	if gi != 7 {
		goto m9
	}
	aqK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if ge != base.I32_trunc_sat_f64_u(aqK) {
		goto A
	}
	HC = int32(*(*uint16)(unsafe.Add(a, uint32(lG)+6)))
	if dK != HC {
		goto A
	}
	HD = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	aqL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if HD != base.I32_trunc_sat_f64_u(aqL) {
		goto A
	}
	HE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if HE != HF {
		goto A
	}
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-1))))
	if HG&1 != 0 {
		goto A
	}
	afO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = afO
	afP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = afP
	HH = m.G0
	B = HH - 48
	m.G0 = B
	lH = *(*int32)(unsafe.Add(a, _consts[57]))
	aqM = *(*float64)(unsafe.Add(a, uint32(b+2976)))
	lI = lH + base.I32_trunc_sat_f64_u(aqM)
	HI = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	gj = lH + HI
	HJ = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+6)))
	if HJ != 0 {
		goto na
	}
	lJ = gj + aJ*20
	vC = *(*float64)(unsafe.Add(a, uint32(lJ)+8))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(lJ)+17)))
	if cC != 58 {
		goto nb
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cC
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = vC
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = cC
	rT = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = rT
	*(*int64)(unsafe.Add(a, uint32(B))) = rT
	Fn2622(m, B+32, B)
	a = m.M
	afQ = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = afR
d5:
	m.G0 = B + 48
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = afU
nc:
	agn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ago
	lN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if lN != 72 {
		goto nd
	}
	agp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if agp != 1 {
		goto cc
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(cV, float64(-1)) == 0 {
		goto d6
	}
	if base.F64_lt(cV, float64(4.294967296e+09)) == 0 {
		goto d6
	}
	be = base.I32_trunc_sat_f64_u(cV)
ne:
	if 2147483646 < uint32(be) {
		goto d7
	}
	if base.F64_ne(cV, base.F64_convert_i32_u(be)) != 0 {
		goto d7
	}
	aqP = *(*float64)(unsafe.Add(a, uint32(l4)))
	lP = base.I32_trunc_sat_f64_u(aqP)
	gl = c + lP
	HR = *(*int32)(unsafe.Add(a, uint32(gl)))
	if uint32(HR) <= uint32(be) {
		goto cd
	}
	HS = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	if uint32(HS) <= uint32(be) {
		goto cd
	}
	HT = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	bM = *(*int64)(unsafe.Add(a, uint32(c+HT+be<<3)))
	if bM == 0 {
		goto cd
	}
	if 18444492273895866367 < uint64(bM) {
		goto nf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bM
ce:
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rY
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agJ
	if base.I32_wrap_i64(rY) != 0 {
		goto ng
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = base.F64_convert_i32_u(lP)
	rZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = rZ
	agK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = agK
	Fn1614(m, b+12528, b+2800, be)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	agL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agM
ng:
	agN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = agO
cf:
	agP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = agP
	agQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = agQ
	agR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = agS
	agT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = agT
	agU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = agU
	Fn2643(m, b+12528, b+2784, 67016, 1473560)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = r0
	agV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	agW = *(*int64)(unsafe.Add(a, uint32(l5)))
	agX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = agX
	agY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = agY
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = agW
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = agV
	Fn1713(m, b+12528, b+2768, b+2752, b+2736)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ek
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ek
	if 1 < uint64(ek+-1) {
		goto nh
	}
	vD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	vE = float64(0)
	if base.F64_gt(vD, vE)|base.F64_lt(vD, vE) == 1 {
		goto d8
	}
cg:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hz
	ag5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ag5
	if 1 < uint64(hz+-1) {
		goto ni
	}
	vH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	vI = float64(0)
	if base.F64_gt(vH, vI)|base.F64_lt(vH, vI) == 1 {
		goto d9
	}
ch:
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if 1 < uint64(r7+-1) {
		goto nj
	}
	vL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	vM = float64(0)
	if base.F64_gt(vL, vM)|base.F64_lt(vL, vM) == 1 {
		goto ea
	}
	S = N
	goto k
ff:
	if rS == 0 {
		S = N
		goto k
	}
	afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = afL
	HB = Fn2518(m, b+3040)
	a = m.M
	if HB == 0 {
		S = N
		goto k
	}
	goto L
au:
	agl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = agl
	agm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = agm
	goto nc
av:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rV
	agf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agf
	if base.I32_wrap_i64(rV) != 0 {
		goto nk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = base.F64_convert_i32_u(lM)
	rW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = rW
	agg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = agg
	Fn1614(m, b+12528, b+2992, bd)
	a = m.M
	HQ = m.ExcPending
	if HQ != 0 {
		goto a
	}
	agh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agi
nk:
	agj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = agk
	goto au
ci:
	rU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rU
	goto av
A:
	af9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = agb
	agc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = agc
	Fn1714(m, b+12528, b+2960, b+2944)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	agd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agd
	age = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = age
	goto au
m9:
	if gi&-129 != 67 {
		goto A
	}
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if af2 != 1 {
		goto A
	}
	af3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = af5
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = af6
	Fn1117(m, b+12528, b+2928, b+2912)
	a = m.M
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = af7
	af8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = af8
	goto au
m8:
	afV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if afV != 1 {
		goto A
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(cU, float64(-1)) == 0 {
		goto eb
	}
	if base.F64_lt(cU, float64(4.294967296e+09)) == 0 {
		goto eb
	}
	bd = base.I32_trunc_sat_f64_u(cU)
nl:
	if 2147483646 < uint32(bd) {
		goto ec
	}
	if base.F64_ne(cU, base.F64_convert_i32_u(bd)) != 0 {
		goto ec
	}
	aqO = *(*float64)(unsafe.Add(a, uint32(l5)))
	lM = base.I32_trunc_sat_f64_u(aqO)
	gk = c + lM
	HK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if uint32(HK) <= uint32(bd) {
		goto ci
	}
	HL = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if uint32(HL) <= uint32(bd) {
		goto ci
	}
	HM = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	bL = *(*int64)(unsafe.Add(a, uint32(c+HM+bd<<3)))
	if bL == 0 {
		goto ci
	}
	if 18444492273895866367 < uint64(bL) {
		goto nm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bL
	goto av
na:
	lK = aJ << 3
	afS = int64(*(*uint8)(unsafe.Add(a, uint32(gj+aJ+lK&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = afS
	aqN = *(*float64)(unsafe.Add(a, uint32(gj+lK+aJ&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aqN
	goto d5
nb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = vC
	goto d5
eb:
	if base.F64_gt(cU, float64(0)) != 0 {
		goto nn
	}
	lL = 0
no:
	bd = lL
	goto nl
nn:
	lL = -1
	goto no
ec:
	afW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = afW
	afX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = afX
	afY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = afZ
	Fn1714(m, b+12528, b+3024, b+3008)
	a = m.M
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = af1
	goto au
nm:
	if bL&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bL)), float64(2.251799813685248e+15))
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bL))
	goto av
cd:
	rX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rX
	goto ce
cc:
	agD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = agG
	Fn1714(m, b+12528, b+2864, b+2848)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	agH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = agI
	goto cf
nd:
	if lN&-129 != 67 {
		goto cc
	}
	agw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if agw != 1 {
		goto cc
	}
	agx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = agA
	Fn1117(m, b+12528, b+2896, b+2880)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	agB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = agC
	goto cf
d6:
	if base.F64_gt(cV, float64(0)) != 0 {
		goto np
	}
	lO = 0
nq:
	be = lO
	goto ne
np:
	lO = -1
	goto nq
d7:
	agq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = agq
	agr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = agt
	Fn1714(m, b+12528, b+2832, b+2816)
	a = m.M
	HU = m.ExcPending
	if HU != 0 {
		goto a
	}
	agu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = agv
	goto cf
nf:
	if bM&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bM)), float64(2.251799813685248e+15))
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bM))
	goto ce
d8:
	vF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	vG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if r4 != 1 {
		goto nr
	}
	dL = base.B2i32(r3 != 1) | base.F64_ne(vF, vG)
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(dL)
	goto cg
nh:
	if ek == 0 {
		goto cg
	}
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = agZ
	ag0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ag0
	H0 = Fn2518(m, b+2720)
	a = m.M
	if H0 == 0 {
		goto cg
	}
	goto d8
nr:
	lQ = base.I32_wrap_i64(r3)
	lR = base.I32_wrap_i64(r4)
	if lR&-129 != 67 {
		goto ns
	}
	if lQ&-129 == 67 {
		ag1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ag1
		ag2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ag2
		ag3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ag3
		ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ag4
		H1 = Fn2625(m, b+2704, b+2688)
		a = m.M
		dL = base.B2i32(H1 == 0)
		goto cj
	}
ns:
	if lR != lQ {
		dL = 1
		goto cj
	}
	dL = base.B2i32(base.I32_trunc_sat_f64_u(vF) != base.I32_trunc_sat_f64_u(vG))
	goto cj
d9:
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(r5 == 0) == 0 {
		goto nt
	}
	eG = float64(0)
nu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = eG
	vJ = float64(0)
	if base.F64_gt(eG, vJ)|base.F64_lt(eG, vJ) != 0 {
		goto nv
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(r6 == 0) == 0 {
		goto nw
	}
	vK = float64(0)
nx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = vK
nv:
	ag8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ag8
	ag9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ag9
	goto ch
ni:
	if hz == 0 {
		goto ch
	}
	ag6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ag6
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ag7
	H2 = Fn2518(m, b+2672)
	a = m.M
	if H2 == 0 {
		goto ch
	}
	goto d9
nt:
	aqQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	eG = base.F64_convert_i32_u(base.B2i32(r5 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aqQ) != 0))
	goto nu
nw:
	aqR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	vK = base.F64_convert_i32_u(base.B2i32(r6 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aqR) != 0))
	goto nx
ea:
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ahd
	H4 = Fn2624(m, b+2640, 69488, 8)
	a = m.M
	if H4 != 0 {
		goto ny
	}
	ahe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ahf
	H5 = Fn2624(m, b+2624, 92888, 23)
	a = m.M
	if H5 == 0 {
		goto nz
	}
ny:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if r8 == 0 {
		S = N
		goto k
	}
	if r8 != 7 {
		goto nA
	}
	aqS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(aqS) == 0 {
		S = N
		goto k
	}
nA:
	lS = 72
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(lT<<1)+uint32(_consts[370]))))
	gm = lT * 12
	dM = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[371])))
	H6 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[372])))
	if uint32(H6) <= uint32(dM) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[371]))) = dM + lU
	H7 = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(H7+int32(uint32(dM)>>4)))) = uint8(lS)
	b0 = dM
nC:
	dN = c + b0
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = b0 + 16
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	r9 = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = r9
	sa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = r9
	lV = b + 2608
	aj = *(*float64)(unsafe.Add(a, uint32(lV)))
	sb = *(*int64)(unsafe.Add(a, uint32(lV)+8))
	sc = sb + -1
	if 3 < uint64(sc) {
		goto ck
	}
	switch base.I32_wrap_i64(sc) {
	default:
	case 1, 2:
		goto ck
	case 3:
		goto nD
	}
	sd = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(sd) {
		goto nE
	}
	se = sd
nF:
	el = se
ed:
	Ib = 0
	Ic = *(*int32)(unsafe.Add(a, _consts[57]))
	lZ = Ic + b0
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 1
	if el == 0 {
		goto nG
	}
	sg = el
nH:
	*(*int64)(unsafe.Add(a, uint32(lZ+Ib)+16)) = sg
	ahg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ahh
	l6 = b + 2592
	ak = *(*float64)(unsafe.Add(a, uint32(l6)))
	sh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	si = sh + -1
	if 3 < uint64(si) {
		goto cl
	}
	switch base.I32_wrap_i64(si) {
	default:
	case 1, 2:
		goto cl
	case 3:
		goto nI
	}
	sj = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(sj) {
		goto nJ
	}
	sk = sj
nK:
	em = sk
ee:
	If = *(*int32)(unsafe.Add(a, _consts[57]))
	ma = If + b0
	*(*int32)(unsafe.Add(a, uint32(ma))) = 2
	if em == 0 {
		goto nL
	}
	sm = em
nM:
	*(*int64)(unsafe.Add(a, uint32(ma+8)+16)) = sm
	*(*int32)(unsafe.Add(a, uint32(dN))) = 2
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = aW
	sn = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = sn
	so = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = so
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = base.F64_convert_i32_u(b0)
	sp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = sp
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = so
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = sp
	ahi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ahi
	Fn798(m, b+12528, b+2576, b+2560, b+2544, b+2528)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = sr
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = O
	Fn1015(m, b+11104, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	Ih = m.ExcPending
	if Ih != 0 {
		goto a
	}
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ahj
	ahk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ahk
	Fn2530(m, b+2448)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
nj:
	if r7 == 0 {
		S = N
		goto k
	}
	aha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aha
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ahb
	H3 = Fn2518(m, b+2656)
	a = m.M
	if H3 == 0 {
		S = N
		goto k
	}
	goto ea
nz:
	if N == 6 {
		goto nN
	}
	Ij = 0
	mb = Fn2512(m, Ij, 6)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[57]))
	mc = mb + Ik
	*(*int32)(unsafe.Add(a, uint32(mc)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mc))) = Hr + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(mb)
nN:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = aX
	ahl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ahm
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aX
	ahn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ahn
	aho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aho
	ahp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ahp
	ahq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ahq
	ahr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ahr
	ahs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ahs
	aht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aht
	ahu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ahv
	ahw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ahw
	ahx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ahy
	Fn869(m, b+12528, b+2432, l1, b+2416, b+2400, b+2384, b+2368, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	S = 6
	goto k
nB:
	H8 = Fn2534(m, lU, lS)
	a = m.M
	b0 = H8
	goto nC
ck:
	el = sb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto ed
nD:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto nO
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto ck
	}
nO:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto ef
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto ef
	}
	lY = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
nP:
	el = base.I64_extend_i32_u(lY) | -2212217395085312
	goto ed
nE:
	se = 9221120237041090560
	goto nF
ef:
	H9 = 0
	lW = Fn2512(m, H9, 4)
	a = m.M
	Ia = *(*int32)(unsafe.Add(a, _consts[57]))
	gn = lW + Ia
	sf = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(gn)+8)) = sf
	*(*int32)(unsafe.Add(a, uint32(gn))) = base.F64_lt(aj, float64(0))
	if uint64(sf) < 4294967296 {
		goto nQ
	}
	lX = 2
nR:
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = lX
	lY = lW
	goto nP
nQ:
	lX = 1
	goto nR
nG:
	sg = -2243003720663040
	goto nH
cl:
	em = sh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto ee
nI:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto nS
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto cl
	}
nS:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto eg
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto eg
	}
	l9 = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
nT:
	em = base.I64_extend_i32_u(l9) | -2212217395085312
	goto ee
nJ:
	sk = 9221120237041090560
	goto nK
eg:
	Id = 0
	l7 = Fn2512(m, Id, 4)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[57]))
	gp = l7 + Ie
	sl = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = sl
	*(*int32)(unsafe.Add(a, uint32(gp))) = base.F64_lt(ak, float64(0))
	if uint64(sl) < 4294967296 {
		goto nU
	}
	l8 = 2
nV:
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = l8
	l9 = l7
	goto nT
nU:
	l8 = 1
	goto nV
nL:
	sm = -2243003720663040
	goto nM
cQ:
	st = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = st
	ahD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ahD
	mg = 0
	if base.I32_wrap_i64(st) != 7 {
		dP = mg
		goto cm
	}
	aqT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cn = base.I32_trunc_sat_f64_u(aqT)
	mh = i + cn
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(mh)+6)))
	if dO == 0 {
		dP = cn
		goto cm
	}
	ahE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ahF
	Iq = Fn1189(m, b+2192)
	a = m.M
	Ir = m.ExcPending
	if Ir != 0 {
		goto a
	}
	if Iq != 0 {
		dP = cn
		goto cm
	}
	Is = 0
	It = *(*int32)(unsafe.Add(a, _consts[57]))
	Iu = *(*int32)(unsafe.Add(a, _consts[60]))
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(It+Iu+dO*24)+22)))
	if Iv == 0 {
		goto nW
	}
	dP = cn
cm:
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ahG
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ahH
	Fn1036(m, b+12528, b+2176)
	a = m.M
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	ahI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ahJ
	aqU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	mi = base.I32_trunc_sat_f64_u(aqU)
	Ix = *(*int32)(unsafe.Add(a, uint32(i+mi)))
	mj = mi
	gq = mg
	gr = dP
	dQ = 65536
	gs = Ix
nX:
	ID = *(*int32)(unsafe.Add(a, _consts[63]))
	if gs == 0 {
		mu = gq
		goto nY
	}
	gt = i + mj
	mk = i + gr
	ml = 0
	aK = ml
	dR = gq
	gu = ml
nZ:
	if dQ != 65536 {
		goto n0
	}
	IE = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(IE) <= uint32(aK) {
		goto cn
	}
	IF = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	if uint32(IF) <= uint32(aK) {
		goto cn
	}
	IG = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	bN = *(*int64)(unsafe.Add(a, uint32(i+(gu+IG))))
	if bN == 0 {
		goto cn
	}
	if 18444492273895866367 < uint64(bN) {
		goto n1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bN
co:
	ahK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ahK
	ahL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ahL
n2:
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(mk)+6)))
	if dQ == IJ {
		goto aw
	}
	IK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if IK != 7 {
		goto n3
	}
	IL = *(*int32)(unsafe.Add(a, _consts[63]))
	if IL == ID {
		goto aw
	}
n3:
	ahM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ahO
	ahP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ahP
	Fn1554(m, b+10992, b+2160, b+2144)
	a = m.M
	IM = m.ExcPending
	if IM != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141])))
	if 1 < uint64(sw+-1) {
		goto n4
	}
	vP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	vQ = float64(0)
	if base.F64_gt(vP, vQ)|base.F64_lt(vP, vQ) == 1 {
		goto aw
	}
B:
	ms = dR + 12
	mt = aK + 1
	if gs != mt {
		aK = mt
		dR = ms
		gu = gu + 8
		goto nZ
	}
	mu = ms
nY:
	sG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sG
	ajc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ajc
	if base.I32_wrap_i64(sG) != 7 {
		dT = 0
		goto cp
	}
	aq1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	co = base.I32_trunc_sat_f64_u(aq1)
	mv = i + co
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(mv)+6)))
	if dS == 0 {
		dT = co
		goto cp
	}
	ajd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ajd
	aje = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aje
	Jd = Fn1189(m, b+1696)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	if Jd != 0 {
		dT = co
		goto cp
	}
	Jf = 0
	Jg = *(*int32)(unsafe.Add(a, _consts[57]))
	Jh = *(*int32)(unsafe.Add(a, _consts[60]))
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(Jg+Jh+dS*24)+22)))
	if Ji == 0 {
		goto n5
	}
	dT = co
cp:
	ajf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ajg
	Fn1036(m, b+12528, b+1680)
	a = m.M
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	ajh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ajh
	aji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aji
	aq2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Jk = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aq2))))
	mw = mu
	gB = Jk
	dU = 65536
	gC = dT
n6:
	Jq = *(*int32)(unsafe.Add(a, _consts[63]))
	if gB == 0 {
		goto i
	}
	mx = i + gC
	aL = mw + i + 9
	aM = 0
	gD = i
n7:
	if dU != 65536 {
		goto n8
	}
	aq3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gE = i + base.I32_trunc_sat_f64_u(aq3)
	Jr = *(*int32)(unsafe.Add(a, uint32(gE)))
	if uint32(Jr) <= uint32(aM) {
		goto cq
	}
	Js = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	if uint32(Js) <= uint32(aM) {
		goto cq
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	bP = *(*int64)(unsafe.Add(a, uint32(gD+Jt)))
	if bP == 0 {
		goto cq
	}
	if 18444492273895866367 < uint64(bP) {
		goto n9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bP
cr:
	ajj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ajk
oa:
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32(mx)+6)))
	if dU == Jw {
		goto ax
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Jx != 7 {
		goto ob
	}
	Jy = *(*int32)(unsafe.Add(a, _consts[63]))
	if Jy == Jq {
		goto ax
	}
ob:
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ajm
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ajo
	Fn1554(m, b+10944, b+1664, b+1648)
	a = m.M
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	if 1 < uint64(sJ+-1) {
		goto oc
	}
	v1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	v2 = float64(0)
	if base.F64_gt(v1, v2)|base.F64_lt(v1, v2) == 1 {
		goto ax
	}
I:
	mK = aM + 1
	if gB != mK {
		aL = aL + 12
		aM = mK
		gD = gD + 8
		goto n7
	}
	goto i
eR:
	if ss == 0 {
		In = *(*int32)(unsafe.Add(a, _consts[57]))
		e = In
		goto p
	}
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ahB
	ahC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ahC
	Io = 0
	mf = *(*int32)(unsafe.Add(a, _consts[57]))
	Ip = Fn2518(m, b+2208)
	a = m.M
	if Ip == Io {
		e = mf
		goto p
	}
	i = mf
	goto cQ
nW:
	Iy = int32(*(*uint16)(unsafe.Add(a, uint32(mh))))
	Iz = 0
	IA = *(*int32)(unsafe.Add(a, _consts[57]))
	IB = *(*int32)(unsafe.Add(a, _consts[60]))
	IC = *(*int32)(unsafe.Add(a, uint32(IA+IB+dO*24)+8))
	mj = 0
	gq = IC + 8
	gr = cn
	dQ = dO
	gs = Iy
	goto nX
cn:
	sv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sv
	goto co
n0:
	gv = i + dR
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(gv+8))))
	if IH&4 == 0 {
		goto B
	}
	su = int64(*(*uint8)(unsafe.Add(a, uint32(gv+9))))
	if su == 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = su
	II = *(*int32)(unsafe.Add(a, uint32(gv+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(II)
	goto n2
n1:
	if bN&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bN)), float64(2.251799813685248e+15))
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bN))
	goto co
aw:
	ahS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ahS
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ahT
	gw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gw == 72 {
		goto od
	}
	if gw != 7 {
		goto oe
	}
	aqV = *(*float64)(unsafe.Add(a, uint32(l4)))
	if gr != base.I32_trunc_sat_f64_u(aqV) {
		goto C
	}
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(mk)+6)))
	if dQ != IO {
		goto C
	}
	gx = i + dR
	IP = *(*int32)(unsafe.Add(a, uint32(gx+4)))
	aqW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if IP != base.I32_trunc_sat_f64_u(aqW) {
		goto C
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(gx+9))))
	if IQ != IR {
		goto C
	}
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(gx+8))))
	if IS&1 != 0 {
		goto C
	}
	ahU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ahU
	ahV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ahV
	IT = m.G0
	C = IT - 48
	m.G0 = C
	mm = *(*int32)(unsafe.Add(a, _consts[57]))
	aqX = *(*float64)(unsafe.Add(a, uint32(b+2064)))
	mn = mm + base.I32_trunc_sat_f64_u(aqX)
	IU = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	gy = mm + IU
	IV = int32(*(*uint16)(unsafe.Add(a, uint32(mn)+6)))
	if IV != 0 {
		goto of
	}
	mo = gy + aK*20
	vR = *(*float64)(unsafe.Add(a, uint32(mo)+8))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(mo)+17)))
	if cD != 58 {
		goto og
	}
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cD
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = vR
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = cD
	sx = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = sx
	*(*int64)(unsafe.Add(a, uint32(C))) = sx
	Fn2622(m, C+32, C)
	a = m.M
	ahW = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ahX
eh:
	m.G0 = C + 48
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ah0
oh:
	ait = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ait
	aiu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aiv
	aiw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aiw
	aix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aix
	aiy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aiy
	Fn2643(m, b+12528, b+1984, 67016, 1473632)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = sB
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aiz
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aiC
	Fn1713(m, b+12528, b+1968, b+1952, b+1936)
	a = m.M
	I4 = m.ExcPending
	if I4 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = en
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = en
	if 1 < uint64(en+-1) {
		goto oi
	}
	vS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	vT = float64(0)
	if base.F64_gt(vS, vT)|base.F64_lt(vS, vT) == 1 {
		goto ei
	}
cs:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hA
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aiF
	if 1 < uint64(hA+-1) {
		goto oj
	}
	vV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	vW = float64(0)
	if base.F64_gt(vV, vW)|base.F64_lt(vV, vW) == 1 {
		goto ej
	}
ct:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hC
	aiT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aiT
	if 1 < uint64(hC+-1) {
		goto ok
	}
	vZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	v0 = float64(0)
	if base.F64_gt(vZ, v0)|base.F64_lt(vZ, v0) == 1 {
		goto ek
	}
	goto B
n4:
	if sw == 0 {
		goto B
	}
	ahQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ahQ
	ahR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ahR
	IN = Fn2518(m, b+2128)
	a = m.M
	if IN == 0 {
		goto B
	}
	goto aw
ay:
	air = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = air
	ais = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ais
	goto oh
az:
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sz
	ail = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ail
	if base.I32_wrap_i64(sz) != 0 {
		goto ol
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = base.F64_convert_i32_u(mr)
	sA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = sA
	aim = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aim
	Fn1614(m, b+12528, b+2080, bf)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	ain = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ain
	aio = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aio
ol:
	aip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aiq
	goto ay
cu:
	sy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sy
	goto az
C:
	aif = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aif
	aig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aig
	aih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aii
	Fn1714(m, b+12528, b+2048, b+2032)
	a = m.M
	I1 = m.ExcPending
	if I1 != 0 {
		goto a
	}
	aij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aij
	aik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aik
	goto ay
oe:
	if gw&-129 != 67 {
		goto C
	}
	ah8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if ah8 != 1 {
		goto C
	}
	ah9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ah9
	aia = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aib
	aic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aic
	Fn1117(m, b+12528, b+2016, b+2000)
	a = m.M
	I0 = m.ExcPending
	if I0 != 0 {
		goto a
	}
	aid = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aid
	aie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aie
	goto ay
od:
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if ah1 != 1 {
		goto C
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if base.F64_gt(cW, float64(-1)) == 0 {
		goto el
	}
	if base.F64_lt(cW, float64(4.294967296e+09)) == 0 {
		goto el
	}
	bf = base.I32_trunc_sat_f64_u(cW)
om:
	if 2147483646 < uint32(bf) {
		goto em
	}
	if base.F64_ne(cW, base.F64_convert_i32_u(bf)) != 0 {
		goto em
	}
	aqZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	mr = base.I32_trunc_sat_f64_u(aqZ)
	gz = i + mr
	IW = *(*int32)(unsafe.Add(a, uint32(gz)))
	if uint32(IW) <= uint32(bf) {
		goto cu
	}
	IX = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	if uint32(IX) <= uint32(bf) {
		goto cu
	}
	IY = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	bO = *(*int64)(unsafe.Add(a, uint32(i+IY+bf<<3)))
	if bO == 0 {
		goto cu
	}
	if 18444492273895866367 < uint64(bO) {
		goto on
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bO
	goto az
of:
	mp = aK << 3
	ahY = int64(*(*uint8)(unsafe.Add(a, uint32(gy+aK+mp&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ahY
	aqY = *(*float64)(unsafe.Add(a, uint32(gy+mp+aK&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aqY
	goto eh
og:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = vR
	goto eh
el:
	if base.F64_gt(cW, float64(0)) != 0 {
		goto oo
	}
	mq = 0
op:
	bf = mq
	goto om
oo:
	mq = -1
	goto op
em:
	ah2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ah2
	ah3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ah3
	ah4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ah5
	Fn1714(m, b+12528, b+2112, b+2096)
	a = m.M
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	ah6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah6
	ah7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ah7
	goto ay
on:
	if bO&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bO)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bO))
	goto az
ei:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	aq0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if I6|base.I32_trunc_sat_f64_u(aq0) != 0 {
		goto oq
	}
	vU = float64(0)
or:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = vU
	goto cs
oi:
	if en == 0 {
		goto cs
	}
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aiE
	I5 = Fn2518(m, b+1920)
	a = m.M
	if I5 == 0 {
		goto cs
	}
	goto ei
oq:
	vU = float64(1)
	goto or
ej:
	aiI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aiI
	aiJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aiL
	Fn2643(m, b+12528, b+1888, 67016, 1473704)
	a = m.M
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sF
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = sF
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = sE
	aiM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aiN = *(*int64)(unsafe.Add(a, uint32(l5)))
	aiO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aiP
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aiN
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aiM
	Fn1713(m, b+12528, b+1872, b+1856, b+1840)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hB
	aiQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aiQ
	if 1 < uint64(hB+-1) {
		goto os
	}
	vX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	vY = float64(0)
	gA = base.F64_gt(vX, vY) | base.F64_lt(vX, vY) ^ 1
en:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(gA)
	goto ct
oj:
	if hA == 0 {
		goto ct
	}
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aiH
	I7 = Fn2518(m, b+1904)
	a = m.M
	if I7 == 0 {
		goto ct
	}
	goto ej
os:
	if base.B2i32(hB == 0) != 0 {
		gA = 1
		goto en
	}
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aiS
	Ja = Fn2518(m, b+1824)
	a = m.M
	gA = base.B2i32(Ja == 0)
	goto en
ek:
	aiW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aiW
	aiX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aiX
	aiY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aiZ
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = eo
	ai0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai0
	ai1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ai1
	ai2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ai2
	ai3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ai3
	ai4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ai5
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eo
	ai6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ai6
	ai7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ai7
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ai8
	ai9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ai9
	Fn870(m, b+12528, l1, b+1792, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	Jc = m.ExcPending
	if Jc != 0 {
		goto a
	}
	aja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ajb
	goto B
ok:
	if hC == 0 {
		goto B
	}
	aiU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aiU
	aiV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aiV
	Jb = Fn2518(m, b+1808)
	a = m.M
	if Jb == 0 {
		goto B
	}
	goto ek
n5:
	Jl = int32(*(*uint16)(unsafe.Add(a, uint32(mv))))
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[57]))
	Jo = *(*int32)(unsafe.Add(a, _consts[60]))
	Jp = *(*int32)(unsafe.Add(a, uint32(Jn+Jo+dS*24)+8))
	mw = Jp + 8
	gB = Jl
	dU = dS
	gC = co
	goto n6
cq:
	sI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sI
	goto cr
n8:
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-1))))
	if Ju&4 == 0 {
		goto I
	}
	sH = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if sH == 5 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sH
	Jv = *(*int32)(unsafe.Add(a, uint32(aL+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Jv)
	goto oa
n9:
	if bP&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bP)), float64(2.251799813685248e+15))
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bP))
	goto cr
ax:
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ajs
	gF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gF == 72 {
		goto ot
	}
	if gF != 7 {
		goto ou
	}
	aq4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if gC != base.I32_trunc_sat_f64_u(aq4) {
		goto D
	}
	JB = int32(*(*uint16)(unsafe.Add(a, uint32(mx)+6)))
	if dU != JB {
		goto D
	}
	JC = *(*int32)(unsafe.Add(a, uint32(aL+-5)))
	aq5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if JC != base.I32_trunc_sat_f64_u(aq5) {
		goto D
	}
	JD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if JD != JE {
		goto D
	}
	JF = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-1))))
	if JF&1 != 0 {
		goto D
	}
	ajt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ajt
	aju = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aju
	JG = m.G0
	D = JG - 48
	m.G0 = D
	my = *(*int32)(unsafe.Add(a, _consts[57]))
	aq6 = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	mz = my + base.I32_trunc_sat_f64_u(aq6)
	JH = *(*int32)(unsafe.Add(a, uint32(mz)+12))
	gG = my + JH
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(mz)+6)))
	if JI != 0 {
		goto ov
	}
	mA = gG + aM*20
	v3 = *(*float64)(unsafe.Add(a, uint32(mA)+8))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(mA)+17)))
	if cE != 58 {
		goto ow
	}
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cE
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = v3
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = cE
	sK = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = sK
	*(*int64)(unsafe.Add(a, uint32(D))) = sK
	Fn2622(m, D+32, D)
	a = m.M
	ajv = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ajv
	ajw = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ajw
eo:
	m.G0 = D + 48
	ajy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ajy
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ajz
ox:
	aj2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj3
	mE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if mE != 72 {
		goto oy
	}
	aj4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if aj4 != 1 {
		goto cv
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_gt(cY, float64(-1)) == 0 {
		goto ep
	}
	if base.F64_lt(cY, float64(4.294967296e+09)) == 0 {
		goto ep
	}
	bh = base.I32_trunc_sat_f64_u(cY)
oz:
	if 2147483646 < uint32(bh) {
		goto eq
	}
	if base.F64_ne(cY, base.F64_convert_i32_u(bh)) != 0 {
		goto eq
	}
	aq9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	mG = base.I32_trunc_sat_f64_u(aq9)
	gI = i + mG
	JQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if uint32(JQ) <= uint32(bh) {
		goto cw
	}
	JR = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	if uint32(JR) <= uint32(bh) {
		goto cw
	}
	JS = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	bR = *(*int64)(unsafe.Add(a, uint32(i+JS+bh<<3)))
	if bR == 0 {
		goto cw
	}
	if 18444492273895866367 < uint64(bR) {
		goto oA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bR
cx:
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sP
	ako = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ako
	if base.I32_wrap_i64(sP) != 0 {
		goto oB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = base.F64_convert_i32_u(mG)
	sQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = sQ
	akp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = akp
	Fn1614(m, b+12528, b+1392, bh)
	a = m.M
	JW = m.ExcPending
	if JW != 0 {
		goto a
	}
	akq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = akq
	akr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = akr
oB:
	aks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aks
	akt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = akt
cy:
	aku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = akx
	aky = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = akz
	Fn2643(m, b+12528, b+1376, 67016, 1473776)
	a = m.M
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sS
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = sR
	akA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	akB = *(*int64)(unsafe.Add(a, uint32(l5)))
	akC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = akD
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = akB
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = akA
	Fn1713(m, b+12528, b+1360, b+1344, b+1328)
	a = m.M
	JY = m.ExcPending
	if JY != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hD
	akE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = akE
	if 1 < uint64(hD+-1) {
		goto oC
	}
	v4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	v5 = float64(0)
	gJ = base.F64_gt(v4, v5) | base.F64_lt(v4, v5) ^ 1
er:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	hO = base.F64_convert_i32_u(gJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hO
	v6 = float64(0)
	if base.F64_gt(hO, v6)|base.F64_lt(hO, v6) != 0 {
		goto oD
	}
	v7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	v8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if sU != 1 {
		goto oE
	}
	dV = base.B2i32(sT == 1) & base.F64_eq(v7, v8)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_s(dV)
oD:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hE
	akL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = akL
	if 1 < uint64(hE+-1) {
		goto oF
	}
	v9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	wa = float64(0)
	if base.F64_gt(v9, wa)|base.F64_lt(v9, wa) != 1 {
		goto cA
	}
es:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hF
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = akQ
	if 1 < uint64(hF+-1) {
		goto oG
	}
	wd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	we = float64(0)
	if base.F64_gt(wd, we)|base.F64_lt(wd, we) != 1 {
		goto cB
	}
	goto I
oc:
	if sJ == 0 {
		goto I
	}
	ajp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ajp
	ajq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ajq
	JA = Fn2518(m, b+1632)
	a = m.M
	if JA == 0 {
		goto I
	}
	goto ax
aA:
	aj0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj0
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj1
	goto ox
aB:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sM
	ajU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ajU
	if base.I32_wrap_i64(sM) != 0 {
		goto oH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = base.F64_convert_i32_u(mD)
	sN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = sN
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ajV
	Fn1614(m, b+12528, b+1584, bg)
	a = m.M
	JP = m.ExcPending
	if JP != 0 {
		goto a
	}
	ajW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ajW
	ajX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ajX
oH:
	ajY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ajZ
	goto aA
cC:
	sL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sL
	goto aB
D:
	ajO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ajQ
	ajR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ajR
	Fn1714(m, b+12528, b+1552, b+1536)
	a = m.M
	JO = m.ExcPending
	if JO != 0 {
		goto a
	}
	ajS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ajS
	ajT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ajT
	goto aA
ou:
	if gF&-129 != 67 {
		goto D
	}
	ajH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ajH != 1 {
		goto D
	}
	ajI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ajL
	Fn1117(m, b+12528, b+1520, b+1504)
	a = m.M
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
	ajM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ajN
	goto aA
ot:
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ajA != 1 {
		goto D
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_gt(cX, float64(-1)) == 0 {
		goto et
	}
	if base.F64_lt(cX, float64(4.294967296e+09)) == 0 {
		goto et
	}
	bg = base.I32_trunc_sat_f64_u(cX)
oI:
	if 2147483646 < uint32(bg) {
		goto eu
	}
	if base.F64_ne(cX, base.F64_convert_i32_u(bg)) != 0 {
		goto eu
	}
	aq8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	mD = base.I32_trunc_sat_f64_u(aq8)
	gH = i + mD
	JJ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if uint32(JJ) <= uint32(bg) {
		goto cC
	}
	JK = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	if uint32(JK) <= uint32(bg) {
		goto cC
	}
	JL = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bQ = *(*int64)(unsafe.Add(a, uint32(i+JL+bg<<3)))
	if bQ == 0 {
		goto cC
	}
	if 18444492273895866367 < uint64(bQ) {
		goto oJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bQ
	goto aB
ov:
	mB = aM << 3
	ajx = int64(*(*uint8)(unsafe.Add(a, uint32(gG+aM+mB&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ajx
	aq7 = *(*float64)(unsafe.Add(a, uint32(gG+mB+aM&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aq7
	goto eo
ow:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = v3
	goto eo
et:
	if base.F64_gt(cX, float64(0)) != 0 {
		goto oK
	}
	mC = 0
oL:
	bg = mC
	goto oI
oK:
	mC = -1
	goto oL
eu:
	ajB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ajE
	Fn1714(m, b+12528, b+1616, b+1600)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	ajF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ajG
	goto aA
oJ:
	if bQ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bQ)), float64(2.251799813685248e+15))
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bQ))
	goto aB
cw:
	sO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sO
	goto cx
cv:
	aki = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aki
	akj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = akj
	akk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = akk
	akl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = akl
	Fn1714(m, b+12528, b+1456, b+1440)
	a = m.M
	JV = m.ExcPending
	if JV != 0 {
		goto a
	}
	akm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = akm
	akn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = akn
	goto cy
oy:
	if mE&-129 != 67 {
		goto cv
	}
	akb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if akb != 1 {
		goto cv
	}
	akc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = akc
	akd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = akd
	ake = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ake
	akf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = akf
	Fn1117(m, b+12528, b+1488, b+1472)
	a = m.M
	JU = m.ExcPending
	if JU != 0 {
		goto a
	}
	akg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = akg
	akh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = akh
	goto cy
ep:
	if base.F64_gt(cY, float64(0)) != 0 {
		goto oM
	}
	mF = 0
oN:
	bh = mF
	goto oz
oM:
	mF = -1
	goto oN
eq:
	aj5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aj5
	aj6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aj6
	aj7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aj7
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aj8
	Fn1714(m, b+12528, b+1424, b+1408)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	aj9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aj9
	aka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aka
	goto cy
oA:
	if bR&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bR)), float64(2.251799813685248e+15))
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bR))
	goto cx
oC:
	if base.B2i32(hD == 0) != 0 {
		gJ = 1
		goto er
	}
	akF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = akF
	akG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = akG
	JZ = Fn2518(m, b+1312)
	a = m.M
	gJ = base.B2i32(JZ == 0)
	goto er
oE:
	mH = base.I32_wrap_i64(sT)
	mI = base.I32_wrap_i64(sU)
	if mI&-129 != 67 {
		goto oO
	}
	if mH&-129 == 67 {
		akH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = akH
		akI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = akI
		akJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = akJ
		akK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = akK
		J0 = Fn2625(m, b+1296, b+1280)
		a = m.M
		dV = J0
		goto cz
	}
oO:
	if mI != mH {
		dV = 0
		goto cz
	}
	dV = base.B2i32(base.I32_trunc_sat_f64_u(v7) == base.I32_trunc_sat_f64_u(v8))
	goto cz
cA:
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if J2 == 0 {
		goto oP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
ev:
	akO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = akP
	goto es
oF:
	if hE == 0 {
		goto cA
	}
	akM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = akM
	akN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = akN
	J1 = Fn2518(m, b+1264)
	a = m.M
	if J1 != 0 {
		goto es
	}
	goto cA
oP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	ara = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	mJ = base.I32_trunc_sat_f64_u(ara)
	if mJ != 0 {
		goto oQ
	}
	wb = float64(1)
oR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = wb
	if mJ != 0 {
		goto ev
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	arb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if J3|base.I32_trunc_sat_f64_u(arb) != 0 {
		goto oS
	}
	wc = float64(1)
oT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = wc
	goto ev
oQ:
	wb = float64(0)
	goto oR
oS:
	wc = float64(0)
	goto oT
cB:
	akT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = akT
	akU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = akU
	akV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	akW = *(*int64)(unsafe.Add(a, uint32(l3)))
	akX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = akX
	akY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = akZ
	ak0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = akW
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = akV
	ak1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ak1
	ak2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ak3
	ak4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak4
	Fn870(m, b+12528, l1, b+1232, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	ak5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ak5
	ak6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ak6
	goto I
oG:
	if hF == 0 {
		goto cB
	}
	akR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = akR
	akS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = akS
	J4 = Fn2518(m, b+1248)
	a = m.M
	if J4 != 0 {
		goto I
	}
	goto cB
eS:
	Ke = int32(*(*uint16)(unsafe.Add(a, uint32(mM))))
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[57]))
	Kh = *(*int32)(unsafe.Add(a, _consts[60]))
	Ki = *(*int32)(unsafe.Add(a, uint32(Kg+Kh+dW*24)+8))
	mO = 0
	gK = Ki + 8
	gL = cp
	dY = dW
	gM = Ke
	goto eT
eU:
	gN = e + mO
	mP = e + gL
	mQ = 0
	Kk = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = mQ
	dZ = gK
	gO = mQ
	ab = 0
oU:
	if dY != 65536 {
		goto oV
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(gN)))
	if uint32(Kl) <= uint32(aN) {
		goto cD
	}
	Km = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if uint32(Km) <= uint32(aN) {
		goto cD
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	bS = *(*int64)(unsafe.Add(a, uint32(e+(gO+Kn))))
	if bS == 0 {
		goto cD
	}
	if 18444492273895866367 < uint64(bS) {
		goto oW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bS
cE:
	ale = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ale
	alf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = alf
oX:
	Kq = int32(*(*uint16)(unsafe.Add(a, uint32(mP)+6)))
	if dY == Kq {
		goto aC
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if Kr != 7 {
		goto oY
	}
	Ks = *(*int32)(unsafe.Add(a, _consts[63]))
	if Ks == Kj {
		goto aC
	}
oY:
	alg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = alg
	alh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = alh
	ali = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = alj
	Fn1554(m, b+10896, b+1104, b+1088)
	a = m.M
	Kt = m.ExcPending
	if Kt != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	if 1 < uint64(sY+-1) {
		goto oZ
	}
	wf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
	wg = float64(0)
	if base.F64_gt(wf, wg)|base.F64_lt(wf, wg) == 1 {
		goto aC
	}
	ad = ab
E:
	mZ = dZ + 12
	m0 = aN + 1
	if gM != m0 {
		aN = m0
		dZ = mZ
		gO = gO + 8
		ab = ad
		goto oU
	}
	m1 = mZ
	ta = ad
	goto eV
cD:
	sX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sX
	goto cE
oV:
	gP = e + dZ
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(gP+8))))
	if Ko&4 == 0 {
		ad = ab
		goto E
	}
	sW = int64(*(*uint8)(unsafe.Add(a, uint32(gP+9))))
	if sW == 5 {
		ad = ab
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sW
	Kp = *(*int32)(unsafe.Add(a, uint32(gP+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Kp)
	goto oX
oW:
	if bS&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bS)), float64(2.251799813685248e+15))
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bS))
	goto cE
aC:
	alm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = alm
	aln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aln
	gQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gQ == 72 {
		goto o0
	}
	if gQ != 7 {
		goto o1
	}
	are = *(*float64)(unsafe.Add(a, uint32(l4)))
	if gL != base.I32_trunc_sat_f64_u(are) {
		goto F
	}
	Kv = int32(*(*uint16)(unsafe.Add(a, uint32(mP)+6)))
	if dY != Kv {
		goto F
	}
	gR = e + dZ
	Kw = *(*int32)(unsafe.Add(a, uint32(gR+4)))
	arf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if Kw != base.I32_trunc_sat_f64_u(arf) {
		goto F
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(gR+9))))
	if Kx != Ky {
		goto F
	}
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(gR+8))))
	if Kz&1 != 0 {
		goto F
	}
	alo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = alo
	alp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = alp
	KA = m.G0
	E = KA - 48
	m.G0 = E
	mR = *(*int32)(unsafe.Add(a, _consts[57]))
	arg = *(*float64)(unsafe.Add(a, uint32(b+1008)))
	mS = mR + base.I32_trunc_sat_f64_u(arg)
	KB = *(*int32)(unsafe.Add(a, uint32(mS)+12))
	gS = mR + KB
	KC = int32(*(*uint16)(unsafe.Add(a, uint32(mS)+6)))
	if KC != 0 {
		goto o2
	}
	mT = gS + aN*20
	wh = *(*float64)(unsafe.Add(a, uint32(mT)+8))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(mT)+17)))
	if cF != 58 {
		goto o3
	}
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cF
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = wh
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = cF
	sZ = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = sZ
	*(*int64)(unsafe.Add(a, uint32(E))) = sZ
	Fn2622(m, E+32, E)
	a = m.M
	alq = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = alq
	alr = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = alr
ew:
	m.G0 = E + 48
	alt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = alt
	alu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = alu
o4:
	alX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = alX
	alY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = alY
	alZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = alZ
	al0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = al0
	al1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al2
	Fn2643(m, b+12528, b+928, 67016, 1473848)
	a = m.M
	KK = m.ExcPending
	if KK != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s3
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = al3
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al4
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = al5
	al6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = al6
	Fn1713(m, b+12528, b+912, b+896, b+880)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ep
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ep
	if 1 < uint64(ep+-1) {
		goto o5
	}
	wi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	wj = float64(0)
	if base.F64_gt(wi, wj)|base.F64_lt(wi, wj) == 1 {
		goto ex
	}
cF:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hG
	al9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al9
	if 1 < uint64(hG+-1) {
		goto o6
	}
	wl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	wm = float64(0)
	if base.F64_gt(wl, wm)|base.F64_lt(wl, wm) == 1 {
		goto ey
	}
cG:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hI
	amn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = amn
	if 1 < uint64(hI+-1) {
		goto o7
	}
	wp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	wq = float64(0)
	if base.F64_gt(wp, wq)|base.F64_lt(wp, wq) == 1 {
		goto ez
	}
	ad = ab
	goto E
oZ:
	if sY == 0 {
		ad = ab
		goto E
	}
	alk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = alk
	all = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = all
	Ku = Fn2518(m, b+1072)
	a = m.M
	if Ku == 0 {
		ad = ab
		goto E
	}
	goto aC
aD:
	alV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = alV
	alW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = alW
	goto o4
aE:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = s1
	alP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = alP
	if base.I32_wrap_i64(s1) != 0 {
		goto o8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = base.F64_convert_i32_u(mW)
	s2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s2
	alQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = alQ
	Fn1614(m, b+12528, b+1024, bi)
	a = m.M
	KJ = m.ExcPending
	if KJ != 0 {
		goto a
	}
	alR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = alR
	alS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = alS
o8:
	alT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = alU
	goto aD
cH:
	s0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = s0
	goto aE
F:
	alJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = alJ
	alK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = alK
	alL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = alL
	alM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = alM
	Fn1714(m, b+12528, b+992, b+976)
	a = m.M
	KI = m.ExcPending
	if KI != 0 {
		goto a
	}
	alN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = alN
	alO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = alO
	goto aD
o1:
	if gQ&-129 != 67 {
		goto F
	}
	alC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if alC != 1 {
		goto F
	}
	alD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = alD
	alE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = alE
	alF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = alF
	alG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = alG
	Fn1117(m, b+12528, b+960, b+944)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	alH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = alH
	alI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = alI
	goto aD
o0:
	alv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if alv != 1 {
		goto F
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if base.F64_gt(cZ, float64(-1)) == 0 {
		goto eA
	}
	if base.F64_lt(cZ, float64(4.294967296e+09)) == 0 {
		goto eA
	}
	bi = base.I32_trunc_sat_f64_u(cZ)
o9:
	if 2147483646 < uint32(bi) {
		goto eB
	}
	if base.F64_ne(cZ, base.F64_convert_i32_u(bi)) != 0 {
		goto eB
	}
	ari = *(*float64)(unsafe.Add(a, uint32(l4)))
	mW = base.I32_trunc_sat_f64_u(ari)
	gT = e + mW
	KD = *(*int32)(unsafe.Add(a, uint32(gT)))
	if uint32(KD) <= uint32(bi) {
		goto cH
	}
	KE = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	if uint32(KE) <= uint32(bi) {
		goto cH
	}
	KF = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	bT = *(*int64)(unsafe.Add(a, uint32(e+KF+bi<<3)))
	if bT == 0 {
		goto cH
	}
	if 18444492273895866367 < uint64(bT) {
		goto pa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bT
	goto aE
o2:
	mU = aN << 3
	als = int64(*(*uint8)(unsafe.Add(a, uint32(gS+aN+mU&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = als
	arh = *(*float64)(unsafe.Add(a, uint32(gS+mU+aN&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = arh
	goto ew
o3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wh
	goto ew
eA:
	if base.F64_gt(cZ, float64(0)) != 0 {
		goto pb
	}
	mV = 0
pc:
	bi = mV
	goto o9
pb:
	mV = -1
	goto pc
eB:
	alw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = alw
	alx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = alx
	aly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aly
	alz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = alz
	Fn1714(m, b+12528, b+1056, b+1040)
	a = m.M
	KG = m.ExcPending
	if KG != 0 {
		goto a
	}
	alA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = alA
	alB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = alB
	goto aD
pa:
	if bT&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bT)), float64(2.251799813685248e+15))
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bT))
	goto aE
ex:
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(s6 == 0) == 0 {
		goto pd
	}
	wk = float64(0)
pe:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wk
	goto cF
o5:
	if ep == 0 {
		goto cF
	}
	al7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al7
	al8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = al8
	KM = Fn2518(m, b+864)
	a = m.M
	if KM == 0 {
		goto cF
	}
	goto ex
pd:
	arj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	wk = base.F64_convert_i32_u(base.B2i32(s6 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(arj) != 0))
	goto pe
ey:
	amc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = amc
	amd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ame
	amf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = amf
	Fn2643(m, b+12528, b+832, 67016, 1473920)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s7
	amg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	amh = *(*int64)(unsafe.Add(a, uint32(l5)))
	ami = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ami
	amj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = amj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = amh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = amg
	Fn1713(m, b+12528, b+816, b+800, b+784)
	a = m.M
	KP = m.ExcPending
	if KP != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hH
	amk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = amk
	if 1 < uint64(hH+-1) {
		goto pf
	}
	wn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	wo = float64(0)
	gU = base.F64_gt(wn, wo) | base.F64_lt(wn, wo) ^ 1
eC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(gU)
	goto cG
o6:
	if hG == 0 {
		goto cG
	}
	ama = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ama
	amb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = amb
	KN = Fn2518(m, b+848)
	a = m.M
	if KN == 0 {
		goto cG
	}
	goto ey
pf:
	if base.B2i32(hH == 0) != 0 {
		gU = 1
		goto eC
	}
	aml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aml
	amm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = amm
	KQ = Fn2518(m, b+768)
	a = m.M
	gU = base.B2i32(KQ == 0)
	goto eC
ez:
	if ab == 6 {
		goto pg
	}
	KS = 0
	mX = Fn2512(m, KS, 6)
	a = m.M
	KT = *(*int32)(unsafe.Add(a, _consts[57]))
	mY = mX + KT
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mY))) = Kk + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(mX)
pg:
	amq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = amq
	amr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = amr
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = ac
	s9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	ams = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ams
	amt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = amt
	amu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = amu
	amv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = amv
	amw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = amx
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s9
	amy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = amy
	amz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = amz
	amA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = amA
	amB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = amB
	Fn869(m, b+12528, b+736, l1, b+720, b+704, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	amC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = amC
	amD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = amD
	ad = 6
	goto E
o7:
	if hI == 0 {
		ad = ab
		goto E
	}
	amo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = amo
	amp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = amp
	KR = Fn2518(m, b+752)
	a = m.M
	if KR == 0 {
		ad = ab
		goto E
	}
	goto ez
eW:
	K3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2))))
	K4 = 0
	K5 = *(*int32)(unsafe.Add(a, _consts[57]))
	K6 = *(*int32)(unsafe.Add(a, _consts[60]))
	K7 = *(*int32)(unsafe.Add(a, uint32(K5+K6+d0*24)+8))
	m3 = K7 + 8
	gV = K3
	d2 = d0
	gW = cq
	goto eX
aK:
	td = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = td
	goto aL
eZ:
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(aO+-1))))
	if Le&4 == 0 {
		aZ = af
		goto H
	}
	tc = int64(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if tc == 5 {
		aZ = af
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tc
	Lf = *(*int32)(unsafe.Add(a, uint32(aO+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(Lf)
	goto e1
e0:
	if bU&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bU)), float64(2.251799813685248e+15))
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bU))
	goto aL
K:
	amT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = amT
	amU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = amU
	gZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gZ == 72 {
		goto ph
	}
	if gZ != 7 {
		goto pi
	}
	arn = *(*float64)(unsafe.Add(a, uint32(l5)))
	if gW != base.I32_trunc_sat_f64_u(arn) {
		goto G
	}
	Ll = int32(*(*uint16)(unsafe.Add(a, uint32(m4)+6)))
	if d2 != Ll {
		goto G
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(aO+-5)))
	aro = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if Lm != base.I32_trunc_sat_f64_u(aro) {
		goto G
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if Ln != Lo {
		goto G
	}
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(aO+-1))))
	if Lp&1 != 0 {
		goto G
	}
	amV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = amW
	Lq = m.G0
	F = Lq - 48
	m.G0 = F
	m5 = *(*int32)(unsafe.Add(a, _consts[57]))
	arp = *(*float64)(unsafe.Add(a, uint32(b+464)))
	m6 = m5 + base.I32_trunc_sat_f64_u(arp)
	Lr = *(*int32)(unsafe.Add(a, uint32(m6)+12))
	g0 = m5 + Lr
	Ls = int32(*(*uint16)(unsafe.Add(a, uint32(m6)+6)))
	if Ls != 0 {
		goto pj
	}
	m7 = g0 + aP*20
	wt = *(*float64)(unsafe.Add(a, uint32(m7)+8))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(m7)+17)))
	if cG != 58 {
		goto pk
	}
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cG
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = wt
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = cG
	tf = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = tf
	*(*int64)(unsafe.Add(a, uint32(F))) = tf
	Fn2622(m, F+32, F)
	a = m.M
	amX = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = amX
	amY = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = amY
eD:
	m.G0 = F + 48
	am0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = am0
	am1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = am1
pl:
	anu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = anu
	anv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = anv
	nb = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if nb != 72 {
		goto pm
	}
	anw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if anw != 1 {
		goto cI
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(c1, float64(-1)) == 0 {
		goto eE
	}
	if base.F64_lt(c1, float64(4.294967296e+09)) == 0 {
		goto eE
	}
	bk = base.I32_trunc_sat_f64_u(c1)
pn:
	if 2147483646 < uint32(bk) {
		goto eF
	}
	if base.F64_ne(c1, base.F64_convert_i32_u(bk)) != 0 {
		goto eF
	}
	ars = *(*float64)(unsafe.Add(a, uint32(l4)))
	nd = base.I32_trunc_sat_f64_u(ars)
	g2 = e + nd
	LA = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(LA) <= uint32(bk) {
		goto cJ
	}
	LB = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if uint32(LB) <= uint32(bk) {
		goto cJ
	}
	LC = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(e+LC+bk<<3)))
	if bW == 0 {
		goto cJ
	}
	if 18444492273895866367 < uint64(bW) {
		goto po
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bW
cK:
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = tk
	anR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = anR
	if base.I32_wrap_i64(tk) != 0 {
		goto pp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = base.F64_convert_i32_u(nd)
	tl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tl
	anS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = anS
	Fn1614(m, b+12528, b+288, bk)
	a = m.M
	LG = m.ExcPending
	if LG != 0 {
		goto a
	}
	anT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = anT
	anU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = anU
pp:
	anV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = anV
	anW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anW
cL:
	anX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = anX
	anY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = anY
	anZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = anZ
	an0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = an0
	an1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an1
	an2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an2
	Fn2643(m, b+12528, b+272, 67016, 1473992)
	a = m.M
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tm
	an3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	an4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	an5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an5
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an3
	Fn1713(m, b+12528, b+256, b+240, b+224)
	a = m.M
	LI = m.ExcPending
	if LI != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hJ
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an7
	if 1 < uint64(hJ+-1) {
		goto pq
	}
	wu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	wv = float64(0)
	g3 = base.F64_gt(wu, wv) | base.F64_lt(wu, wv) ^ 1
eG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	hP = base.F64_convert_i32_u(g3)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hP
	ww = float64(0)
	if base.F64_gt(hP, ww)|base.F64_lt(hP, ww) != 0 {
		goto pr
	}
	wx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	wy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if tp != 1 {
		goto ps
	}
	d3 = base.B2i32(to == 1) & base.F64_eq(wx, wy)
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_s(d3)
pr:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hK
	aoe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aoe
	if 1 < uint64(hK+-1) {
		goto pt
	}
	wz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	wA = float64(0)
	if base.F64_gt(wz, wA)|base.F64_lt(wz, wA) != 1 {
		goto cN
	}
eH:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hL
	aoj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aoj
	if 1 < uint64(hL+-1) {
		goto pu
	}
	wC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	wD = float64(0)
	if base.F64_gt(wC, wD)|base.F64_lt(wC, wD) != 1 {
		goto aF
	}
	aZ = af
	goto H
e3:
	if te == 0 {
		aZ = af
		goto H
	}
	amR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = amR
	amS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = amS
	Lk = Fn2518(m, b+528)
	a = m.M
	if Lk == 0 {
		aZ = af
		goto H
	}
	goto K
aG:
	ans = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ans
	ant = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ant
	goto pl
aH:
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = th
	anm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = anm
	if base.I32_wrap_i64(th) != 0 {
		goto pv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = base.F64_convert_i32_u(na)
	ti = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ti
	ann = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ann
	Fn1614(m, b+12528, b+480, bj)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	ano = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ano
	anp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = anp
pv:
	anq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anr
	goto aG
cO:
	tg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tg
	goto aH
G:
	ang = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = anh
	ani = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = anj
	Fn1714(m, b+12528, b+448, b+432)
	a = m.M
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	ank = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anl
	goto aG
pi:
	if gZ&-129 != 67 {
		goto G
	}
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if am9 != 1 {
		goto G
	}
	ana = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = anc
	and = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = and
	Fn1117(m, b+12528, b+416, b+400)
	a = m.M
	Lx = m.ExcPending
	if Lx != 0 {
		goto a
	}
	ane = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ane
	anf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anf
	goto aG
ph:
	am2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if am2 != 1 {
		goto G
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(c0, float64(-1)) == 0 {
		goto eI
	}
	if base.F64_lt(c0, float64(4.294967296e+09)) == 0 {
		goto eI
	}
	bj = base.I32_trunc_sat_f64_u(c0)
pw:
	if 2147483646 < uint32(bj) {
		goto eJ
	}
	if base.F64_ne(c0, base.F64_convert_i32_u(bj)) != 0 {
		goto eJ
	}
	arr = *(*float64)(unsafe.Add(a, uint32(l5)))
	na = base.I32_trunc_sat_f64_u(arr)
	g1 = e + na
	Lt = *(*int32)(unsafe.Add(a, uint32(g1)))
	if uint32(Lt) <= uint32(bj) {
		goto cO
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(g1)+8))
	if uint32(Lu) <= uint32(bj) {
		goto cO
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	bV = *(*int64)(unsafe.Add(a, uint32(e+Lv+bj<<3)))
	if bV == 0 {
		goto cO
	}
	if 18444492273895866367 < uint64(bV) {
		goto px
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bV
	goto aH
pj:
	m8 = aP << 3
	amZ = int64(*(*uint8)(unsafe.Add(a, uint32(g0+aP+m8&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = amZ
	arq = *(*float64)(unsafe.Add(a, uint32(g0+m8+aP&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = arq
	goto eD
pk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wt
	goto eD
eI:
	if base.F64_gt(c0, float64(0)) != 0 {
		goto py
	}
	m9 = 0
pz:
	bj = m9
	goto pw
py:
	m9 = -1
	goto pz
eJ:
	am3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am3
	am4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am5
	am6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am6
	Fn1714(m, b+12528, b+512, b+496)
	a = m.M
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	am7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am7
	am8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am8
	goto aG
px:
	if bV&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bV)), float64(2.251799813685248e+15))
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bV))
	goto aH
cJ:
	tj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tj
	goto cK
cI:
	anL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = anL
	anM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = anM
	anN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = anN
	anO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = anO
	Fn1714(m, b+12528, b+352, b+336)
	a = m.M
	LF = m.ExcPending
	if LF != 0 {
		goto a
	}
	anP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = anP
	anQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anQ
	goto cL
pm:
	if nb&-129 != 67 {
		goto cI
	}
	anE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if anE != 1 {
		goto cI
	}
	anF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = anF
	anG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = anG
	anH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = anH
	anI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = anI
	Fn1117(m, b+12528, b+384, b+368)
	a = m.M
	LE = m.ExcPending
	if LE != 0 {
		goto a
	}
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = anJ
	anK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anK
	goto cL
eE:
	if base.F64_gt(c1, float64(0)) != 0 {
		goto pA
	}
	nc = 0
pB:
	bk = nc
	goto pn
pA:
	nc = -1
	goto pB
eF:
	anx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = anx
	anz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = anz
	anA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = anB
	Fn1714(m, b+12528, b+320, b+304)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	anC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = anC
	anD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = anD
	goto cL
po:
	if bW&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bW)), float64(2.251799813685248e+15))
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bW))
	goto cK
pq:
	if base.B2i32(hJ == 0) != 0 {
		g3 = 1
		goto eG
	}
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an8
	an9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an9
	LJ = Fn2518(m, b+208)
	a = m.M
	g3 = base.B2i32(LJ == 0)
	goto eG
ps:
	ne = base.I32_wrap_i64(to)
	nf = base.I32_wrap_i64(tp)
	if nf&-129 != 67 {
		goto pC
	}
	if ne&-129 == 67 {
		aoa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aoa
		aob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = aob
		aoc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aoc
		aod = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aod
		LK = Fn2625(m, b+192, b+176)
		a = m.M
		d3 = LK
		goto cM
	}
pC:
	if nf != ne {
		d3 = 0
		goto cM
	}
	d3 = base.B2i32(base.I32_trunc_sat_f64_u(wx) == base.I32_trunc_sat_f64_u(wy))
	goto cM
cN:
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if tq == 0 {
		goto pD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	art = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ng = base.B2i32(tq == 7) & base.B2i32(base.I32_trunc_sat_f64_u(art) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(ng)
	if ng != 1 {
		goto pE
	}
pD:
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(tr == 0) == 0 {
		goto pF
	}
	wB = float64(1)
pG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = wB
pE:
	aoh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aoh
	aoi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aoi
	goto eH
pt:
	if hK == 0 {
		goto cN
	}
	aof = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aof
	aog = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aog
	LL = Fn2518(m, b+160)
	a = m.M
	if LL != 0 {
		goto eH
	}
	goto cN
pF:
	aru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	wB = base.F64_convert_i32_u(base.B2i32(tr == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aru) == 0))
	goto pG
aF:
	if af == 6 {
		goto pH
	}
	LN = 0
	nh = Fn2512(m, LN, 6)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, _consts[57]))
	ni = nh + LO
	*(*int32)(unsafe.Add(a, uint32(ni)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ni))) = La + 701
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(nh)
pH:
	aom = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aom
	aon = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aon
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aoo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aoo
	aop = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aop
	aoq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aoq
	aor = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aor
	aos = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aos
	aot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aou
	aov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aov
	aow = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aow
	aox = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aox
	aoy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aoy
	aoz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aoz
	Fn869(m, b+12528, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	LP = m.ExcPending
	if LP != 0 {
		goto a
	}
	aoA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aoA
	aoB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aoB
	aZ = 6
	goto H
pu:
	if hL == 0 {
		goto aF
	}
	aok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aok
	aol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aol
	LM = Fn2518(m, b+144)
	a = m.M
	if LM != 0 {
		aZ = af
		goto H
	}
	goto aF
	goto aF
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, b, ak, al, am, an, n, f, ao, ap, c, o, i, aq, ar, as int32
	var p, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, q, aJ, aK, aL, aM, r, s, aN, aO, aP, aQ, aR, aS, t, u int32
	var v, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var d, bh, bi, x, bj, bk, bl, y, e, z, A, bm, bn, bo, bp, bq int64
	var br, bs, B, bt, bu, bv, bw, bx, by, C, bz, D, E, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, F, b0, b1, b2, b3, G, H, b4, b5 int64
	var j, I, b6, b7, h, b8, b9, ca, cb, cc, J, cd, ce, cf, cg, ch int64
	var ci, cj, ck, K, L, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, N int64
	var O, cv, cw, cx, cy, cz, P, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, Q, R, c3, c4, S, T, c5, c6, c7, c8, U, V int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, W, X int64
	var dD, dE, dF, Y, k, Z, aa, dG, dH, ab, ac, dI, dJ, ad, ae, af float64
	var ag, g, ah, l, ai float64
	aj = m.G0
	b = aj - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1280)) < 131073 {
		goto h
	}
	Fn935(m, b+1280)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 7 {
		goto i
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dD) != 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	Fn2643(m, b+1248, b+480, 68448, 1441448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = x
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bj
	n = base.I32_wrap_i64(x)
	if n != 33 {
		goto m
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	f = b + 1136
	ao = 0
	ap = m.G0
	c = ap - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[57]))
	dE = *(*float64)(unsafe.Add(a, uint32(b+464)))
	i = o + base.I32_trunc_sat_f64_u(dE)
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq == ao {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ar != 0 {
		goto o
	}
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	p = base.I32_wrap_i64(A)
	if p == 33 {
		goto p
	}
	if p != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
j:
	m.G0 = c + 48
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	at = Fn2624(m, b+448, 7560, 8)
	a = m.M
	k = base.F64_convert_i32_s(at)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = k
	if base.F64_eq(k, float64(0)) != 0 {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	Fn777(m, b+3328, b+432)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(B+-1) {
		goto s
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto e
	}
c:
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	Fn2643(m, b+3328, b+368, 68448, 1442312)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = S
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c8
	Fn2643(m, b+1184, b+352, 88000, 1442384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	Fn778(m, l2, l1, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	Fn2643(m, b+3328, b+240, 68440, 1442456)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = do
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if a8 == 0 {
		goto t
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	Fn1562(m, b+1216, b+224, 68440, b+208, 1442528, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto u
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dw
	Fn1562(m, b+3328, b+192, 4488, b+176, 1442600, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dy
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto v
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	Fn1562(m, b+3328, b+160, 87840, b+144, 1442672, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
f:
	m.G0 = b + 3344
	return
a:
	return
v:
	Fn2532(m, 42, 67560)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2532(m, 42, 67560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2532(m, 42, 67560)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 0 {
		goto w
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	Fn1170(m, b+1152, b+704, b+688, -1554927784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if cx == 1 {
		t = b + 1152
		goto x
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cz
	Fn1032(m, b+1008, b+672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = b + 1008
x:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
z:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	w = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(v | w)
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	Fn1562(m, b+3328, b+656, 32800, b+640, 1443104, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cI
	Fn108(m, l2, l1, b+624, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	Fn2643(m, b+3328, b+592, 68440, 1443176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if aW == 0 {
		goto A
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	Fn1562(m, b+1216, b+576, 68440, b+560, 1443248, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto B
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	Fn1562(m, b+3328, b+544, 4488, b+528, 1443320, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	Fn1562(m, b+3328, b+512, 87840, b+496, 1443392, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto f
C:
	Fn2532(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bT
	Fn2643(m, b+1248, b+992, 87840, 1442744)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bZ
	Fn133(m, b+1088, l1, b+976, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(F+-1) {
		goto D
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto g
	}
	goto b
m:
	if n == 6 {
		goto E
	}
	Y = float64(0)
F:
	k = Y
	goto r
o:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+as)))
	if e == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2513(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto j
p:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	dF = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dF))
	goto j
E:
	Y = float64(1)
	goto F
e:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	Fn2643(m, b+1232, b+400, 69760, 1441520)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if ax != 0 {
		goto c
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dG) != 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn2643(m, b+3328, b+384, 70040, 1441592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bz
	if base.I32_wrap_i64(C) != 7 {
		goto c
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dH) != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto C
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = D
	E = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = E
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn1562(m, b+3328, b+128, 87784, b+112, 1441664, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn1562(m, b+1216, b+96, 68448, b+80, 1441736, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	Fn132(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
s:
	if B == 0 {
		goto e
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	av = Fn2518(m, b+416)
	a = m.M
	if av != 0 {
		goto c
	}
	goto e
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b3
	Fn2643(m, b+3328, b+928, 87976, 1442816)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b5
	Fn2643(m, b+3328, b+912, 70040, 1442888)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = I
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l4))) = I
	if base.I32_wrap_i64(j) != 7 {
		goto k
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dI) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
	q = aI + l1
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b6
	dJ = *(*float64)(unsafe.Add(a, uint32(q)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dJ
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	Fn1720(m, b+1072, b+896, b+880, b+864, b+848)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(J+-1) {
		goto G
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto b
	}
H:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cg
	Fn2643(m, b+1232, b+816, 68440, 1442960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	Fn2643(m, b+1200, b+800, 68440, 1443032)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if L != 1 {
		goto I
	}
	if K != 1 {
		goto b
	}
	if base.F64_ne(af, ag) != 0 {
		goto b
	}
l:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	Fn134(m, l0, l1, b+752, b+736, b+720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
D:
	if F == 0 {
		goto g
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
	aF = Fn2518(m, b+944)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto g
G:
	if J == 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	aK = Fn2518(m, b+832)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto H
I:
	r = base.I32_wrap_i64(K)
	s = base.I32_wrap_i64(L)
	if s&-129 != 67 {
		goto J
	}
	if r&-129 == 67 {
		goto K
	}
J:
	if s != r {
		goto b
	}
	if base.I32_trunc_sat_f64_u(af) != base.I32_trunc_sat_f64_u(ag) {
		goto b
	}
	goto l
K:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	aN = Fn2625(m, b+784, b+768)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto l
B:
	Fn2532(m, 42, 67560)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2532(m, 42, 67560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2532(m, 42, 67560)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto L
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ah)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto M
	}
	ai = l
N:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
L:
	v = u
	goto z
M:
	ai = base.F64_add(l, ah)
	goto N
}
func Fn2651(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
