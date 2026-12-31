package p4

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p3"
	"unsafe"
)

func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, xE, b, i, hv, f, g, h, n, c, d, e, r, u, ad, ae int32
	var bz, cD, xF, xG, xH, xI, b0, xJ, xK, ag, hw, ey, xL, xM, xN, hx int32
	var hy, hz, ez, xO, eA, eB, xP, xQ, xR, xS, xT, xU, ce, xV, j, k int32
	var cE, hA, xW, cF, hB, xX, cG, hC, xY, xZ, eC, x0, x1, x2, cH, x3 int32
	var x4, hD, x5, hE, x6, x7, hF, x8, x9, ya, yb, yc, yd, ye, yf, hG int32
	var yg, yh, yi, yj, yk, yl, ym, yn, yo, eD, yp, yq, yr, cI, ys, eE int32
	var yt, yu, yv, cJ, yw, yx, yy, yz, yA, eF, yB, yC, yD, cK, yE, yF int32
	var eG, yG, yH, yI, cL, hH, hI, eH, cM, yJ, yK, yL, yM, cf, yN, hJ int32
	var cN, hK, hL, yO, yP, yQ, yR, yS, hM, hN, eI, cO, yT, yU, yV, cg int32
	var cP, hO, yW, hP, yX, eJ, hQ, hR, yY, yZ, hS, y0, y1, y2, y3, y4 int32
	var y5, eK, y6, y7, y8, cQ, y9, za, hT, zb, hU, zc, zd, hV, ze, zf int32
	var ah, hW, eL, zg, zh, zi, hX, hY, hZ, h0, eM, zj, eN, eO, zk, zl int32
	var ch, zm, zn, zo, zp, zq, zr, ci, b1, zs, a1, h1, h2, zt, cR, zu int32
	var zv, eP, zw, zx, zy, cS, zz, zA, zB, h3, h4, h5, eQ, zC, eR, eS int32
	var zD, zE, cj, zF, zG, eT, zH, zI, eU, zJ, zK, h6, h7, h8, eV, cT int32
	var zL, zM, zN, b2, cU, h9, zO, ia, zP, eW, ib, ic, zQ, zR, id, ie int32
	var zS, ig, zT, eX, ih, ii, zU, ij, zV, zW, zX, zY, zZ, z0, z1, eY int32
	var z2, z3, z4, cV, z5, z6, ik, il, im, eZ, cW, z7, z8, z9, ck, cX int32
	var in, Aa, io, Ab, e0, ip, iq, Ac, Ad, ir, Ae, Af, Ag, Ah, Ai, Aj int32
	var Ak, Al, Am, is, An, it, Ao, cY, iu, iv, Ap, a2, Aq, iw, ix, e1 int32
	var cZ, Ar, As, At, Au, o, iy, Av, c0, Aw, Ax, Ay, Az, iz, c1, iA int32
	var iB, iC, c2, aH, AA, AB, AC, AD, AE, e2, b3, bA, AF, AG, AH, AI int32
	var AJ, AK, AL, q, ak, AM, iD, e3, AN, AO, AP, AQ, AR, AS, iE, AT int32
	var AU, AV, iF, AW, a3, iG, iH, AX, c3, iI, iJ, iK, e4, AY, AZ, A0 int32
	var A1, A2, a4, iL, iM, A3, c4, iN, iO, iP, e5, A4, A5, A6, A7, A8 int32
	var A9, Ba, Bb, a5, iQ, iR, Bc, c5, Bd, Be, iS, iT, iU, e6, c6, Bf int32
	var Bg, Bh, bB, c7, Bi, iV, Bj, e7, iW, iX, Bk, Bl, iY, Bm, iZ, Bn int32
	var e8, i0, i1, Bo, i2, Bp, i3, Bq, e9, i4, i5, Br, i6, Bs, Bt, Bu int32
	var c8, i7, i8, fa, Bv, Bw, Bx, By, i9, ja, fb, Bz, BA, BB, BC, BD int32
	var BE, v, BF, a6, jb, jc, BG, c9, BH, BI, jd, BJ, je, BK, fc, BL int32
	var BM, BN, da, jf, jg, jh, fd, db, BO, BP, BQ, bC, dc, ji, BR, jj int32
	var BS, fe, jk, jl, BT, BU, jm, jn, BV, jo, BW, ff, jp, jq, BX, jr int32
	var js, BY, jt, BZ, fg, ju, jv, B0, jw, B1, B2, B3, jx, jy, jz, fh int32
	var B4, B5, B6, B7, b4, jA, jB, fi, B8, B9, Ca, Cb, jC, jD, fj, Cc int32
	var Cd, Ce, Cf, jE, jF, fk, Cg, Ch, Ci, Cj, jG, Ck, Cl, Cm, Cn, Co int32
	var Cp, Cq, Cr, Cs, a7, jH, jI, Ct, dd, jJ, jK, fl, de, Cu, Cv, Cw int32
	var Cx, cl, Cy, jL, df, jM, jN, jO, jP, fm, Cz, CA, CB, CC, CD, CE int32
	var jQ, jR, jS, jT, fn, CF, CG, CH, CI, CJ, CK, jU, jV, jW, fo, CL int32
	var CM, CN, CO, CP, CQ, CR, a8, jX, jY, CS, dg, jZ, j0, j1, fp, CT int32
	var CU, CV, CW, CX, CY, j2, j3, j4, j5, fq, CZ, C0, C1, C2, C3, C4 int32
	var C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, al int32
	var Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, j6 int32
	var j7, fr, dh, Dz, DA, DB, DC, di, DD, DE, dj, j8, j9, ka, a9, DF int32
	var DG, b5, b6, kb, DH, DI, ba, DJ, cm, fs, kc, ft, DK, DL, DM, fu int32
	var fv, fw, DN, DO, kd, ke, DP, DQ, DR, DS, DT, kf, kg, DU, DV, kh int32
	var fx, fy, cn, ki, DW, DX, kj, DY, kk, DZ, kl, km, D0, D1, D2, D3 int32
	var kn, ko, fz, dk, D4, D5, D6, D7, dl, D8, D9, dm, kp, kq, kr, bb int32
	var Ea, Eb, b7, b8, ks, Ec, Ed, bc, Ee, co, fA, kt, fB, Ef, Eg, Eh int32
	var fC, fD, fE, Ei, Ej, ku, kv, Ek, dn, El, Em, En, Eo, kw, kx, Ep int32
	var Eq, ky, fF, fG, cp, kz, Er, Es, kA, Et, kB, Eu, kC, kD, Ev, Ew int32
	var Ex, kE, Ey, kF, Ez, do, dp, dq, dr, ds, dt, du, dv, dw, kG, fH int32
	var EA, kH, EB, EC, kI, fI, fJ, cq, kJ, ED, EE, kK, EF, kL, EG, kM int32
	var kN, H, I, J, K, L, N, O, x, P, kO, EH, EI, EJ, EK, bd int32
	var kP, kQ, EL, dx, EM, EN, EO, EP, EQ, ER, kR, kS, kT, fK, dy, ES int32
	var ET, EU, cr, dz, EV, kU, EW, fL, kV, kW, EX, EY, kX, EZ, E0, E1 int32
	var E2, E3, E4, E5, kY, E6, E7, E8, dA, E9, cs, Fa, Fb, Fc, Fd, Fe int32
	var Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, kZ, k0, k1, fM, dB, Fp int32
	var Fq, Fr, ct, dC, Fs, k2, Ft, fN, k3, k4, Fu, Fv, k5, Fw, Fx, Fy int32
	var Fz, FA, FB, FC, FD, FE, FF, FG, FH, cu, b9, FI, be, k6, k7, FJ int32
	var dD, FK, cv, ca, FL, bf, k8, k9, FM, dE, FN, FO, FP, FQ, FR, FS int32
	var la, lb, lc, fO, dF, FT, FU, FV, cw, dG, ld, FW, le, FX, fP, lf int32
	var lg, FY, FZ, lh, F0, F1, F2, F3, F4, F5, li, U, V, W, X, Y int32
	var T, Z, S, aa, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh int32
	var lj, lk, fQ, dH, Gi, Gj, Gk, Gl, dI, Gm, Gn, dJ, ll, lm, ln, bg int32
	var Go, Gp, lo, Gq, Gr, bh, Gs, cx, fR, lp, fS, Gt, Gu, Gv, fT, fU int32
	var fV, Gw, Gx, lq, lr, Gy, Gz, GA, ls, lt, fW, dK, GB, GC, GD, GE int32
	var bD, lu, GF, dL, lv, lw, fX, GG, GH, GI, GJ, GK, lx, ly, lz, fY int32
	var GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY, GZ, G1 int32
	var G2, G3, G4, lA, lB, lC, fZ, dM, G5, G6, G7, cy, dN, lD, G8, lE int32
	var G9, f0, lF, lG, Ha, Hb, lH, Hc, Hd, He, A, y, B, E, F, z int32
	var w, G, lI, Hf, Hg, Hh, lJ, Hi, lK, Hj, Hk, Hl, Hm, bi, lL, lM int32
	var Hn, dO, Ho, Hp, Hq, Hr, Hs, Ht, lN, lO, lP, f1, dP, Hu, Hv, Hw int32
	var cz, dQ, Hx, lQ, Hy, f2, lR, lS, Hz, HA, lT, HB, HC, HD, HE, HF int32
	var f3, HG, HH, ai, lU, f4, HI, HJ, HK, lV, lW, lX, f5, HL, f6, f7 int32
	var HM, HN, HO, HP, HQ, HR, cA, HS, bj, lY, lZ, HT, dR, HU, bk, l4 int32
	var l5, HV, dS, HW, l6, HX, HY, aj, l7, f8, HZ, H0, H1, l8, l9, ma int32
	var f9, H2, ga, gb, H3, H4, cB, H5, mb, mc, gc, H6, md, me, H7, H8 int32
	var gd, ge, gf, mf, mg, mh, mi, gg, dT, H9, Ia, bl, mj, mk, Ib, dU int32
	var Ic, Id, Ie, dV, ml, mm, gh, dW, If, Ig, Ih, dX, gi, mn, mo, gj int32
	var dY, Ii, Ij, Ik, cb, dZ, Il, mp, Im, gk, mq, mr, In, Io, ms, Ip int32
	var mt, Iq, gl, mu, mv, Ir, mw, Is, It, Iu, Iv, Iw, Ix, Iy, Iz, IA int32
	var IB, IC, ID, IE, IF, mx, IG, IH, II, d0, IJ, cC, IK, IL, IM, my int32
	var IN, mz, IO, IP, IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, an, au, I0, d1, mA, mB, gm, d2 int32
	var I1, I2, I3, d3, gn, mC, mD, gp, d4, I4, I5, I6, cc, d5, mE, I7 int32
	var mF, I8, gq, mG, mH, I9, Ja, mI, mJ, Jb, mK, Jc, gr, mL, mM, Jd int32
	var mN, Je, Jf, Jg, Jh, mO, mP, gs, mQ, mR, Ji, gt, Jj, Jk, Jl, Jm int32
	var Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv int32
	var t, s, Jw, Jx, mS, Jy, Jz, mT, JA, JB, mU, bE, mV, mW, JC, JD int64
	var JE, JF, JG, mX, JH, JI, d6, mY, JJ, JK, JL, JM, mZ, JN, JO, JP int64
	var JQ, m0, JR, JS, JT, JU, d7, m1, JV, JW, JX, m2, JY, JZ, gu, m3 int64
	var bm, J0, J1, J2, J3, J4, J5, J6, J7, J8, m4, J9, Ka, m5, m6, m7 int64
	var m8, m9, Kb, Kc, na, nb, Kd, Ke, nc, nd, Kf, Kg, Kh, Ki, Kj, Kk int64
	var Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, ne, nf, ng, nh, ni, nj, nk, nl int64
	var nm, Kt, Ku, Kv, Kw, nn, no, Kx, Ky, np, nq, Kz, KA, KB, KC, KD int64
	var KE, KF, KG, KH, KI, KJ, KK, nr, KL, KM, gv, KN, KO, KP, gw, KQ int64
	var KR, ns, KS, KT, gx, nt, nu, gy, gz, KU, KV, KW, KX, KY, KZ, nv int64
	var nw, K0, K1, K2, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc, Ld, Le int64
	var Lf, gA, Lg, Lh, Li, gB, Lj, Lk, Ll, Lm, gC, Ln, Lo, Lp, gD, gE int64
	var nx, ny, nz, nA, nB, Lq, Lr, nC, nD, Ls, Lt, Lu, Lv, Lw, Lx, Ly int64
	var Lz, LA, LB, LC, LD, nE, nF, nG, nH, nI, d8, nJ, nK, LE, LF, LG int64
	var LH, LI, LJ, LK, nL, nM, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU int64
	var LV, LW, LX, LY, nN, nO, gF, LZ, L0, L5, gG, L6, nP, bn, Ma, Mb int64
	var Mc, Md, Me, Mf, Mg, Mh, Mi, nQ, Mj, Mk, nR, Ml, Mm, Mn, nS, bF int64
	var nT, nU, Mo, Mp, Mq, Mr, Ms, nV, Mt, Mu, Mv, Mw, nW, nX, Mx, My int64
	var Mz, MA, MB, MC, MD, ME, MF, MG, nY, nZ, MH, MI, MJ, MK, ML, MM int64
	var MN, MO, n0, n1, n2, MP, n3, MQ, MR, MS, MT, MU, MV, MW, MX, MY int64
	var MZ, M0, n4, n5, M1, M2, M3, M4, M5, M6, n6, n7, n8, M7, M8, gH int64
	var n9, oa, gI, gJ, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk int64
	var Nl, Nm, ob, Nn, No, Np, Nq, Nr, Ns, oc, od, oe, of, og, Nt, oh int64
	var oi, Nu, Nv, Nw, Nx, Ny, Nz, oj, ok, NA, NB, ol, NC, om, on, ND int64
	var NE, NF, NG, NH, NI, oo, op, NJ, NK, NL, NM, NN, NO, oq, or, os int64
	var ot, ou, ov, ow, d9, ox, NP, NQ, oy, oz, oA, oB, oC, ea, oD, bo int64
	var oE, oF, oG, NR, oH, oI, ao, NS, NT, NU, NV, gK, gL, NW, NX, oJ int64
	var oK, eb, NY, NZ, N0, N1, gM, N2, N3, N4, gN, oL, oM, N5, N6, N7 int64
	var N8, N9, Oa, Ob, Oc, oN, oO, oP, oQ, oR, oS, oT, oU, ec, oV, bp int64
	var oW, oX, oY, Od, oZ, o0, ap, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, o1 int64
	var o2, Om, On, gO, gP, gQ, o3, Oo, Op, o4, o5, o6, bq, Oq, Or, Os int64
	var Ot, o7, o8, Ou, Ov, Ow, Ox, Oy, Oz, o9, pa, OA, OB, pb, pc, OC int64
	var OD, OE, OF, OG, OH, pd, OI, OJ, OK, gR, gS, pe, ed, p, pf, pg int64
	var OL, OM, ON, OO, OP, OQ, OR, OS, OT, bG, OU, OV, OW, OX, OY, OZ int64
	var O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, ph, pi, Pa, pj, Pb, Pc int64
	var Pd, pk, Pe, Pf, Pg, bH, pl, pm, Ph, Pi, Pj, Pk, pn, po, Pl, Pm int64
	var Pn, Po, pp, pq, Pp, pr, Pq, Pr, Ps, ps, Pt, Pu, Pv, Pw, Px, Py int64
	var pt, Pz, pu, pv, PA, PB, pw, PC, PD, PE, PF, PG, PH, PI, px, bI int64
	var py, pz, PJ, pA, PK, PL, PM, pB, pC, PN, PO, pD, PP, PQ, PR, PS int64
	var PT, pE, bJ, pF, pG, PU, pH, PV, PW, PX, PY, PZ, pI, pJ, P0, P1 int64
	var P2, P3, pK, pL, P4, P5, P6, P7, P8, P9, Qa, Qb, pM, Qc, Qd, Qe int64
	var Qf, Qg, pN, pO, Qh, Qi, Qj, Qk, pP, pQ, Ql, Qm, Qn, Qo, pR, pS int64
	var pT, pU, pV, pW, pX, pY, ee, pZ, Qp, Qq, p0, p1, p2, p3, p4, ef int64
	var p5, Qr, Qs, p6, p7, p8, p9, qa, eg, qb, br, qc, qd, qe, Qt, qf int64
	var qg, aq, Qu, Qv, qh, bK, qi, qj, Qw, qk, Qx, Qy, Qz, ql, qm, qn int64
	var bL, qo, qp, QA, qq, QB, QC, QD, QE, QF, qr, qs, QG, QH, qt, qu int64
	var qv, qw, QI, QJ, QK, QL, qx, QM, QN, QO, qy, QP, QQ, QR, QS, QT int64
	var bs, QU, QV, QW, QX, gT, QY, QZ, Q0, gU, qz, qA, qB, qC, qD, qE int64
	var qF, qG, eh, qH, qI, qJ, qK, qL, qM, qN, qO, ei, qP, Q1, Q2, qQ int64
	var qR, qS, qT, qU, ej, qV, bt, qW, qX, qY, Q3, qZ, q0, ar, Q4, Q5 int64
	var q1, bM, q2, q3, Q6, q4, Q7, Q8, Q9, q5, q6, q7, bN, q8, q9, Ra int64
	var ra, Rb, Rc, Rd, rb, rc, rd, bO, re, rf, Re, rg, Rf, Rg, Rh, rh int64
	var ri, rj, bP, rk, rl, Ri, rm, Rj, Rk, Rl, Rm, Rn, rn, ro, Ro, Rp int64
	var Rq, Rr, rp, rq, Rs, Rt, Ru, Rv, Rw, Rx, rr, rs, Ry, Rz, rt, ru int64
	var rv, rw, RA, RB, rx, ry, rz, rA, RC, RD, RE, RF, rB, rC, RG, RH int64
	var rD, rE, rF, rG, RI, RJ, rH, rI, rJ, rK, RK, RL, RM, RN, rL, rM int64
	var RO, RP, rN, RQ, RR, RS, RT, RU, rO, bQ, rP, rQ, RV, rR, RW, RX int64
	var RY, RZ, R0, rS, rT, R1, R2, R3, R4, rU, rV, R5, R6, R7, R8, rW int64
	var bR, rX, rY, R9, rZ, Sa, Sb, Sc, Sd, Se, r0, r1, Sf, Sg, Sh, Si int64
	var r2, r3, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, r4, bS, r5, r6, Sr, r7 int64
	var Ss, St, Su, Sv, Sw, r8, r9, Sx, Sy, Sz, SA, sa, sb, SB, SC, SD int64
	var SE, sc, sd, SF, SG, se, SH, SI, SJ, SK, SL, sf, bT, sg, sh, SM int64
	var si, SN, SO, SP, SQ, SR, sj, sk, SS, ST, SU, SV, sl, sm, SW, SX int64
	var SY, SZ, sn, bU, so, sp, S0, sq, S1, S2, S3, S4, S5, sr, ss, S6 int64
	var S7, S8, S9, st, su, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, sv int64
	var sw, Tk, Tl, sx, sy, Tm, Tn, sz, sA, To, Tp, sB, sC, Tq, Tr, sD int64
	var sE, Ts, Tt, sF, sG, Tu, Tv, sH, sI, Tw, Tx, sJ, sK, sL, sM, sN int64
	var cd, Ty, Tz, TA, TB, sO, sP, sQ, ek, sR, TC, TD, TE, TF, sS, sT int64
	var TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV int64
	var TW, TX, TY, TZ, T0, T1, T2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub int64
	var Uc, Ud, sU, sV, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, sW, sX int64
	var Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, sY, sZ, UA, s0 int64
	var UB, UC, UD, UE, UF, UG, UH, UI, UJ, s1, s2, UK, UL, s3, s4, s5 int64
	var s6, UM, UN, UO, UP, UQ, UR, US, UT, s7, s8, UU, UV, UW, UX, UY int64
	var UZ, U0, U1, s9, ta, U2, tb, U3, U4, U5, U6, U7, U8, U9, Va, Vb int64
	var tc, bu, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp int64
	var el, Q, td, te, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz, VA, VB int64
	var tf, tg, th, ti, gV, tj, tk, VC, VD, VE, VF, VG, VH, VI, tl, tm int64
	var tn, VJ, VK, VL, VM, VN, to, VO, VP, VQ, VR, VS, tp, tq, tr, ts int64
	var tt, tu, tv, em, tw, tx, ty, tz, bv, VT, tA, tB, as, VU, VV, VW int64
	var VX, tC, tD, VY, VZ, V0, V1, V2, V3, gW, V4, V5, V6, gX, V7, V8 int64
	var V9, Wa, tE, tF, Wb, Wc, tG, tH, tI, tJ, Wd, We, Wf, Wg, tK, tL int64
	var Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, tM, Wu, Wv int64
	var Ww, Wx, Wy, Wz, tN, tO, tP, tQ, WA, WB, WC, WD, WE, WF, WG, WH int64
	var tR, tS, tT, tU, tV, en, tW, tX, WI, WJ, WK, WL, WM, WN, WO, tY int64
	var tZ, t0, t1, WP, WQ, WR, WS, WT, WU, WV, WW, gY, gZ, t2, WX, WY int64
	var WZ, W0, W1, W2, W3, W4, W5, W6, W7, W8, W9, Xa, Xb, t3, t4, g0 int64
	var t5, t6, Xc, Xd, Xe, Xf, Xg, Xh, Xi, t7, t8, g1, t9, ua, Xj, Xk int64
	var Xl, Xm, Xn, ub, uc, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, ud, ue, uf int64
	var ug, Xw, Xx, Xy, Xz, XA, XB, XC, XD, uh, ui, uj, uk, ul, eo, um int64
	var un, XE, XF, XG, XH, XI, XJ, XK, uo, up, uq, ur, XL, XM, XN, XO int64
	var XP, XQ, ab, XR, XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, X3 int64
	var X4, X5, X6, X7, X8, X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh, Yi, Yj int64
	var Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz int64
	var YA, YB, YC, us, ut, YD, uu, YE, YF, YG, YH, YI, YJ, YK, uv, uw int64
	var ux, bV, uy, uz, YL, uA, YM, YN, YO, uB, uC, uD, uE, uF, bW, uG int64
	var uH, YP, uI, YQ, YR, YS, uJ, uK, YT, YU, YV, YW, YX, YY, YZ, Y0 int64
	var Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, uL, uM int64
	var uN, uO, uP, uQ, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq int64
	var Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, uR, uS, ZB, ZC, ZD, ZE int64
	var uT, uU, g2, g3, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, uV, uW, uX, uY int64
	var uZ, ep, u0, u1, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, u2, u3, ZU, ZV, ZW int64
	var ZX, ZY, ZZ, Z0, Z1, C, u4, bw, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9 int64
	var aaa, aab, aac, aad, aae, aaf, aag, aah, u5, u6, u7, u8, g4, u9, va, aai int64
	var aaj, aak, aal, aam, aan, aao, vb, vc, vd, aap, aaq, aar, aas, aat, ve, aau int64
	var aav, aaw, aax, aay, vf, vg, vh, vi, vj, vk, vl, eq, vm, vn, vo, vp int64
	var bx, aaz, vq, vr, at, aaA, aaB, aaC, vs, aaD, aaE, vt, bX, vu, vv, aaF int64
	var aaG, aaH, aaI, aaJ, vw, vx, vy, aaK, aaL, vz, aaM, aaN, aaO, aaP, aaQ, vA int64
	var aaR, aaS, aaT, vB, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, vC int64
	var bY, vD, vE, aa5, aa6, aa7, aa8, aa9, vF, aba, abb, abc, abd, abe, abf, vG int64
	var vH, vI, abg, abh, vJ, vK, abi, abj, vL, abk, abl, abm, abn, abo, abp, abq int64
	var abr, abs, abt, abu, abv, abw, vM, vN, vO, vP, vQ, er, vR, vS, vT, vU int64
	var vV, vW, vX, vY, es, vZ, v0, v1, et, abx, aby, abz, abA, abB, abC, abD int64
	var abE, v2, v3, v4, v5, v6, v7, abF, abG, abH, abI, abJ, abK, abL, abM, abN int64
	var abO, abP, abQ, g5, g6, v8, abR, abS, abT, abU, abV, abW, abX, abY, abZ, ab0 int64
	var ab1, ab2, ab3, ab4, ab5, v9, wa, ab6, ab7, ab8, ab9, wb, wc, aca, acb, g7 int64
	var acc, acd, ace, g8, acf, acg, ach, aci, g9, ha, acj, ack, acl, acm, acn, aco int64
	var wd, by, acp, acq, acr, acs, act, acu, acv, acw, acx, acy, acz, acA, acB, acC int64
	var acD, hb, hc, we, acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP int64
	var acQ, acR, acS, acT, acU, acV, acW, aF, acX, acY, wf, wg, wh, wi, wj, eu int64
	var wk, wl, wm, wn, wo, wp, wq, wr, ev, ws, wt, wu, ew, acZ, ac0, ac1 int64
	var ac2, ac3, ac4, wv, ww, wx, wy, wz, wA, ac5, ac6, ac7, ac8, ac9, ada, wB int64
	var af, wC, wD, adb, adc, add, wE, l, hd, wF, he, wG, hf, wH, ade, wI float64
	var wJ, wK, wL, hg, wM, wN, wO, wP, wQ, wR, wS, wT, hh, wU, wV, wW float64
	var wX, hi, wY, wZ, w0, w1, hj, w2, w3, w4, w5, hk, w6, adf, aI, w7 float64
	var w8, w9, xa, hl, adg, adh, adi, xb, hm, adj, adk, adl, adm, adn, xc, xd float64
	var xe, xf, hn, ado, adp, adq, aJ, aK, xg, xh, xi, xj, ho, aL, adr, ads float64
	var hp, xk, adt, adu, xl, bZ, adv, adw, adx, xm, ady, xn, adz, xo, adA, adB float64
	var adC, adD, adE, adF, adG, adH, adI, adJ, adK, adL, adM, adN, aM, aN, aO, adO float64
	var adP, adQ, adR, adS, adT, xp, xq, xr, xs, hq, aP, aQ, aR, adU, adV, adW float64
	var adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec float64
	var aed, aee, aef, xt, ex, R, aeg, aeh, aei, aej, aek, ael, aS, xu, xv, xw float64
	var xx, hr, aem, aen, aT, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aU float64
	var ac, aey, aez, aeA, aeB, aeC, aV, D, xy, aeD, aeE, aeF, aeG, aeH, aeI, aW float64
	var aeJ, aeK, aeL, hs, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, aeX float64
	var xz, ht, aeY, aeZ, ae0, ae1, ae2, aX, aY, ae3, xA, xB, xC, xD, hu, ae4 float64
	var aG, aZ, a0, ae5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AA, AM, A8, DV, DW, Eo, Eq, Er, EA, EC, ED, E2, FA, F3, HE, IV
	am = 0
	xE = m.G0
	b = xE - 18960
	m.G0 = b
	i = b + 16712
	hv = -1
	f = am
	g = am
	h = am
	n = am
	c = am
	d = am
	e = am
	r = am
	t = 0
	u = am
	ad = am
	ae = am
	af = float64(0)
	bz = am
	cD = am
cp:
	switch hv + -1 {
	case 0:
		A = c
		y = d
		B = e
		E = r
		C = t
		F = u
		z = ad
		w = ae
		D = af
		G = bz
		lI = cD
		goto aZ
	case 1:
		do = f
		dp = g
		dq = h
		dr = n
		ds = r
		el = t
		dt = u
		du = ad
		dv = ae
		ex = af
		dw = bz
		kG = cD
		goto a0
	case 2:
		H = f
		I = g
		J = h
		K = n
		L = r
		Q = t
		N = u
		O = ad
		x = ae
		R = af
		P = bz
		kO = cD
		goto a1
	default:
	}
	if 33030144 <= uint32(b+16736) {
		goto a2
	}
	xF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(xF-(b+16736)) < 131073 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	Fn390(m, b+16736)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
a2:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	Jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = Jx
	Fn1867(m, b+15752, b+9328, 94048, 1160616)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mS
	wC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	Jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Jz
	Fn1867(m, b+15736, b+9312, 94136, 1160688)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mT
	wD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wD
	b0 = base.I32_wrap_i64(mS)
	if b0 != 7 {
		goto cq
	}
	if base.I32_trunc_sat_f64_u(wC) == 0 {
		goto d
	}
cq:
	if b0 != 33 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = JB
	xJ = 0
	xK = m.G0
	ag = xK - 48
	m.G0 = ag
	hw = *(*int32)(unsafe.Add(a, _consts[146]))
	adb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	ey = hw + base.I32_trunc_sat_f64_u(adb)
	xL = *(*int32)(unsafe.Add(a, uint32(ey)))
	if xL == xJ {
		goto cs
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if xM != 0 {
		goto ct
	}
cs:
	mU = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = mU
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = mU
j:
	mW = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = mW
	JC = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = JC
	hx = base.I32_wrap_i64(mW)
	if hx == 33 {
		goto cu
	}
	if hx != 6 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 4665131079630323712
a3:
	m.G0 = ag + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = JG
	hy = 7664
	hz = 6
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if mX&-129 == 67 {
		goto cw
	}
	ce = 0
k:
	wE = base.F64_convert_i32_s(ce)
cx:
	if base.F64_eq(wE, float64(0)) != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = JI
	Fn1867(m, b+15704, b+8912, 67896, 1160760)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d6
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mY
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d6
	j = *(*int32)(unsafe.Add(a, _consts[146]))
	k = j + l1
	hd = *(*float64)(unsafe.Add(a, uint32(k)+1752))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1760)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hd
	wF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if d6 != 1 {
		goto cz
	}
	if cE != 1 {
		goto l
	}
	if base.F64_eq(wF, hd) != 0 {
		goto L
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	he = *(*float64)(unsafe.Add(a, uint32(k)+856))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.I64_extend_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = he
	wG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if mZ != 1 {
		goto cA
	}
	if cF != 1 {
		goto m
	}
	if base.F64_eq(wG, he) != 0 {
		goto M
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	hf = *(*float64)(unsafe.Add(a, uint32(k)+952))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = base.I64_extend_i32_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hf
	wH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if m0 != 1 {
		goto cB
	}
	if cG != 1 {
		goto n
	}
	if base.F64_eq(wH, hf) != 0 {
		goto N
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = d7
	m1 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m1
	ade = *(*float64)(unsafe.Add(a, uint32(k)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ade
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = m1
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = JV
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d7
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = JX
	Fn1159(m, b+10488, b+1616, b+1600, b+1584)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if 1 < uint64(m2+-1) {
		goto cC
	}
	wI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	wJ = float64(0)
	if base.F64_gt(wI, wJ)|base.F64_lt(wI, wJ) == 1 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = KL
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = KM
	Fn181(m, b+10408, l1, b+1440)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gv
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = KN
	if 1 < uint64(gv+-1) {
		goto cD
	}
	wQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	wR = float64(0)
	if base.F64_gt(wQ, wR)|base.F64_lt(wQ, wR) == 1 {
		goto a6
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Mk
	Fn1867(m, b+10088, b+768, 31320, 1230672)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nR
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ml
	hV = base.I32_wrap_i64(nR)
	if hV != 33 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Mn
	ze = 0
	zf = m.G0
	ah = zf - 48
	m.G0 = ah
	hW = *(*int32)(unsafe.Add(a, _consts[146]))
	adg = *(*float64)(unsafe.Add(a, uint32(b+752)))
	eL = hW + base.I32_trunc_sat_f64_u(adg)
	zg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if zg == ze {
		goto cF
	}
	zh = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if zh != 0 {
		goto cG
	}
cF:
	nS = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = nS
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = nS
o:
	nU = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = nU
	Mo = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = Mo
	hX = base.I32_wrap_i64(nU)
	if hX == 33 {
		goto cH
	}
	if hX != 6 {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 4665131079630323712
a7:
	m.G0 = ah + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Ms
	hY = b + 736
	hZ = 7648
	h0 = 8
	nV = *(*int64)(unsafe.Add(a, uint32(hY)+8))
	if nV&-129 == 67 {
		goto cJ
	}
	ch = 0
p:
	hm = base.F64_convert_i32_s(ch)
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hm
	if base.F64_eq(hm, float64(0)) != 0 {
		goto cL
	}
	zm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zm != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 18960
	return
cN:
	wB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wB
	*(*int64)(unsafe.Add(a, uint32(l0))) = wB
	goto c
g:
	goto cN
a:
	Jh = int32(m.ExcTag)
	ac9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Jh == 0 {
		goto cO
	}
	m.ExcPending = 1
cP:
	return
q:
	I0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if I0 != 72 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	mA = 72
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1)+uint32(_consts[172]))))
	gm = d1 * 12
	d2 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[173])))
	I1 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[174])))
	if uint32(I1) <= uint32(d2) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[173]))) = d2 + mB
	I2 = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(I2+int32(uint32(d2)>>4)))) = uint8(mA)
	d3 = d2
cS:
	gn = an + d3
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = d3 + 16
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	*(*int64)(unsafe.Add(a, uint32(gn)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	mC = 72
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1)+uint32(_consts[172]))))
	gp = d1 * 12
	d4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[173])))
	I4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[174])))
	if uint32(I4) <= uint32(d4) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[173]))) = d4 + mD
	I5 = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(I5+int32(uint32(d4)>>4)))) = uint8(mC)
	cc = d4
cU:
	d5 = an + cc
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = cc + 16
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = acX
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = acY
	mE = b + 2576
	aZ = *(*float64)(unsafe.Add(a, uint32(mE)))
	wf = *(*int64)(unsafe.Add(a, uint32(mE)+8))
	wg = wf + -1
	if 3 < uint64(wg) {
		goto O
	}
	switch base.I32_wrap_i64(wg) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto cV
	}
	wh = base.I64_reinterpret_f64(aZ)
	if 18444492273895866367 < uint64(wh) {
		goto cW
	}
	wi = wh
cX:
	eu = wi
a8:
	I9 = 0
	Ja = *(*int32)(unsafe.Add(a, _consts[146]))
	mI = Ja + cc
	*(*int32)(unsafe.Add(a, uint32(mI))) = 1
	if eu == 0 {
		goto cY
	}
	wk = eu
cZ:
	*(*int64)(unsafe.Add(a, uint32(mI+I9)+16)) = wk
	wl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = wl
	wm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = wm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = wm
	mJ = b + 2560
	a0 = *(*float64)(unsafe.Add(a, uint32(mJ)))
	wn = *(*int64)(unsafe.Add(a, uint32(mJ)+8))
	wo = wn + -1
	if 3 < uint64(wo) {
		goto P
	}
	switch base.I32_wrap_i64(wo) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto c0
	}
	wp = base.I64_reinterpret_f64(a0)
	if 18444492273895866367 < uint64(wp) {
		goto c1
	}
	wq = wp
c2:
	ev = wq
a9:
	Jd = *(*int32)(unsafe.Add(a, _consts[146]))
	mN = Jd + cc
	*(*int32)(unsafe.Add(a, uint32(mN))) = 2
	if ev == 0 {
		goto c3
	}
	ws = ev
c4:
	*(*int64)(unsafe.Add(a, uint32(mN+8)+16)) = ws
	*(*int32)(unsafe.Add(a, uint32(d5))) = 2
	wt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = wt
	wu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = wu
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_convert_i32_u(d3)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = acZ
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ac1
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ac2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = wt
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ac3
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ew
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ac4
	Fn994(m, b+10904, b+2544, b+2528, b+2512, b+2496, b+2480)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	goto g
aZ:
	if lI != 0 {
		goto c5
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if Hf == 6 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[184]))
	lJ = Fn1738(m, Hg, 6)
	a = m.M
	Hi = *(*int32)(unsafe.Add(a, _consts[146]))
	lK = lJ + Hi
	*(*int32)(unsafe.Add(a, uint32(lK)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Hh + 267
	xy = base.F64_convert_i32_u(lJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = xy
	u4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = u4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = xy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = u4
c6:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = bw
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = Z3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = bw
	Z4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = aab
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = aaf
	Fn210(m, b+14648, b+6992, l1, b+6976, b+6960, b+6944, b+6928, b+6912, b+6896, b+6880, b+6864)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = aah
	Fn1867(m, b+14632, b+6848, 93984, 1213104)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = u6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = u6
	Fn1867(m, b+14616, b+6832, 83048, 1213176)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = u8
	g4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = g4
	u9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = u9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = u9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = u7
	Hm = m.G0
	bi = Hm - 32
	m.G0 = bi
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if va != g4 {
		goto c7
	}
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	aeD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	aeE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	dO = base.B2i32(aai == 1) & base.F64_eq(aeD, aeE)
Q:
	m.G0 = bi + 32
	if dO == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aan = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = aan
	aao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = aao
	Fn1867(m, b+14584, b+6784, 93984, 1213248)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = vc
	Fn1867(m, b+14568, b+6768, 94304, 1213320)
	a = m.M
	Hp = m.ExcPending
	if Hp != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vd
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aap
	if base.I32_wrap_i64(vd) != 72 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
	aeH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	Hq = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(aeH))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(Hq)
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 0
	ve = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ve
	aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if aau != ve {
		goto da
	}
	aeI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.F64_gt(aeI, float64(0)) != 0 {
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = acD
	Fn1867(m, b+14376, b+6544, 93984, 1213392)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = hc
	Fn1867(m, b+14360, b+6528, 83048, 1213464)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = we
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = acE
	if base.I32_wrap_i64(we) != 1 {
		goto db
	}
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = acG
dc:
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = acK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	ae4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(ae4, float64(-1))
	IS = *(*int32)(unsafe.Add(a, uint32(y)))
	if IS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	Fn1758(m, 42, 67216)
	a = m.M
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	goto b
R:
	F6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if F6 != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Fn1758(m, 42, 67216)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	goto b
bc:
	*(*int32)(unsafe.Add(a, _consts[243])) = li + -1
	U = H
	V = I
	W = J
	X = K
	Y = L
	ab = Q
	T = N
	Z = O
	S = x
	ac = R
	aa = P
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = WW
	Fn1867(m, b+11816, b+3952, 93984, 1217136)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = gZ
	Fn1867(m, b+11800, b+3936, 83048, 1217208)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = t2
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = WX
	if base.I32_wrap_i64(t2) != 1 {
		goto df
	}
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = WZ
dg:
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = W3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	aeo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(aeo, float64(-1))
	FE = *(*int32)(unsafe.Add(a, uint32(I)))
	if FE != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Fn1758(m, 42, 67216)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	goto b
di:
	FA = 0
	*(*int32)(unsafe.Add(a, _consts[243])) = fH + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	WT = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = WT
	WU = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = WU
	U = do
	V = dp
	W = dq
	X = dr
	Y = ds
	ab = el
	T = dt
	Z = du
	S = dv
	ac = ex
	aa = dw
	goto R
a1:
	if kO != 0 {
		goto dj
	}
	td = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = td
	te = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = te
	Vq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Vt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Vu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Vx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = Vx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = Vw
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = Vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = te
	Fn196(m, b+12088, l1, b+4320, b+4304, b+4288, b+4272)
	a = m.M
	EH = m.ExcPending
	if EH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = VB
	Fn1867(m, b+12072, b+4256, 93984, 1216848)
	a = m.M
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = tg
	Fn1867(m, b+12056, b+4240, 83048, 1216920)
	a = m.M
	EJ = m.ExcPending
	if EJ != 0 {
		goto a
	}
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ti
	gV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = gV
	tj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = tj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = th
	EK = m.G0
	bd = EK - 32
	m.G0 = bd
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	if tk != gV {
		goto dk
	}
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	aeg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	aeh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	dx = base.B2i32(VC == 1) & base.F64_eq(aeg, aeh)
T:
	m.G0 = bd + 32
	if dx == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = VI
	Fn1867(m, b+12024, b+4192, 93984, 1216992)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = tm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tm
	Fn1867(m, b+12008, b+4176, 94304, 1217064)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = tn
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = VJ
	if base.I32_wrap_i64(tn) != 72 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
	aek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	EO = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aek))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(EO)
dm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = 0
	to = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = to
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if VO != to {
		goto dn
	}
	ael = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.F64_gt(ael, float64(0)) != 0 {
		goto bd
	}
	goto S
a0:
	fH = *(*int32)(unsafe.Add(a, _consts[243]))
	if kG != 0 {
		goto di
	}
	EA = 0
	kH = fH + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = kH
	EB = *(*int32)(unsafe.Add(a, _consts[286]))
	if fH < EB {
		kL = kH
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = do
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dw
	EC = 0
	kI = *(*int32)(unsafe.Add(a, _consts[243]))
	fI = *(*int32)(unsafe.Add(a, _consts[286]))
	if kI <= fI {
		kJ = fI
		goto do
	}
	fJ = fI
dp:
	if fJ != 0 {
		goto dq
	}
	cq = 8
dr:
	if cq < kI {
		fJ = cq
		goto dp
	}
	*(*int32)(unsafe.Add(a, _consts[286])) = cq
	kJ = cq
do:
	ED = 0
	EE = *(*int32)(unsafe.Add(a, _consts[287]))
	kK = Fn386(m, EE, kJ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[287])) = kK
	if kK != 0 {
		goto ds
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = Oh
	Fn1867(m, b+16656, b+8864, 68104, 1160832)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Oj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = Ol
	Fn1867(m, b+15688, b+8848, 67952, 1160904)
	a = m.M
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = On
	Fn1867(m, b+15672, b+8832, 67200, 1160976)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = gP
	Fn1867(m, b+15656, b+8816, 68096, 1161048)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gQ
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gQ
	if base.I32_wrap_i64(gQ) != 0 {
		goto bf
	}
	adr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(adr) != 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
bf:
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Op
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))))
	if o4 == 6 {
		o6 = o4
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Al = 0
	Am = *(*int32)(unsafe.Add(a, _consts[184]))
	is = Fn1738(m, Al, 6)
	a = m.M
	An = *(*int32)(unsafe.Add(a, _consts[146]))
	it = is + An
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(it))) = Am + 175
	o5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = o5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(is)
	o6 = o5
dt:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = Or
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = bq
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = Ot
	Fn341(m, b+16544, b+8800, l1, b+8784, b+8768, b+8752)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if o7 == 0 {
		goto h
	}
	if o7 != 7 {
		goto du
	}
	ads = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(ads) == 0 {
		goto h
	}
du:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	hp = *(*float64)(unsafe.Add(a, uint32(k)+1880))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = base.I64_extend_i32_u(cY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = hp
	xk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if o8 != 1 {
		goto dv
	}
	iu = b + 16592
	if cY != 1 {
		a2 = iu
		goto e
	}
	if base.F64_eq(xk, hp) != 0 {
		goto h
	}
	a2 = iu
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	o9 = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Aq = 3
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[316])))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(iw<<1)+uint32(_consts[172]))))
	e1 = iw * 12
	cZ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[173])))
	Ar = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[174])))
	if uint32(Ar) <= uint32(cZ) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[173]))) = cZ + ix
	As = *(*int32)(unsafe.Add(a, _consts[175]))
	At = 72
	*(*uint8)(unsafe.Add(a, uint32(As+int32(uint32(cZ)>>4)))) = uint8(At)
	o = cZ
dx:
	iy = 0
	Av = *(*int32)(unsafe.Add(a, _consts[146]))
	c0 = Av + o
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = iy
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = Aq
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(c0))) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = OB
	Fn1867(m, b+15608, b+8704, 94096, 1162200)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = pc
	Fn1834(m, o, 0, b+8688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = OD
	Fn1834(m, o, 1, b+8672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = OF
	Fn1834(m, o, 2, b+8656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(o)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = OH
	Fn1867(m, b+15592, b+8640, 93984, 1162272)
	a = m.M
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pd
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = OI
	if base.I32_wrap_i64(pd) != 7 {
		goto dy
	}
	adt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(adt) == 0 {
		goto dz
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = OK
	Fn1867(m, b+15576, b+8624, 93984, 1162344)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = gS
	Fn1867(m, b+15560, b+8608, 94304, 1162416)
	a = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pe
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ed
	p = ed & 4294967295
	adu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	iz = base.I32_trunc_sat_f64_u(adu)
	c1 = j + iz
	xl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iA = base.I32_wrap_i64(pf)
	iB = -129
	iC = 67
	c2 = base.I32_wrap_i64(ed)
	aH = r
	bZ = float64(0)
dA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bZ
	pg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pg
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = OL
	AA = base.B2i32(c2 != 72)
	if c2 != 72 {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	AB = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(AB)
dC:
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if OO != 1 {
		goto bg
	}
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if OP != 1 {
		goto bg
	}
	adv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	adw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if base.F64_lt(adv, adw) != 0 {
		goto bh
	}
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ik = 72
	il = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il<<1)+uint32(_consts[172]))))
	eZ = il * 12
	cW = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[173])))
	z7 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[174])))
	if uint32(z7) <= uint32(cW) {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[173]))) = cW + im
	z8 = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(z8+int32(uint32(cW)>>4)))) = uint8(ik)
	ck = cW
dE:
	cX = j + ck
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = ck + 16
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 2
	oO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = oO
	oP = 4643228808005025792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = oP
	in = b + 2000
	aL = *(*float64)(unsafe.Add(a, uint32(in)))
	oQ = *(*int64)(unsafe.Add(a, uint32(in)+8))
	oR = oQ + -1
	if 3 < uint64(oR) {
		goto U
	}
	switch base.I32_wrap_i64(oR) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto dF
	}
	oS = base.I64_reinterpret_f64(aL)
	if 18444492273895866367 < uint64(oS) {
		goto dG
	}
	oT = oS
dH:
	ec = oT
bi:
	Ac = 0
	Ad = *(*int32)(unsafe.Add(a, _consts[146]))
	ir = Ad + ck
	*(*int32)(unsafe.Add(a, uint32(ir))) = 1
	if ec == 0 {
		goto dI
	}
	oV = ec
dJ:
	*(*int64)(unsafe.Add(a, uint32(ir+Ac)+16)) = oV
	*(*int32)(unsafe.Add(a, uint32(cX))) = 1
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = bp
	oW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = oW
	oX = 4643228808005025792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = oX
	oY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = oY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = base.F64_convert_i32_u(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oW
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Od
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = oY
	Fn214(m, b+10728, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ap
	Fn471(m, b+10648, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Of
	Fn1756(m, b+1856)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = NV
	Fn1867(m, b+10584, b+1808, 67912, 1227576)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = NX
	Fn1867(m, b+10568, b+1792, 67928, 1227648)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oK
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = NZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = oJ
	Fn1159(m, b+16720, b+1776, b+1760, b+1744)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	N0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = N1
	Fn1867(m, b+10536, b+1728, 93744, 1227720)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gM
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = N2
	if 1 < uint64(gM+-1) {
		goto dK
	}
	xg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	xh = float64(0)
	if base.F64_gt(xg, xh)|base.F64_lt(xg, xh) == 1 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	N5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	N8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = N8
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N7
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Oc
	Fn197(m, b+10504, l1, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	oN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oN
	*(*int64)(unsafe.Add(a, uint32(l0))) = oN
	goto c
d:
	nr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nr
	*(*int64)(unsafe.Add(a, uint32(l0))) = nr
	goto c
cr:
	wE = base.F64_convert_i32_u(base.B2i32(2 < uint32(b0&-5)) & base.B2i32(b0&-129 != 67))
	goto cx
ct:
	xN = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	bE = *(*int64)(unsafe.Add(a, uint32(hw+xN)))
	if bE == 0 {
		mV = 0
		*(*int64)(unsafe.Add(a, uint32(ag)+40)) = mV
		*(*int64)(unsafe.Add(a, uint32(ag)+32)) = mV
		goto j
	}
	if !(18444492273895866367 < uint64(bE)) {
		*(*int64)(unsafe.Add(a, uint32(ag)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ag)+32)) = bE
		goto j
	}
	if bE&4398046511104 != 0 {
		Fn1739(m, ag+32, bE)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = int64(uint64(bE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ag)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bE))
	goto j
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 4665148671816368128
	goto a3
cu:
	JD = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = JE
	Fn732(m, ag+32, ag)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 195
	adc = *(*float64)(unsafe.Add(a, uint32(ag)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(adc))
	goto a3
cw:
	add = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	ez = base.I32_trunc_sat_f64_u(add)
	if hy == ez {
		ce = 1
		goto k
	}
	xO = 0
	eA = *(*int32)(unsafe.Add(a, _consts[146]))
	eB = eA + ez
	xP = *(*int32)(unsafe.Add(a, uint32(eB)))
	if xP != hz {
		goto dL
	}
	if mX == 195 {
		goto dM
	}
	xQ = Fn1848(m, hy, ez, hz)
	a = m.M
	ce = xQ
	goto k
dL:
	ce = xO
	goto k
dM:
	xR = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	xS = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[367])))
	xT = *(*int32)(unsafe.Add(a, uint32(eB+6)))
	xU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[368])))
	ce = base.B2i32(xR == xS) & base.B2i32(xT == xU)
	goto k
cy:
	if b0&-129 != 67 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	J9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Ka
	Fn1867(m, b+9560, b+9072, 83880, 1231032)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = m5
	wM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wM
	if base.I32_wrap_i64(m5) == 7 {
		goto dO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4607182418800017408
dP:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = m7
	Fn1867(m, b+9544, b+9056, 83024, 1231392)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Kc
	Fn1867(m, b+9528, b+9040, 80136, 1231464)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = na
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = Ke
	Fn1867(m, b+9512, b+9024, 82912, 1231536)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = nc
	Fn256(m, b+9496, l1, b+9008, b+8992, b+8976, b+8960)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Km
	yc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if yc != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	goto b
cz:
	hA = base.I32_wrap_i64(d6)
	if hA&-129 != 67 {
		goto dR
	}
	if cE&127 == 67 {
		goto dS
	}
dR:
	if hA != cE {
		goto l
	}
	if base.I32_trunc_sat_f64_u(wF) != base.I32_trunc_sat_f64_u(hd) {
		goto l
	}
	goto L
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = JK
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = JM
	xW = Fn1850(m, b+8896, b+8880)
	a = m.M
	if xW != 0 {
		goto L
	}
	goto l
cA:
	hB = base.I32_wrap_i64(mZ)
	if hB&-129 != 67 {
		goto dT
	}
	if cF&127 == 67 {
		goto dU
	}
dT:
	if hB != cF {
		goto m
	}
	if base.I32_trunc_sat_f64_u(wG) != base.I32_trunc_sat_f64_u(he) {
		goto m
	}
	goto M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = JQ
	xX = Fn1850(m, b+2032, b+2016)
	a = m.M
	if xX != 0 {
		goto M
	}
	goto m
cB:
	hC = base.I32_wrap_i64(m0)
	if hC&-129 != 67 {
		goto dV
	}
	if cG&127 == 67 {
		goto dW
	}
dV:
	if hC != cG {
		goto n
	}
	if base.I32_trunc_sat_f64_u(wH) != base.I32_trunc_sat_f64_u(hf) {
		goto n
	}
	goto N
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = JU
	xY = Fn1850(m, b+1840, b+1824)
	a = m.M
	if xY != 0 {
		goto N
	}
	goto n
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	x3 = 0
	x4 = *(*int32)(unsafe.Add(a, _consts[184]))
	hD = Fn1738(m, x3, 6)
	a = m.M
	x5 = *(*int32)(unsafe.Add(a, _consts[146]))
	hE = hD + x5
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(hE))) = x4 + 271
	m3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = m3
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(hD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = m3
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = J0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bm
	J1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = J1
	J2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = J5
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = J8
	Fn211(m, b+10424, b+1552, l1, b+1536, b+1520, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	m4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m4
	*(*int64)(unsafe.Add(a, uint32(l0))) = m4
	goto c
cC:
	if m2 == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = JZ
	eC = b + 1568
	gu = *(*int64)(unsafe.Add(a, uint32(eC)+8))
	if gu != 1 {
		goto dX
	}
	wK = *(*float64)(unsafe.Add(a, uint32(eC)))
	wL = float64(0)
	cH = base.F64_gt(wK, wL) | base.F64_lt(wK, wL)
V:
	if cH == 0 {
		goto a5
	}
	goto a4
dX:
	hg = *(*float64)(unsafe.Add(a, uint32(eC)))
	if gu&-129 == 67 {
		x0 = 0
		x1 = *(*int32)(unsafe.Add(a, _consts[146]))
		x2 = *(*int32)(unsafe.Add(a, uint32(x1+base.I32_trunc_sat_f64_u(hg))))
		cH = base.B2i32(x2 != x0)
		goto V
	}
	if gu == 4 {
		cH = base.F64_ne(hg, float64(0))
		goto V
	}
	cH = base.B2i32(base.I32_trunc_sat_f64_u(hg) != 0)
	goto V
dN:
	switch b0 + -1 {
	case 0, 3:
		goto dY
	default:
		goto d
	}
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	hF = base.I32_trunc_sat_f64_u(wM)
	if hF != 0 {
		goto dZ
	}
	wN = float64(0)
d0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wN
	if hF == 0 {
		goto d
	}
	goto dP
dZ:
	wN = float64(1)
	goto d0
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Kq
	Fn529(m, b+9480, b+8944, 82912, b+8928, 1231608, 1)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	goto d
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Ks
	Fn1867(m, b+9464, b+9264, 83880, 1231680)
	a = m.M
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ne
	wO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wO
	if base.I32_wrap_i64(ne) == 7 {
		goto d1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4607182418800017408
d2:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = ng
	Fn1867(m, b+9448, b+9248, 83024, 1231752)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nh
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nk
	nl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = nl
	nm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = nm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = nk
	Fn740(m, b+9432, b+9232, b+9216)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Ku
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = Kw
	Fn1867(m, b+9400, b+9200, 80136, 1231824)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = no
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = no
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = nn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Ky
	Fn1867(m, b+9384, b+9184, 82912, 1231896)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = KE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = np
	Fn256(m, b+9368, l1, b+9168, b+9152, b+9136, b+9120)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = KG
	yl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if yl != 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	goto b
d1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	hG = base.I32_trunc_sat_f64_u(wO)
	if hG != 0 {
		goto d4
	}
	wP = float64(0)
d5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wP
	if hG == 0 {
		goto d
	}
	goto d2
d4:
	wP = float64(1)
	goto d5
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = KK
	Fn529(m, b+9352, b+9104, 82912, b+9088, 1231968, 1)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	goto d
a6:
	ys = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if ys != 6 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = KR
	Fn993(m, b+10392, b+1344)
	a = m.M
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	if 1 < uint64(ns+-1) {
		goto d7
	}
	wU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	wV = float64(0)
	if base.F64_gt(wU, wV)|base.F64_lt(wU, wV) == 1 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Lb
	Fn1170(m, b+10344, b+1248, b+1232)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ld
d8:
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Lf
d9:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gA
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Lg
	if 1 < uint64(gA+-1) {
		goto ea
	}
	wY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	wZ = float64(0)
	if base.F64_gt(wY, wZ)|base.F64_lt(wY, wZ) != 1 {
		goto f
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Lk
	Fn1168(m, b+16720, b+1200)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Lm
	Fn1867(m, b+10312, b+1184, 4384, 1230312)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gC
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ln
	if 1 < uint64(gC+-1) {
		goto ec
	}
	w2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	w3 = float64(0)
	if base.F64_gt(w2, w3)|base.F64_lt(w2, w3) != 1 {
		goto W
	}
bn:
	nQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = nQ
	goto c
cD:
	if gv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = KP
	eD = b + 1424
	gw = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	if gw != 1 {
		goto ed
	}
	wS = *(*float64)(unsafe.Add(a, uint32(eD)))
	wT = float64(0)
	cI = base.F64_gt(wS, wT) | base.F64_lt(wS, wT)
X:
	if cI == 0 {
		goto f
	}
	goto a6
ed:
	hh = *(*float64)(unsafe.Add(a, uint32(eD)))
	if gw&-129 == 67 {
		yp = 0
		yq = *(*int32)(unsafe.Add(a, _consts[146]))
		yr = *(*int32)(unsafe.Add(a, uint32(yq+base.I32_trunc_sat_f64_u(hh))))
		cI = base.B2i32(yr != yp)
		goto X
	}
	if gw == 4 {
		cI = base.F64_ne(hh, float64(0))
		goto X
	}
	cI = base.B2i32(base.I32_trunc_sat_f64_u(hh) != 0)
	goto X
d6:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nw
	Fn1867(m, b+15784, b+1408, 66696, 1282944)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = K0
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = K5
	Fn1159(m, b+10328, b+1392, b+1376, b+1360)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = K7
	goto d9
bl:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nu
	Fn1867(m, b+10376, b+1312, 66696, 1230240)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gz
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = KX
	Fn1159(m, b+10360, b+1296, b+1280, b+1264)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = KZ
	goto d8
d7:
	if ns == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = KT
	eE = b + 1328
	gx = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	if gx != 1 {
		goto ee
	}
	wW = *(*float64)(unsafe.Add(a, uint32(eE)))
	wX = float64(0)
	cJ = base.F64_gt(wW, wX) | base.F64_lt(wW, wX)
Y:
	if cJ == 0 {
		goto bm
	}
	goto bl
ee:
	hi = *(*float64)(unsafe.Add(a, uint32(eE)))
	if gx&-129 == 67 {
		yt = 0
		yu = *(*int32)(unsafe.Add(a, _consts[146]))
		yv = *(*int32)(unsafe.Add(a, uint32(yu+base.I32_trunc_sat_f64_u(hi))))
		cJ = base.B2i32(yv != yt)
		goto Y
	}
	if gx == 4 {
		cJ = base.F64_ne(hi, float64(0))
		goto Y
	}
	cJ = base.B2i32(base.I32_trunc_sat_f64_u(hi) != 0)
	goto Y
ea:
	if gA == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Li
	eF = b + 1216
	gB = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	if gB != 1 {
		goto ef
	}
	w0 = *(*float64)(unsafe.Add(a, uint32(eF)))
	w1 = float64(0)
	cK = base.F64_gt(w0, w1) | base.F64_lt(w0, w1)
Z:
	if cK == 0 {
		goto f
	}
	goto eb
ef:
	hj = *(*float64)(unsafe.Add(a, uint32(eF)))
	if gB&-129 == 67 {
		yB = 0
		yC = *(*int32)(unsafe.Add(a, _consts[146]))
		yD = *(*int32)(unsafe.Add(a, uint32(yC+base.I32_trunc_sat_f64_u(hj))))
		cK = base.B2i32(yD != yB)
		goto Z
	}
	if gB == 4 {
		cK = base.F64_ne(hj, float64(0))
		goto Z
	}
	cK = base.B2i32(base.I32_trunc_sat_f64_u(hj) != 0)
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	hH = int32(*(*uint8)(unsafe.Add(a, _consts[457])))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hH<<1)+uint32(_consts[172]))))
	eH = hH * 12
	cM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[173])))
	yJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[174])))
	if uint32(yJ) <= uint32(cM) {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[173]))) = cM + hI
	yK = *(*int32)(unsafe.Add(a, _consts[175]))
	yL = 72
	*(*uint8)(unsafe.Add(a, uint32(yK+int32(uint32(cM)>>4)))) = uint8(yL)
	cf = cM
eh:
	yN = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[146]))
	cN = hJ + cf
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = yN
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = 4
	hK = cf + 16
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	base.MemoryFill(m, hJ+hK, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+cf))) = 0
	w6 = base.F64_convert_i32_u(cf)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = w6
	gE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = w6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gE
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	nx = gE
ei:
	if base.I32_wrap_i64(nx) != 72 {
		goto ej
	}
	adf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	yO = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(adf))+12))
	if yO == 0 {
		goto ek
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nz
	Fn1867(m, b+10296, b+1072, 68168, 1230456)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Lr
	Fn1867(m, b+10280, b+1056, 4392, 1230528)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Lv
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nC
	Fn1159(m, b+10264, b+1040, b+1024, b+1008)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Lx
el:
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LK
em:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = LY
	Fn1168(m, b+10168, b+928)
	a = m.M
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = nO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nO
	Fn1867(m, b+10152, b+912, 4384, 1230384)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gF
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = LZ
	if 1 < uint64(gF+-1) {
		goto en
	}
	w7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	w8 = float64(0)
	if base.F64_gt(w7, w8)|base.F64_lt(w7, w8) != 1 {
		goto aa
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	y9 = 0
	za = *(*int32)(unsafe.Add(a, _consts[184]))
	hT = Fn1738(m, y9, 6)
	a = m.M
	zb = *(*int32)(unsafe.Add(a, _consts[146]))
	hU = hT + zb
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(hU))) = za + 271
	nP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nP
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(hT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nP
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Ma
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	Mb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Mi
	Fn211(m, b+10104, b+880, l1, b+864, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	goto bn
ec:
	if gC == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Lp
	eG = b + 1168
	gD = *(*int64)(unsafe.Add(a, uint32(eG)+8))
	if gD != 1 {
		goto ep
	}
	w4 = *(*float64)(unsafe.Add(a, uint32(eG)))
	w5 = float64(0)
	cL = base.F64_gt(w4, w5) | base.F64_lt(w4, w5)
ab:
	if cL != 0 {
		goto bn
	}
	goto W
ep:
	hk = *(*float64)(unsafe.Add(a, uint32(eG)))
	if gD&-129 == 67 {
		yG = 0
		yH = *(*int32)(unsafe.Add(a, _consts[146]))
		yI = *(*int32)(unsafe.Add(a, uint32(yH+base.I32_trunc_sat_f64_u(hk))))
		cL = base.B2i32(yI != yG)
		goto ab
	}
	if gD == 4 {
		cL = base.F64_ne(hk, float64(0))
		goto ab
	}
	cL = base.B2i32(base.I32_trunc_sat_f64_u(hk) != 0)
	goto ab
eg:
	yM = Fn1760(m, hI, 72)
	a = m.M
	cf = yM
	goto eh
ej:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nM
	Fn1867(m, b+10200, b+1152, 68168, 1283016)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = LM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = LO
	Fn1867(m, b+15768, b+1136, 4392, 1283088)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = LU
	Fn1159(m, b+10184, b+1120, b+1104, b+1088)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LW
	goto em
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Lz
	Fn1867(m, b+10248, b+992, 4392, 1230600)
	a = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = LB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	hM = 72
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(hL<<1)+uint32(_consts[172]))))
	eI = hL * 12
	cO = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[173])))
	yT = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[174])))
	if uint32(yT) <= uint32(cO) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[173]))) = cO + hN
	yU = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(yU+int32(uint32(cO)>>4)))) = uint8(hM)
	cg = cO
er:
	cP = j + cg
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = cg + 16
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = LD
	hO = b + 976
	aI = *(*float64)(unsafe.Add(a, uint32(hO)))
	nE = *(*int64)(unsafe.Add(a, uint32(hO)+8))
	nF = nE + -1
	if 3 < uint64(nF) {
		goto ac
	}
	switch base.I32_wrap_i64(nF) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto es
	}
	nG = base.I64_reinterpret_f64(aI)
	if 18444492273895866367 < uint64(nG) {
		goto et
	}
	nH = nG
eu:
	d8 = nH
bo:
	yY = 0
	yZ = *(*int32)(unsafe.Add(a, _consts[146]))
	hS = yZ + cg
	*(*int32)(unsafe.Add(a, uint32(hS))) = 1
	if d8 == 0 {
		goto ev
	}
	nJ = d8
ew:
	*(*int64)(unsafe.Add(a, uint32(hS+yY)+16)) = nJ
	*(*int32)(unsafe.Add(a, uint32(cP))) = 1
	nK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = nK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = LG
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nK
	Fn804(m, b+10232, b+960, b+944)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = LH
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = LI
	goto el
eq:
	yV = Fn1760(m, hN, hM)
	a = m.M
	cg = yV
	goto er
ac:
	d8 = nE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aI)) | -2251799813685248
	goto bo
es:
	if base.F64_ge(aI, float64(0)) == 0 {
		goto ex
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		goto ac
	}
ex:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto bp
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto bp
	}
	hR = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
ey:
	d8 = base.I64_extend_i32_u(hR) | -2212217395085312
	goto bo
et:
	nH = 9221120237041090560
	goto eu
bp:
	yW = 0
	hP = Fn1738(m, yW, 4)
	a = m.M
	yX = *(*int32)(unsafe.Add(a, _consts[146]))
	eJ = hP + yX
	nI = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(eJ)+8)) = nI
	*(*int32)(unsafe.Add(a, uint32(eJ))) = base.F64_lt(aI, float64(0))
	if uint64(nI) < 4294967296 {
		goto ez
	}
	hQ = 2
eA:
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hQ
	hR = hP
	goto ey
ez:
	hQ = 1
	goto eA
ev:
	nJ = -2243003720663040
	goto ew
aa:
	L6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))))
	nx = L6
	goto ei
en:
	if gF == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L0
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = L5
	eK = b + 896
	gG = *(*int64)(unsafe.Add(a, uint32(eK)+8))
	if gG != 1 {
		goto eB
	}
	w9 = *(*float64)(unsafe.Add(a, uint32(eK)))
	xa = float64(0)
	cQ = base.F64_gt(w9, xa) | base.F64_lt(w9, xa)
ad:
	if cQ != 0 {
		goto eo
	}
	goto aa
eB:
	hl = *(*float64)(unsafe.Add(a, uint32(eK)))
	if gG&-129 == 67 {
		y6 = 0
		y7 = *(*int32)(unsafe.Add(a, _consts[146]))
		y8 = *(*int32)(unsafe.Add(a, uint32(y7+base.I32_trunc_sat_f64_u(hl))))
		cQ = base.B2i32(y8 != y6)
		goto ad
	}
	if gG == 4 {
		cQ = base.F64_ne(hl, float64(0))
		goto ad
	}
	cQ = base.B2i32(base.I32_trunc_sat_f64_u(hl) != 0)
	goto ad
cE:
	if hV == 6 {
		goto eC
	}
	xb = float64(0)
eD:
	hm = xb
	goto cK
cG:
	zi = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bF = *(*int64)(unsafe.Add(a, uint32(hW+zi)))
	if bF == 0 {
		nT = 0
		*(*int64)(unsafe.Add(a, uint32(ah)+40)) = nT
		*(*int64)(unsafe.Add(a, uint32(ah)+32)) = nT
		goto o
	}
	if !(18444492273895866367 < uint64(bF)) {
		*(*int64)(unsafe.Add(a, uint32(ah)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ah)+32)) = bF
		goto o
	}
	if bF&4398046511104 != 0 {
		Fn1739(m, ah+32, bF)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = int64(uint64(bF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ah)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bF))
	goto o
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 4665148671816368128
	goto a7
cH:
	Mp = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = Mq
	Fn732(m, ah+32, ah)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 195
	adh = *(*float64)(unsafe.Add(a, uint32(ah)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(adh))
	goto a7
cJ:
	adi = *(*float64)(unsafe.Add(a, uint32(hY)))
	eM = base.I32_trunc_sat_f64_u(adi)
	if hZ == eM {
		ch = 1
		goto p
	}
	zj = 0
	eN = *(*int32)(unsafe.Add(a, _consts[146]))
	eO = eN + eM
	zk = *(*int32)(unsafe.Add(a, uint32(eO)))
	if zk != h0 {
		goto eE
	}
	if nV == 195 {
		goto eF
	}
	zl = Fn1848(m, hZ, eM, h0)
	a = m.M
	ch = zl
	goto p
eE:
	ch = zj
	goto p
eF:
	Mt = *(*int64)(unsafe.Add(a, uint32(eO+4)))
	Mu = *(*int64)(unsafe.Add(a, uint32(eN)+uint32(_consts[482])))
	Mv = *(*int64)(unsafe.Add(a, uint32(eO+4)))
	Mw = *(*int64)(unsafe.Add(a, uint32(eN)+uint32(_consts[482])))
	ch = base.B2i32(Mt == Mu) & base.B2i32(Mv == Mw)
	goto p
eC:
	xb = float64(1)
	goto eD
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = MO
	Fn1867(m, b+10008, b+720, 67896, 1230816)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	n2 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+880)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = n2
	adj = *(*float64)(unsafe.Add(a, uint32(k)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = adj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n1
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = MP
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n2
	ci = b + 704
	b1 = b + 688
	zs = m.G0
	a1 = zs - 32
	m.G0 = a1
	n3 = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	if n3 != 1 {
		goto eG
	}
	MQ = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	adk = *(*float64)(unsafe.Add(a, uint32(ci)))
	adl = *(*float64)(unsafe.Add(a, uint32(b1)))
	cR = base.B2i32(MQ == 1) & base.F64_eq(adk, adl)
ae:
	m.G0 = a1 + 32
	if cR == 0 {
		goto eH
	}
	MV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = M0
	Fn1867(m, b+9976, b+672, 69208, 1230888)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	M4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = M6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = M4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = M3
	Fn197(m, l0, l1, b+656, b+640, b+624, b+608)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	goto c
cM:
	nW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = nW
	nX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = My
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nW
	Fn529(m, b+10056, b+96, 94528, b+80, 1230744, 1)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ME
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = MG
	Fn188(m, b+10024, l1, b+64)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	MH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	MK = *(*int64)(unsafe.Add(a, uint32(l3)))
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ML
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nY
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b))) = MM
	Fn197(m, l0, l1, b+48, b+32, b+16, b)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	goto c
eG:
	h1 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	h2 = base.I32_wrap_i64(n3)
	if h2&-129 != 67 {
		goto eI
	}
	if h1&-129 == 67 {
		MR = *(*int64)(unsafe.Add(a, uint32(ci)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+24)) = MR
		MS = *(*int64)(unsafe.Add(a, uint32(ci)))
		*(*int64)(unsafe.Add(a, uint32(a1)+16)) = MS
		MT = *(*int64)(unsafe.Add(a, uint32(b1)))
		*(*int64)(unsafe.Add(a, uint32(a1))) = MT
		MU = *(*int64)(unsafe.Add(a, uint32(b1)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = MU
		zt = Fn1850(m, a1+16, a1)
		a = m.M
		cR = zt
		goto ae
	}
eI:
	if h2 != h1 {
		cR = 0
		goto ae
	}
	adm = *(*float64)(unsafe.Add(a, uint32(ci)))
	adn = *(*float64)(unsafe.Add(a, uint32(b1)))
	cR = base.B2i32(base.I32_trunc_sat_f64_u(adm) == base.I32_trunc_sat_f64_u(adn))
	goto ae
eH:
	n6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = n6
	n7 = 4678276840652013568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n7
	Fn993(m, b+9960, b+592)
	a = m.M
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	if 1 < uint64(n8+-1) {
		goto eJ
	}
	xc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	xd = float64(0)
	if base.F64_gt(xc, xd)|base.F64_lt(xc, xd) == 1 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Ni
	Fn1170(m, b+9912, b+496, b+480)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Nk
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Nm
	h3 = b + 464
	h4 = 68328
	h5 = 15
	ob = *(*int64)(unsafe.Add(a, uint32(h3)+8))
	if ob&-129 == 67 {
		goto eL
	}
	cj = 0
r:
	if cj == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Ns
	Fn1034(m, b+9896, b+448)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = od
	oe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = oe
	of = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = of
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = od
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oe
	Fn587(m, b+9880, b+432, b+416)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = og
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Nt
	eT = base.I32_wrap_i64(og)
	if eT < 6 {
		goto af
	}
	adp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.B2i32(eT == 7)&base.B2i32(base.I32_trunc_sat_f64_u(adp) == 0) != 0 {
		goto af
	}
	if eT|128 == 195 {
		goto af
	}
	oh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = oh
	oi = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = oi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Nv
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = oh
	Fn795(m, b+9848, b+400, b+384)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Nx
eN:
	oj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = oj
	ok = 4679433526884433920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = ok
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ok
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = NB
	Fn740(m, b+9816, b+368, b+352)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ol
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = NC
	eU = base.I32_wrap_i64(ol)
	if eU < 6 {
		goto ag
	}
	adq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if base.B2i32(eU == 7)&base.B2i32(base.I32_trunc_sat_f64_u(adq) == 0) != 0 {
		goto ag
	}
	if eU|128 == 195 {
		goto ag
	}
	om = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = om
	on = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = on
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = om
	Fn795(m, b+9784, b+336, b+320)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = NG
eO:
	oo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = oo
	op = 4679435725907689472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = op
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oo
	Fn740(m, b+9752, b+304, b+288)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = NM
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	h6 = 72
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(h7<<1)+uint32(_consts[172]))))
	eV = h7 * 12
	cT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[173])))
	zL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[174])))
	if uint32(zL) <= uint32(cT) {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[173]))) = cT + h8
	zM = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(zM+int32(uint32(cT)>>4)))) = uint8(h6)
	b2 = cT
eR:
	cU = j + b2
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = b2 + 16
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 2
	oq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = oq
	or = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = or
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = or
	h9 = b + 272
	aJ = *(*float64)(unsafe.Add(a, uint32(h9)))
	os = *(*int64)(unsafe.Add(a, uint32(h9)+8))
	ot = os + -1
	if 3 < uint64(ot) {
		goto ah
	}
	switch base.I32_wrap_i64(ot) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto eS
	}
	ou = base.I64_reinterpret_f64(aJ)
	if 18444492273895866367 < uint64(ou) {
		goto eT
	}
	ov = ou
eU:
	d9 = ov
bs:
	zQ = 0
	zR = *(*int32)(unsafe.Add(a, _consts[146]))
	id = zR + b2
	*(*int32)(unsafe.Add(a, uint32(id))) = 1
	if d9 == 0 {
		goto eV
	}
	ox = d9
eW:
	*(*int64)(unsafe.Add(a, uint32(id+zQ)+16)) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = NQ
	ie = b + 256
	aK = *(*float64)(unsafe.Add(a, uint32(ie)))
	oy = *(*int64)(unsafe.Add(a, uint32(ie)+8))
	oz = oy + -1
	if 3 < uint64(oz) {
		goto ai
	}
	switch base.I32_wrap_i64(oz) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto eX
	}
	oA = base.I64_reinterpret_f64(aK)
	if 18444492273895866367 < uint64(oA) {
		goto eY
	}
	oB = oA
eZ:
	ea = oB
bt:
	zU = *(*int32)(unsafe.Add(a, _consts[146]))
	ij = zU + b2
	*(*int32)(unsafe.Add(a, uint32(ij))) = 2
	if ea == 0 {
		goto e0
	}
	oD = ea
e1:
	*(*int64)(unsafe.Add(a, uint32(ij+8)+16)) = oD
	*(*int32)(unsafe.Add(a, uint32(cU))) = 2
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = bo
	oE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = oE
	oF = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = oF
	oG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = oG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = base.F64_convert_i32_u(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oE
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = NR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oG
	Fn214(m, b+9704, b+240, b+224, b+208, b+192)
	a = m.M
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oI
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn471(m, b+9624, b+176, b+160, b+144, b+128)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = NT
	Fn1756(m, b+112)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	goto b
bq:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oa
	Fn1867(m, b+9944, b+560, 66696, 1230960)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gJ
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Nc
	Fn1159(m, b+9928, b+544, b+528, b+512)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ne
	goto eK
eJ:
	if n8 == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = M8
	eP = b + 576
	gH = *(*int64)(unsafe.Add(a, uint32(eP)+8))
	if gH != 1 {
		goto e2
	}
	xe = *(*float64)(unsafe.Add(a, uint32(eP)))
	xf = float64(0)
	cS = base.F64_gt(xe, xf) | base.F64_lt(xe, xf)
aj:
	if cS == 0 {
		goto br
	}
	goto bq
e2:
	hn = *(*float64)(unsafe.Add(a, uint32(eP)))
	if gH&-129 == 67 {
		zw = 0
		zx = *(*int32)(unsafe.Add(a, _consts[146]))
		zy = *(*int32)(unsafe.Add(a, uint32(zx+base.I32_trunc_sat_f64_u(hn))))
		cS = base.B2i32(zy != zw)
		goto aj
	}
	if gH == 4 {
		cS = base.F64_ne(hn, float64(0))
		goto aj
	}
	cS = base.B2i32(base.I32_trunc_sat_f64_u(hn) != 0)
	goto aj
eL:
	ado = *(*float64)(unsafe.Add(a, uint32(h3)))
	eQ = base.I32_trunc_sat_f64_u(ado)
	if h4 == eQ {
		cj = 1
		goto r
	}
	zC = 0
	eR = *(*int32)(unsafe.Add(a, _consts[146]))
	eS = eR + eQ
	zD = *(*int32)(unsafe.Add(a, uint32(eS)))
	if zD != h5 {
		goto e3
	}
	if ob == 195 {
		goto e4
	}
	zE = Fn1848(m, h4, eQ, h5)
	a = m.M
	cj = zE
	goto r
e3:
	cj = zC
	goto r
e4:
	Nn = *(*int64)(unsafe.Add(a, uint32(eS+4)))
	No = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[545])))
	Np = *(*int64)(unsafe.Add(a, uint32(eS+11)))
	Nq = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[546])))
	cj = base.B2i32(Nn == No) & base.B2i32(Np == Nq)
	goto r
eM:
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = NO
	goto eP
af:
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Nz
	goto eN
ag:
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = NI
	goto eO
eQ:
	zN = Fn1760(m, h8, h6)
	a = m.M
	b2 = zN
	goto eR
ah:
	d9 = os<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aJ)) | -2251799813685248
	goto bs
eS:
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto e5
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		goto ah
	}
e5:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto bu
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto bu
	}
	ic = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
e6:
	d9 = base.I64_extend_i32_u(ic) | -2212217395085312
	goto bs
eT:
	ov = 9221120237041090560
	goto eU
bu:
	zO = 0
	ia = Fn1738(m, zO, 4)
	a = m.M
	zP = *(*int32)(unsafe.Add(a, _consts[146]))
	eW = ia + zP
	ow = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = ow
	*(*int32)(unsafe.Add(a, uint32(eW))) = base.F64_lt(aJ, float64(0))
	if uint64(ow) < 4294967296 {
		goto e7
	}
	ib = 2
e8:
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = ib
	ic = ia
	goto e6
e7:
	ib = 1
	goto e8
eV:
	ox = -2243003720663040
	goto eW
ai:
	ea = oy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aK)) | -2251799813685248
	goto bt
eX:
	if base.F64_ge(aK, float64(0)) == 0 {
		goto e9
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		goto ai
	}
e9:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto bv
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto bv
	}
	ii = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
fa:
	ea = base.I64_extend_i32_u(ii) | -2212217395085312
	goto bt
eY:
	oB = 9221120237041090560
	goto eZ
bv:
	zS = 0
	ig = Fn1738(m, zS, 4)
	a = m.M
	zT = *(*int32)(unsafe.Add(a, _consts[146]))
	eX = ig + zT
	oC = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = oC
	*(*int32)(unsafe.Add(a, uint32(eX))) = base.F64_lt(aK, float64(0))
	if uint64(oC) < 4294967296 {
		goto fb
	}
	ih = 2
fc:
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = ih
	ii = ig
	goto fa
fb:
	ih = 1
	goto fc
e0:
	oD = -2243003720663040
	goto e1
bj:
	oL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = oL
	oM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = oM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oM
	Fn1756(m, b+1696)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	goto b
dK:
	if gM == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N4
	eY = b + 1712
	gN = *(*int64)(unsafe.Add(a, uint32(eY)+8))
	if gN != 1 {
		goto fd
	}
	xi = *(*float64)(unsafe.Add(a, uint32(eY)))
	xj = float64(0)
	cV = base.F64_gt(xi, xj) | base.F64_lt(xi, xj)
ak:
	if cV == 0 {
		goto bk
	}
	goto bj
fd:
	ho = *(*float64)(unsafe.Add(a, uint32(eY)))
	if gN&-129 == 67 {
		z2 = 0
		z3 = *(*int32)(unsafe.Add(a, _consts[146]))
		z4 = *(*int32)(unsafe.Add(a, uint32(z3+base.I32_trunc_sat_f64_u(ho))))
		cV = base.B2i32(z4 != z2)
		goto ak
	}
	if gN == 4 {
		cV = base.F64_ne(ho, float64(0))
		goto ak
	}
	cV = base.B2i32(base.I32_trunc_sat_f64_u(ho) != 0)
	goto ak
dD:
	z9 = Fn1760(m, im, ik)
	a = m.M
	ck = z9
	goto dE
U:
	ec = oQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aL)) | -2251799813685248
	goto bi
dF:
	if base.F64_ge(aL, float64(0)) == 0 {
		goto fe
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		goto U
	}
fe:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto bw
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto bw
	}
	iq = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
ff:
	ec = base.I64_extend_i32_u(iq) | -2212217395085312
	goto bi
dG:
	oT = 9221120237041090560
	goto dH
bw:
	Aa = 0
	io = Fn1738(m, Aa, 4)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, _consts[146]))
	e0 = io + Ab
	oU = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = oU
	*(*int32)(unsafe.Add(a, uint32(e0))) = base.F64_lt(aL, float64(0))
	if uint64(oU) < 4294967296 {
		goto fg
	}
	ip = 2
fh:
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = ip
	iq = io
	goto ff
fg:
	ip = 1
	goto fh
dI:
	oV = -2243003720663040
	goto dJ
h:
	if mT != 1 {
		goto bx
	}
	if base.F64_ne(wD, float64(-1)) != 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 0
	a2 = b + 16640
	goto e
dv:
	iv = base.I32_wrap_i64(o8)
	if iv&-129 != 67 {
		goto fi
	}
	if cY&127 == 67 {
		goto fj
	}
fi:
	if iv == cY {
		goto fk
	}
	a2 = b + 16592
	goto e
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = Ox
	Ap = Fn1850(m, b+8736, b+8720)
	a = m.M
	if Ap != 0 {
		goto h
	}
	a2 = b + 16592
	goto e
fk:
	if base.I32_trunc_sat_f64_u(xk) == base.I32_trunc_sat_f64_u(hp) {
		goto h
	}
	a2 = b + 16592
	goto e
bx:
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Oz
	a2 = b + 16640
	goto e
dw:
	Au = Fn1760(m, ix, 72)
	a = m.M
	o = Au
	goto dx
dz:
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if Ev == 6 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ew = 0
	Ex = *(*int32)(unsafe.Add(a, _consts[184]))
	kE = Fn1738(m, Ew, 6)
	a = m.M
	Ey = *(*int32)(unsafe.Add(a, _consts[146]))
	kF = kE + Ey
	*(*int32)(unsafe.Add(a, uint32(kF)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(kF))) = Ex + 267
	xt = base.F64_convert_i32_u(kE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xt
	tc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = tc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tc
fl:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bu
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Vd
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bu
	Ve = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Vg
	Vh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = Vp
	Fn210(m, b+10760, b+2176, l1, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	goto g
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = ON
	Fn1167(m, b+16624, b+8592)
	a = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	goto dC
bh:
	if c2 != 72 {
		goto fm
	}
	if base.F64_gt(bZ, float64(-1)) == 0 {
		goto by
	}
	if base.F64_lt(bZ, float64(4.294967296e+09)) == 0 {
		goto by
	}
	b3 = aH
	bA = base.I32_trunc_sat_f64_u(bZ)
fn:
	if 2147483646 < uint32(bA) {
		goto bz
	}
	if base.F64_ne(bZ, base.F64_convert_i32_u(bA)) != 0 {
		goto bz
	}
	AF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(AF) <= uint32(bA) {
		goto al
	}
	AG = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(AG) <= uint32(bA) {
		goto al
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	bG = *(*int64)(unsafe.Add(a, uint32(j+AH+bA<<3)))
	if bG == 0 {
		goto al
	}
	if 18444492273895866367 < uint64(bG) {
		goto fo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = bG
am:
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pi
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Pa
	if base.I32_wrap_i64(pi) != 0 {
		goto fp
	}
	pj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = pj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = base.F64_convert_i32_u(iz)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = pj
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Pb
	Fn1040(m, b+16448, b+8448, bA)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
fp:
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pd
	q = b3
an:
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pk
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pg
	ak = base.I32_wrap_i64(pk)
	AM = base.B2i32(ak != 72)
	if ak != 72 {
		goto fq
	}
	adx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	iD = base.I32_trunc_sat_f64_u(adx)
	e3 = j + iD
	AN = *(*int32)(unsafe.Add(a, uint32(e3)))
	if uint32(AN) < 2 {
		goto ao
	}
	AO = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if uint32(AO) <= 1 {
		goto ao
	}
	AP = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	bH = *(*int64)(unsafe.Add(a, uint32(j+AP)+8))
	if bH == 0 {
		goto ao
	}
	if 18444492273895866367 < uint64(bH) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = bH
ap:
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pq
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Pp
	if base.I32_wrap_i64(pq) != 0 {
		goto fs
	}
	pr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = base.F64_convert_i32_u(iD)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = pr
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Pq
	Fn1040(m, b+16432, b+8368, 1)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
fs:
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Ps
bA:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	xm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if pf != 1 {
		goto ft
	}
	if ps != 1 {
		goto i
	}
	if base.F64_ne(xl, xm) != 0 {
		goto i
	}
bB:
	if ak != 72 {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	ady = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	AU = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(ady))))
	xn = base.F64_convert_i32_u(AU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = xn
	xo = xn
	iF = 0
fv:
	if iF != 0 {
		goto bC
	}
	if base.F64_ne(xo, float64(4)) != 0 {
		goto bC
	}
	pu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = pu
	pv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = pv
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = PB
	AW = m.G0
	a3 = AW - 32
	m.G0 = a3
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	if pw != 1 {
		goto fw
	}
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	adA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	adB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	c3 = base.B2i32(PC == 1) & base.F64_eq(adA, adB)
aq:
	m.G0 = a3 + 32
	if c3 != 0 {
		goto bD
	}
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = PI
	if ak != 72 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	adE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	iI = base.I32_trunc_sat_f64_u(adE)
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[146]))
	e4 = iK + iI
	AY = *(*int32)(unsafe.Add(a, uint32(e4)))
	if uint32(AY) <= uint32(iJ) {
		goto fy
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if uint32(iJ) < uint32(AZ) {
		goto fz
	}
fy:
	px = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = px
s:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = pz
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = PJ
	if base.I32_wrap_i64(pz) != 0 {
		goto fA
	}
	pA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = pA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = base.F64_convert_i32_u(iI)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = pA
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = PK
	Fn1040(m, b+15336, b+7984, 0)
	a = m.M
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = PM
fA:
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = pC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = PO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = pB
	A2 = m.G0
	a4 = A2 - 32
	m.G0 = a4
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	if pD != 1 {
		goto fB
	}
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	adF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	adG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	c4 = base.B2i32(PP == 1) & base.F64_eq(adF, adG)
ar:
	m.G0 = a4 + 32
	if c4 != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	adJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	iN = base.I32_trunc_sat_f64_u(adJ)
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[146]))
	e5 = iP + iN
	A4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if uint32(A4) <= uint32(iO) {
		goto fC
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if uint32(iO) < uint32(A5) {
		goto fD
	}
fC:
	pE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = pE
t:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = pG
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = PU
	if base.I32_wrap_i64(pG) != 0 {
		goto fE
	}
	pH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = pH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = base.F64_convert_i32_u(iN)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = pH
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = PV
	Fn1040(m, b+15224, b+6432, 0)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = PX
fE:
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = PZ
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	iS = 72
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[316])))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(iT<<1)+uint32(_consts[172]))))
	e6 = iT * 12
	c6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[173])))
	Bf = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[174])))
	if uint32(Bf) <= uint32(c6) {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[173]))) = c6 + iU
	Bg = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Bg+int32(uint32(c6)>>4)))) = uint8(iS)
	bB = c6
fG:
	c7 = j + bB
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bB + 16
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	pR = 3
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = pR
	pS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = pS
	pT = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = pT
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599])))
	pV = pU + -1
	if uint64(pR) < uint64(pV) {
		goto as
	}
	switch base.I32_wrap_i64(pV) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto fH
	}
	pW = base.I64_reinterpret_f64(aM)
	if 18444492273895866367 < uint64(pW) {
		goto fI
	}
	pX = pW
fJ:
	ee = pX
bG:
	Bk = 0
	Bl = *(*int32)(unsafe.Add(a, _consts[146]))
	iY = Bl + bB
	*(*int32)(unsafe.Add(a, uint32(iY))) = 1
	if ee == 0 {
		goto fK
	}
	pZ = ee
fL:
	*(*int64)(unsafe.Add(a, uint32(iY+Bk)+16)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = Qq
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[602])))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	p1 = p0 + -1
	if 3 < uint64(p1) {
		goto at
	}
	switch base.I32_wrap_i64(p1) {
	default:
	case 1, 2:
		goto at
	case 3:
		goto fM
	}
	p2 = base.I64_reinterpret_f64(aN)
	if 18444492273895866367 < uint64(p2) {
		goto fN
	}
	p3 = p2
fO:
	ef = p3
bH:
	Bo = *(*int32)(unsafe.Add(a, _consts[146]))
	i2 = Bo + bB
	*(*int32)(unsafe.Add(a, uint32(i2))) = 2
	if ef == 0 {
		goto fP
	}
	p5 = ef
fQ:
	*(*int64)(unsafe.Add(a, uint32(i2+8)+16)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Qs
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	p7 = p6 + -1
	if 3 < uint64(p7) {
		goto au
	}
	switch base.I32_wrap_i64(p7) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto fR
	}
	p8 = base.I64_reinterpret_f64(aO)
	if 18444492273895866367 < uint64(p8) {
		goto fS
	}
	p9 = p8
fT:
	eg = p9
bI:
	Br = *(*int32)(unsafe.Add(a, _consts[146]))
	i6 = Br + bB
	*(*int32)(unsafe.Add(a, uint32(i6))) = 3
	if eg == 0 {
		goto fU
	}
	qb = eg
fV:
	*(*int64)(unsafe.Add(a, uint32(i6+16)+16)) = qb
	*(*int32)(unsafe.Add(a, uint32(c7))) = 3
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = br
	qc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = qc
	qd = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = qd
	qe = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = qe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = base.F64_convert_i32_u(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = qc
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = qe
	Fn214(m, b+15112, b+6368, b+6352, b+6336, b+6320)
	a = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = qg
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = qg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = aq
	Fn471(m, b+15032, b+6304, b+6288, b+6272, b+6256)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = Qv
	Fn1756(m, b+6240)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = OT
	AD = Fn1862(m, b+8576, b+8560)
	a = m.M
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	if AD != -1 {
		goto g
	}
	goto bh
al:
	ph = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = ph
	goto am
fm:
	if c2&iB != iC {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = O1
	Fn584(m, b+15512, b+8512, b+8496)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = O3
	q = aH
	goto an
by:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	if base.F64_gt(bZ, float64(0)) != 0 {
		goto fX
	}
	e2 = 0
fY:
	b3 = e2
	bA = e2
	goto fn
fX:
	e2 = -1
	goto fY
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = OX
	Fn1160(m, b+16480, b+8480, b+8464)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	q = b3
	goto an
fo:
	if bG&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b3
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bG)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = int64(uint64(bG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bG))
	goto am
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = O7
	Fn1160(m, b+15496, b+8544, b+8528)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = O9
	q = aH
	goto an
ao:
	pp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = pp
	goto ap
fq:
	if ak&-129 != 67 {
		goto fZ
	}
	pl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = pl
	pm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = Pi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = pl
	Fn584(m, b+15448, b+8400, b+8384)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Pk
	goto bA
fr:
	if bH&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bH)), float64(2.251799813685248e+15))
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = int64(uint64(bH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bH))
	goto ap
fZ:
	pn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = pn
	po = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = po
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = Pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = pn
	Fn1160(m, b+15416, b+8432, b+8416)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Po
	goto bA
i:
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Va
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Vb
	aef = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aH = q
	bZ = base.F64_add(aef, float64(1))
	goto dA
ft:
	iE = base.I32_wrap_i64(ps)
	if iA&iB != iC {
		goto f0
	}
	if iE&-129 == 67 {
		goto f1
	}
f0:
	if iA != iE {
		goto i
	}
	if base.I32_trunc_sat_f64_u(xl) == base.I32_trunc_sat_f64_u(xm) {
		goto bB
	}
	goto i
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Pw
	AT = Fn1850(m, b+8352, b+8336)
	a = m.M
	if AT == 0 {
		goto i
	}
	goto bB
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = Py
	Fn1167(m, b+15384, b+8320)
	a = m.M
	AV = m.ExcPending
	if AV != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pt
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Pz
	adz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	xo = adz
	iF = base.B2i32(pt != 1)
	goto fv
av:
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = UR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	US = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = UT
	Fn1867(m, b+14744, b+7904, 94048, 1162488)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = s8
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = UZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	D3 = 3
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[457])))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(kn<<1)+uint32(_consts[172]))))
	fz = kn * 12
	dk = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[173])))
	D4 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[174])))
	if uint32(D4) <= uint32(dk) {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[173]))) = dk + ko
	D5 = *(*int32)(unsafe.Add(a, _consts[175]))
	D6 = 7
	*(*uint8)(unsafe.Add(a, uint32(D5+int32(uint32(dk)>>4)))) = uint8(D6)
	dl = dk
f3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(dl)
	D8 = 0
	D9 = *(*int32)(unsafe.Add(a, _consts[146]))
	dm = D9 + dl
	*(*uint16)(unsafe.Add(a, uint32(dm)+2)) = uint16(D3)
	*(*uint16)(unsafe.Add(a, uint32(dm))) = uint16(D8)
	*(*int64)(unsafe.Add(a, uint32(dm)+4)) = 65536
	kp = dl + 16
	kq = 2147483647
	if uint32(kp) < uint32(kq) {
		goto f4
	}
	kr = kq
f5:
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = kr
	aec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bb = j + base.I32_trunc_sat_f64_u(aec)
	aed = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(bb)+24)) = aed
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(bb)+16)) = uint8(U0)
	aee = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(bb)+32)) = aee
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(bb)+17)) = uint8(U1)
	Ea = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+18)) = uint8(Ea)
	*(*int64)(unsafe.Add(a, uint32(bb)+40)) = 4607182418800017408
	Eb = 3
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(Eb)
	b7 = b + 16392
	b8 = b + 16408
	ks = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[689])))
	if ks != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ec = 0
	Ed = m.G0
	bc = Ed - 32
	m.G0 = bc
	Ee = *(*int32)(unsafe.Add(a, _consts[146]))
	co = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[690])))
	fA = Fn1828(m, co, co)
	a = m.M
	kt = co << 3
	if kt == Ec {
		goto f7
	}
	fB = *(*int32)(unsafe.Add(a, _consts[146]))
	Ef = *(*int32)(unsafe.Add(a, uint32(fB+fA)+4))
	base.MemoryCopy(m, fB+Ef, fB+94336, kt)
f7:
	if co < 1 {
		goto f8
	}
	Eg = 0
	Eh = *(*int32)(unsafe.Add(a, _consts[146]))
	fC = 94336
	fD = Eg
	fE = Eh
f9:
	s9 = *(*int64)(unsafe.Add(a, uint32(fE+fC)))
	if s9&-8796093022208 != -1618481116086272 {
		ku = fE
		goto ga
	}
	Ei = Fn1837(m, base.I32_wrap_i64(s9))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bc)+16)) = base.F64_convert_i32_u(Ei)
	ta = 72
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = ta
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = ta
	U2 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(bc))) = U2
	Fn1834(m, fA, fD, bc)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, _consts[146]))
	ku = Ej
ga:
	kv = fD + 1
	if co != kv {
		fC = fC + 8
		fD = kv
		fE = ku
		goto f9
	}
f8:
	m.G0 = bc + 32
	tb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = tb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = U5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = tb
	Fn721(m, b+14712, b+7888, 1057440, b+7872)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
gb:
	dn = b + 16424
	El = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if El != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	goto b
gd:
	s1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = s1
	s2 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = s2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = UL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = s1
	Fn584(m, b+14920, b+8112, b+8096)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = s4
	s5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = s5
	s6 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = s6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = UN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = s6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = s5
	Fn584(m, b+14808, b+8080, b+8064)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = UP
	goto av
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = l
	qx = int64(*(*uint8)(unsafe.Add(a, uint32(k)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = qx
	adP = *(*float64)(unsafe.Add(a, uint32(k)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = adP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	v = b + 16424
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = QO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = qx
	BF = m.G0
	a6 = BF - 32
	m.G0 = a6
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
	if qy != 1 {
		goto ge
	}
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	adQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
	adR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	c9 = base.B2i32(QP == 1) & base.F64_eq(adQ, adR)
aw:
	m.G0 = a6 + 32
	if c9 != 0 {
		goto gf
	}
	if base.I32_wrap_i64(o6) == 6 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[184]))
	jd = Fn1738(m, BH, 6)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, _consts[146]))
	je = jd + BJ
	*(*int32)(unsafe.Add(a, uint32(je)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(je))) = BI + 175
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(jd)
gg:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = QV
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bs
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = QX
	Fn341(m, b+13848, b+2448, l1, b+2432, b+2416, b+2400)
	a = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gT
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QY
	if 1 < uint64(gT+-1) {
		goto gh
	}
	xp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	xq = float64(0)
	if base.F64_gt(xp, xq)|base.F64_lt(xp, xq) != 1 {
		goto ax
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	jf = 72
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[316])))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg<<1)+uint32(_consts[172]))))
	fd = jg * 12
	db = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[173])))
	BO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[174])))
	if uint32(BO) <= uint32(db) {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[173]))) = db + jh
	BP = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(BP+int32(uint32(db)>>4)))) = uint8(jf)
	bC = db
gj:
	dc = j + bC
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bC + 16
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	qz = 3
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = qz
	qA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = qA
	qB = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = qB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qB
	ji = b + 2368
	aP = *(*float64)(unsafe.Add(a, uint32(ji)))
	qC = *(*int64)(unsafe.Add(a, uint32(ji)+8))
	qD = qC + -1
	if uint64(qz) < uint64(qD) {
		goto ay
	}
	switch base.I32_wrap_i64(qD) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto gk
	}
	qE = base.I64_reinterpret_f64(aP)
	if 18444492273895866367 < uint64(qE) {
		goto gl
	}
	qF = qE
gm:
	eh = qF
bK:
	BT = 0
	BU = *(*int32)(unsafe.Add(a, _consts[146]))
	jm = BU + bC
	*(*int32)(unsafe.Add(a, uint32(jm))) = 1
	if eh == 0 {
		goto gn
	}
	qH = eh
gp:
	*(*int64)(unsafe.Add(a, uint32(jm+BT)+16)) = qH
	qI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = qI
	qJ = 4679463763454197760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = qJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qJ
	jn = b + 2352
	aQ = *(*float64)(unsafe.Add(a, uint32(jn)))
	qK = *(*int64)(unsafe.Add(a, uint32(jn)+8))
	qL = qK + -1
	if 3 < uint64(qL) {
		goto az
	}
	switch base.I32_wrap_i64(qL) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto gq
	}
	qM = base.I64_reinterpret_f64(aQ)
	if 18444492273895866367 < uint64(qM) {
		goto gr
	}
	qN = qM
gs:
	ei = qN
bL:
	BX = *(*int32)(unsafe.Add(a, _consts[146]))
	jr = BX + bC
	*(*int32)(unsafe.Add(a, uint32(jr))) = 2
	if ei == 0 {
		goto gt
	}
	qP = ei
gu:
	*(*int64)(unsafe.Add(a, uint32(jr+8)+16)) = qP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Q2
	js = b + 2336
	aR = *(*float64)(unsafe.Add(a, uint32(js)))
	qQ = *(*int64)(unsafe.Add(a, uint32(js)+8))
	qR = qQ + -1
	if 3 < uint64(qR) {
		goto aA
	}
	switch base.I32_wrap_i64(qR) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto gv
	}
	qS = base.I64_reinterpret_f64(aR)
	if 18444492273895866367 < uint64(qS) {
		goto gw
	}
	qT = qS
gx:
	ej = qT
bM:
	B0 = *(*int32)(unsafe.Add(a, _consts[146]))
	jw = B0 + bC
	*(*int32)(unsafe.Add(a, uint32(jw))) = 3
	if ej == 0 {
		goto gy
	}
	qV = ej
gz:
	*(*int64)(unsafe.Add(a, uint32(jw+16)+16)) = qV
	*(*int32)(unsafe.Add(a, uint32(dc))) = 3
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = bt
	qW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = qW
	qX = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = qX
	qY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = qY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qW
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Q3
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qY
	Fn214(m, b+13768, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	B1 = m.ExcPending
	if B1 != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = q0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ar
	Fn471(m, b+13688, b+2256, b+2240, b+2224, b+2208)
	a = m.M
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Q5
	Fn1756(m, b+2192)
	a = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	goto b
fw:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	iH = base.I32_wrap_i64(pw)
	if iH&-129 != 67 {
		goto gA
	}
	if iG&-129 == 67 {
		PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
		*(*int64)(unsafe.Add(a, uint32(a3)+24)) = PD
		PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
		*(*int64)(unsafe.Add(a, uint32(a3)+16)) = PE
		PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
		*(*int64)(unsafe.Add(a, uint32(a3))) = PF
		PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = PG
		AX = Fn1850(m, a3+16, a3)
		a = m.M
		c3 = AX
		goto aq
	}
gA:
	if iH != iG {
		c3 = 0
		goto aq
	}
	adC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	adD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	c3 = base.B2i32(base.I32_trunc_sat_f64_u(adC) == base.I32_trunc_sat_f64_u(adD))
	goto aq
gB:
	if ak&-129 == 67 {
		goto gd
	}
	qr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = qr
	qs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = qs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = QH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = qr
	Fn1160(m, b+14888, b+8176, b+8160)
	a = m.M
	BD = m.ExcPending
	if BD != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = qu
	qv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = qv
	qw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = qw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = QJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = qv
	Fn1160(m, b+14776, b+8144, b+8128)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = QK
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = QL
	goto av
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	adO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	c8 = base.I32_trunc_sat_f64_u(adO)
	i7 = 2
	i8 = *(*int32)(unsafe.Add(a, _consts[146]))
	fa = i8 + c8
	Bv = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(Bv) <= uint32(i7) {
		goto gC
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if uint32(i7) < uint32(Bw) {
		goto gD
	}
gC:
	qh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = qh
u:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qj
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Qw
	if base.I32_wrap_i64(qj) != 0 {
		goto gE
	}
	qk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = qk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = base.F64_convert_i32_u(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = qk
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = Qx
	Fn1040(m, b+14952, b+7936, 2)
	a = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Qz
gE:
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = qm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	i9 = 3
	ja = *(*int32)(unsafe.Add(a, _consts[146]))
	fb = ja + c8
	Bz = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(Bz) <= uint32(i9) {
		goto gF
	}
	BA = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if uint32(i9) < uint32(BA) {
		goto gG
	}
gF:
	qn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = qn
v:
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qp
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QA
	if base.I32_wrap_i64(qp) != 0 {
		goto gH
	}
	qq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = qq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = base.F64_convert_i32_u(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = qq
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = QB
	Fn1040(m, b+14840, b+7920, 3)
	a = m.M
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QD
gH:
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = QF
	goto av
bD:
	if ak != 72 {
		goto gB
	}
	goto bE
fx:
	A8 = base.B2i32(ak&-129 != 67)
	if ak&-129 != 67 {
		goto gI
	}
	pI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = pI
	pJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = P1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = pI
	Fn584(m, b+15304, b+8240, b+8224)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = P3
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = Qb
	Bb = m.G0
	a5 = Bb - 32
	m.G0 = a5
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787])))
	if pM != 1 {
		goto gK
	}
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790])))
	adK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	adL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	c5 = base.B2i32(Qc == 1) & base.F64_eq(adK, adL)
aB:
	m.G0 = a5 + 32
	if c5 != 0 {
		goto bD
	}
	if ak&-129 != 67 {
		goto gL
	}
	pN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = pN
	pO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = pO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = Qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = pN
	Fn584(m, b+15192, b+8016, b+8000)
	a = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qk
	goto bF
fz:
	A0 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bI = *(*int64)(unsafe.Add(a, uint32(iK+A0+0)))
	if bI == 0 {
		py = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = py
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = py
		goto s
	}
	if !(18444492273895866367 < uint64(bI)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = bI
		goto s
	}
	if bI&4398046511104 != 0 {
		Fn1739(m, b+15352, bI)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = int64(uint64(bI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bI))
	goto s
fB:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	iM = base.I32_wrap_i64(pD)
	if iM&-129 != 67 {
		goto gM
	}
	if iL&-129 == 67 {
		PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
		*(*int64)(unsafe.Add(a, uint32(a4)+24)) = PQ
		PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
		*(*int64)(unsafe.Add(a, uint32(a4)+16)) = PR
		PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
		*(*int64)(unsafe.Add(a, uint32(a4))) = PS
		PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = PT
		A3 = Fn1850(m, a4+16, a4)
		a = m.M
		c4 = A3
		goto ar
	}
gM:
	if iM != iL {
		c4 = 0
		goto ar
	}
	adH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	adI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	c4 = base.B2i32(base.I32_trunc_sat_f64_u(adH) == base.I32_trunc_sat_f64_u(adI))
	goto ar
fD:
	A6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bJ = *(*int64)(unsafe.Add(a, uint32(iP+A6+0)))
	if bJ == 0 {
		pF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = pF
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = pF
		goto t
	}
	if !(18444492273895866367 < uint64(bJ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = bJ
		goto t
	}
	if bJ&4398046511104 != 0 {
		Fn1739(m, b+15240, bJ)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = int64(uint64(bJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bJ))
	goto t
gI:
	pK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = pK
	pL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = P5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = pK
	Fn1160(m, b+15272, b+8272, b+8256)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = P7
	goto gJ
gK:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[790])))
	iR = base.I32_wrap_i64(pM)
	if iR&-129 != 67 {
		goto gN
	}
	if iQ&-129 == 67 {
		Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787])))
		*(*int64)(unsafe.Add(a, uint32(a5)+24)) = Qd
		Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
		*(*int64)(unsafe.Add(a, uint32(a5)+16)) = Qe
		Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
		*(*int64)(unsafe.Add(a, uint32(a5))) = Qf
		Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790])))
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = Qg
		Bc = Fn1850(m, a5+16, a5)
		a = m.M
		c5 = Bc
		goto aB
	}
gN:
	if iR != iQ {
		c5 = 0
		goto aB
	}
	adM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	adN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	c5 = base.B2i32(base.I32_trunc_sat_f64_u(adM) == base.I32_trunc_sat_f64_u(adN))
	goto aB
gL:
	pP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = pP
	pQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = pQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = Qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = pP
	Fn1160(m, b+15160, b+8048, b+8032)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qo
	goto bF
fF:
	Bh = Fn1760(m, iU, iS)
	a = m.M
	bB = Bh
	goto fG
as:
	ee = pU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aM)) | -2251799813685248
	goto bG
fH:
	if base.F64_ge(aM, float64(0)) == 0 {
		goto gO
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		goto as
	}
gO:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	iX = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
gP:
	ee = base.I64_extend_i32_u(iX) | -2212217395085312
	goto bG
fI:
	pX = 9221120237041090560
	goto fJ
bN:
	Bi = 0
	iV = Fn1738(m, Bi, 4)
	a = m.M
	Bj = *(*int32)(unsafe.Add(a, _consts[146]))
	e7 = iV + Bj
	pY = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = pY
	*(*int32)(unsafe.Add(a, uint32(e7))) = base.F64_lt(aM, float64(0))
	if uint64(pY) < 4294967296 {
		goto gQ
	}
	iW = 2
gR:
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = iW
	iX = iV
	goto gP
gQ:
	iW = 1
	goto gR
fK:
	pZ = -2243003720663040
	goto fL
at:
	ef = p0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aN)) | -2251799813685248
	goto bH
fM:
	if base.F64_ge(aN, float64(0)) == 0 {
		goto gS
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		goto at
	}
gS:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	i1 = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
gT:
	ef = base.I64_extend_i32_u(i1) | -2212217395085312
	goto bH
fN:
	p3 = 9221120237041090560
	goto fO
bO:
	Bm = 0
	iZ = Fn1738(m, Bm, 4)
	a = m.M
	Bn = *(*int32)(unsafe.Add(a, _consts[146]))
	e8 = iZ + Bn
	p4 = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(e8)+8)) = p4
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.F64_lt(aN, float64(0))
	if uint64(p4) < 4294967296 {
		goto gU
	}
	i0 = 2
gV:
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = i0
	i1 = iZ
	goto gT
gU:
	i0 = 1
	goto gV
fP:
	p5 = -2243003720663040
	goto fQ
au:
	eg = p6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aO)) | -2251799813685248
	goto bI
fR:
	if base.F64_ge(aO, float64(0)) == 0 {
		goto gW
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		goto au
	}
gW:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	i5 = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
gX:
	eg = base.I64_extend_i32_u(i5) | -2212217395085312
	goto bI
fS:
	p9 = 9221120237041090560
	goto fT
bP:
	Bp = 0
	i3 = Fn1738(m, Bp, 4)
	a = m.M
	Bq = *(*int32)(unsafe.Add(a, _consts[146]))
	e9 = i3 + Bq
	qa = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = qa
	*(*int32)(unsafe.Add(a, uint32(e9))) = base.F64_lt(aO, float64(0))
	if uint64(qa) < 4294967296 {
		goto gY
	}
	i4 = 2
gZ:
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = i4
	i5 = i3
	goto gX
gY:
	i4 = 1
	goto gZ
fU:
	qb = -2243003720663040
	goto fV
gD:
	Bx = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	bK = *(*int64)(unsafe.Add(a, uint32(i8+Bx+16)))
	if bK == 0 {
		qi = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = qi
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = qi
		goto u
	}
	if !(18444492273895866367 < uint64(bK)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = bK
		goto u
	}
	if bK&4398046511104 != 0 {
		Fn1739(m, b+14968, bK)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = int64(uint64(bK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bK))
	goto u
gG:
	BB = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	bL = *(*int64)(unsafe.Add(a, uint32(ja+BB+24)))
	if bL == 0 {
		qo = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = qo
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = qo
		goto v
	}
	if !(18444492273895866367 < uint64(bL)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = bL
		goto v
	}
	if bL&4398046511104 != 0 {
		Fn1739(m, b+14856, bL)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = int64(uint64(bL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bL))
	goto v
ge:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	jc = base.I32_wrap_i64(qy)
	if jc&-129 != 67 {
		goto g0
	}
	if jb&-129 == 67 {
		QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
		*(*int64)(unsafe.Add(a, uint32(a6)+24)) = QQ
		QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
		*(*int64)(unsafe.Add(a, uint32(a6)+16)) = QR
		QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
		*(*int64)(unsafe.Add(a, uint32(a6))) = QS
		QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = QT
		BG = Fn1850(m, a6+16, a6)
		a = m.M
		c9 = BG
		goto aw
	}
g0:
	if jc != jb {
		c9 = 0
		goto aw
	}
	adS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
	adT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	c9 = base.B2i32(base.I32_trunc_sat_f64_u(adS) == base.I32_trunc_sat_f64_u(adT))
	goto aw
gf:
	if ak != 72 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	adU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	jx = base.I32_trunc_sat_f64_u(adU)
	jy = 5
	jz = *(*int32)(unsafe.Add(a, _consts[146]))
	fh = jz + jx
	B4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if uint32(B4) <= uint32(jy) {
		goto g2
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if uint32(jy) < uint32(B5) {
		goto g3
	}
g2:
	q1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = q1
w:
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q3
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Q6
	if base.I32_wrap_i64(q3) != 0 {
		goto g4
	}
	q4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = q4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = base.F64_convert_i32_u(jx)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = q4
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = Q7
	Fn1040(m, b+13608, b+5936, 5)
	a = m.M
	B7 = m.ExcPending
	if B7 != 0 {
		goto a
	}
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Q9
g4:
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = q5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	adV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	b4 = base.I32_trunc_sat_f64_u(adV)
	jA = 2
	jB = *(*int32)(unsafe.Add(a, _consts[146]))
	fi = jB + b4
	B8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if uint32(B8) <= uint32(jA) {
		goto g5
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if uint32(jA) < uint32(B9) {
		goto g6
	}
g5:
	q7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = q7
x:
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Ra
	if base.I32_wrap_i64(q9) != 0 {
		goto g7
	}
	ra = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = base.F64_convert_i32_u(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = Rb
	Fn1040(m, b+13496, b+5920, 2)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rd
g7:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	jC = 3
	jD = *(*int32)(unsafe.Add(a, _consts[146]))
	fj = jD + b4
	Cc = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(Cc) <= uint32(jC) {
		goto g8
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if uint32(jC) < uint32(Cd) {
		goto g9
	}
g8:
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = rd
y:
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rf
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Re
	if base.I32_wrap_i64(rf) != 0 {
		goto ha
	}
	rg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = rg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = base.F64_convert_i32_u(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = rg
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = Rf
	Fn1040(m, b+13384, b+5904, 3)
	a = m.M
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rh
ha:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	jE = 4
	jF = *(*int32)(unsafe.Add(a, _consts[146]))
	fk = jF + b4
	Cg = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(Cg) <= uint32(jE) {
		goto hb
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if uint32(jE) < uint32(Ch) {
		goto hc
	}
hb:
	rj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = rj
z:
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rl
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Ri
	if base.I32_wrap_i64(rl) != 0 {
		goto hd
	}
	rm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = base.F64_convert_i32_u(b4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = rm
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = Rj
	Fn1040(m, b+13272, b+5888, 4)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rl
hd:
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Rn
bQ:
	rL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = rL
	rM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = rM
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = RP
	Cs = m.G0
	a7 = Cs - 32
	m.G0 = a7
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849])))
	if rN != 1 {
		goto he
	}
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	adW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[850])))
	adX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
	dd = base.B2i32(RQ == 1) & base.F64_eq(adW, adX)
aC:
	m.G0 = a7 + 32
	if dd == 0 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[457])))
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(jJ<<1)+uint32(_consts[172]))))
	fl = jJ * 12
	de = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[173])))
	Cu = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[174])))
	if uint32(Cu) <= uint32(de) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[173]))) = de + jK
	Cv = *(*int32)(unsafe.Add(a, _consts[175]))
	Cw = 72
	*(*uint8)(unsafe.Add(a, uint32(Cv+int32(uint32(de)>>4)))) = uint8(Cw)
	cl = de
hh:
	Cy = 0
	jL = *(*int32)(unsafe.Add(a, _consts[146]))
	df = jL + cl
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = Cy
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 4
	jM = cl + 16
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	base.MemoryFill(m, jL+jM, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+cl))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(cl)
hi:
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Sq
	if ak != 72 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ad2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	jU = base.I32_trunc_sat_f64_u(ad2)
	jV = 4
	jW = *(*int32)(unsafe.Add(a, _consts[146]))
	fo = jW + jU
	CL = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(CL) <= uint32(jV) {
		goto hk
	}
	CM = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if uint32(jV) < uint32(CM) {
		goto hl
	}
hk:
	r4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = r4
A:
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = r6
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Sr
	if base.I32_wrap_i64(r6) != 0 {
		goto hm
	}
	r7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = r7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = base.F64_convert_i32_u(jU)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = r7
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = Ss
	Fn1040(m, b+12920, b+5616, 4)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Su
hm:
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Sw
bR:
	sc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = sc
	sd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = sd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = sd
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = SG
	CR = m.G0
	a8 = CR - 32
	m.G0 = a8
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	if se != 1 {
		goto hn
	}
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
	ad3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	ad4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	dg = base.B2i32(SH == 1) & base.F64_eq(ad3, ad4)
aD:
	m.G0 = a8 + 32
	if dg == 0 {
		goto ho
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 0
hp:
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Th
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ti = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = Tj
	Fn1867(m, b+12584, b+5408, 94096, 1215480)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Tk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = Tl
	Fn1867(m, b+12568, b+5392, 94072, 1215552)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Tm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = Tn
	Fn1867(m, b+12552, b+5376, 83040, 1215624)
	a = m.M
	C7 = m.ExcPending
	if C7 != 0 {
		goto a
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	To = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = Tp
	Fn1867(m, b+12536, b+5360, 93984, 1215696)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Tq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = Tr
	Fn1867(m, b+12520, b+5344, 83856, 1215768)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ts = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = Tt
	Fn1867(m, b+12504, b+5328, 96704, 1215840)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = sF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = Tv
	Fn1867(m, b+12488, b+5312, 69144, 1215912)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = sH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = Tx
	Fn1867(m, b+12472, b+5296, 83768, 1215984)
	a = m.M
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sJ
	sL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = sL
	sM = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = sM
	sN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = sN
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = cd
	Fn988(m, b+16112, b+5280, b+5264, b+5248)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	Ty = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Tz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = TB
	Fn1867(m, b+12408, b+5232, 83040, 1216056)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sP
	sQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = sQ
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = ek
	sR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = TD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = sO
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = TF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = ek
	Fn57(m, b+16096, l1, b+5216, b+5200, b+5184, b+5168, b+5152)
	a = m.M
	Df = m.ExcPending
	if Df != 0 {
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if Dg != 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4681469272663261184
	goto bJ
gh:
	if gT == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Q0
	fc = b + 2384
	gU = *(*int64)(unsafe.Add(a, uint32(fc)+8))
	if gU != 1 {
		goto hr
	}
	xr = *(*float64)(unsafe.Add(a, uint32(fc)))
	xs = float64(0)
	da = base.F64_gt(xr, xs) | base.F64_lt(xr, xs)
aE:
	if da != 0 {
		goto bJ
	}
	goto ax
hr:
	hq = *(*float64)(unsafe.Add(a, uint32(fc)))
	if gU&-129 == 67 {
		BL = 0
		BM = *(*int32)(unsafe.Add(a, _consts[146]))
		BN = *(*int32)(unsafe.Add(a, uint32(BM+base.I32_trunc_sat_f64_u(hq))))
		da = base.B2i32(BN != BL)
		goto aE
	}
	if gU == 4 {
		da = base.F64_ne(hq, float64(0))
		goto aE
	}
	da = base.B2i32(base.I32_trunc_sat_f64_u(hq) != 0)
	goto aE
gi:
	BQ = Fn1760(m, jh, jf)
	a = m.M
	bC = BQ
	goto gj
ay:
	eh = qC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aP)) | -2251799813685248
	goto bK
gk:
	if base.F64_ge(aP, float64(0)) == 0 {
		goto hs
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		goto ay
	}
hs:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	jl = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
ht:
	eh = base.I64_extend_i32_u(jl) | -2212217395085312
	goto bK
gl:
	qF = 9221120237041090560
	goto gm
bS:
	BR = 0
	jj = Fn1738(m, BR, 4)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, _consts[146]))
	fe = jj + BS
	qG = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = qG
	*(*int32)(unsafe.Add(a, uint32(fe))) = base.F64_lt(aP, float64(0))
	if uint64(qG) < 4294967296 {
		goto hu
	}
	jk = 2
hv:
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = jk
	jl = jj
	goto ht
hu:
	jk = 1
	goto hv
gn:
	qH = -2243003720663040
	goto gp
az:
	ei = qK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aQ)) | -2251799813685248
	goto bL
gq:
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto hw
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		goto az
	}
hw:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	jq = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
hx:
	ei = base.I64_extend_i32_u(jq) | -2212217395085312
	goto bL
gr:
	qN = 9221120237041090560
	goto gs
bT:
	BV = 0
	jo = Fn1738(m, BV, 4)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, _consts[146]))
	ff = jo + BW
	qO = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(ff)+8)) = qO
	*(*int32)(unsafe.Add(a, uint32(ff))) = base.F64_lt(aQ, float64(0))
	if uint64(qO) < 4294967296 {
		goto hy
	}
	jp = 2
hz:
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = jp
	jq = jo
	goto hx
hy:
	jp = 1
	goto hz
gt:
	qP = -2243003720663040
	goto gu
aA:
	ej = qQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aR)) | -2251799813685248
	goto bM
gv:
	if base.F64_ge(aR, float64(0)) == 0 {
		goto hA
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		goto aA
	}
hA:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	jv = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
hB:
	ej = base.I64_extend_i32_u(jv) | -2212217395085312
	goto bM
gw:
	qT = 9221120237041090560
	goto gx
bU:
	BY = 0
	jt = Fn1738(m, BY, 4)
	a = m.M
	BZ = *(*int32)(unsafe.Add(a, _consts[146]))
	fg = jt + BZ
	qU = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = qU
	*(*int32)(unsafe.Add(a, uint32(fg))) = base.F64_lt(aR, float64(0))
	if uint64(qU) < 4294967296 {
		goto hC
	}
	ju = 2
hD:
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = ju
	jv = jt
	goto hB
hC:
	ju = 1
	goto hD
gy:
	qV = -2243003720663040
	goto gz
g1:
	jG = ak & -129
	if jG != 67 {
		goto hE
	}
	rn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = rn
	ro = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = ro
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = Rp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = rn
	Fn584(m, b+13576, b+6160, b+6144)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Rr
hF:
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Rx
	if jG != 67 {
		goto hG
	}
	rr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = rr
	rs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = rs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = Rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = rs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = rr
	Fn584(m, b+13464, b+6032, b+6016)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rt
	rv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = rv
	rw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = rw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = RB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = rv
	Fn584(m, b+13352, b+6000, b+5984)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rx
	rz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = rz
	rA = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = rA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = RD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = rz
	Fn584(m, b+13240, b+5968, b+5952)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RF
	goto bQ
g3:
	B6 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	bM = *(*int64)(unsafe.Add(a, uint32(jz+B6+40)))
	if bM == 0 {
		q2 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = q2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = q2
		goto w
	}
	if !(18444492273895866367 < uint64(bM)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = bM
		goto w
	}
	if bM&4398046511104 != 0 {
		Fn1739(m, b+13624, bM)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = int64(uint64(bM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bM))
	goto w
g6:
	Ca = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	bN = *(*int64)(unsafe.Add(a, uint32(jB+Ca+16)))
	if bN == 0 {
		q8 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = q8
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = q8
		goto x
	}
	if !(18444492273895866367 < uint64(bN)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = bN
		goto x
	}
	if bN&4398046511104 != 0 {
		Fn1739(m, b+13512, bN)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = int64(uint64(bN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bN))
	goto x
g9:
	Ce = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	bO = *(*int64)(unsafe.Add(a, uint32(jD+Ce+24)))
	if bO == 0 {
		re = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = re
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = re
		goto y
	}
	if !(18444492273895866367 < uint64(bO)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = bO
		goto y
	}
	if bO&4398046511104 != 0 {
		Fn1739(m, b+13400, bO)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = int64(uint64(bO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bO))
	goto y
hc:
	Ci = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	bP = *(*int64)(unsafe.Add(a, uint32(jF+Ci+32)))
	if bP == 0 {
		rk = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = rk
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = rk
		goto z
	}
	if !(18444492273895866367 < uint64(bP)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = bP
		goto z
	}
	if bP&4398046511104 != 0 {
		Fn1739(m, b+13288, bP)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = int64(uint64(bP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bP))
	goto z
hE:
	rp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = rp
	rq = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = rq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = Rt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = rp
	Fn1160(m, b+13544, b+6192, b+6176)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Rv
	goto hF
hG:
	rB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = rB
	rC = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = rC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = RH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = rC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = rB
	Fn1160(m, b+13432, b+6128, b+6112)
	a = m.M
	Cp = m.ExcPending
	if Cp != 0 {
		goto a
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rD
	rF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = rF
	rG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978]))) = rG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = RJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = rG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = rF
	Fn1160(m, b+13320, b+6096, b+6080)
	a = m.M
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rH
	rJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = rJ
	rK = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = rK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = RL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = rJ
	Fn1160(m, b+13208, b+6064, b+6048)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RN
	goto bQ
he:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	jI = base.I32_wrap_i64(rN)
	if jI&-129 != 67 {
		goto hH
	}
	if jH&-129 == 67 {
		RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849])))
		*(*int64)(unsafe.Add(a, uint32(a7)+24)) = RR
		RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850])))
		*(*int64)(unsafe.Add(a, uint32(a7)+16)) = RS
		RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
		*(*int64)(unsafe.Add(a, uint32(a7))) = RT
		RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = RU
		Ct = Fn1850(m, a7+16, a7)
		a = m.M
		dd = Ct
		goto aC
	}
hH:
	if jI != jH {
		dd = 0
		goto aC
	}
	adY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[850])))
	adZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
	dd = base.B2i32(base.I32_trunc_sat_f64_u(adY) == base.I32_trunc_sat_f64_u(adZ))
	goto aC
hf:
	if ak != 72 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ad0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	jN = base.I32_trunc_sat_f64_u(ad0)
	jO = 4
	jP = *(*int32)(unsafe.Add(a, _consts[146]))
	fm = jP + jN
	Cz = *(*int32)(unsafe.Add(a, uint32(fm)))
	if uint32(Cz) <= uint32(jO) {
		goto hJ
	}
	CA = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if uint32(jO) < uint32(CA) {
		goto hK
	}
hJ:
	rO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = rO
B:
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = rQ
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = RV
	if base.I32_wrap_i64(rQ) != 0 {
		goto hL
	}
	rR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = rR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = base.F64_convert_i32_u(jN)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = rR
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = RW
	Fn1040(m, b+13144, b+5776, 4)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = RY
hL:
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R0
bV:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if jQ != 72 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ad1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	jR = base.I32_trunc_sat_f64_u(ad1)
	jS = 2
	jT = *(*int32)(unsafe.Add(a, _consts[146]))
	fn = jT + jR
	CF = *(*int32)(unsafe.Add(a, uint32(fn)))
	if uint32(CF) <= uint32(jS) {
		goto hN
	}
	CG = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if uint32(jS) < uint32(CG) {
		goto hO
	}
hN:
	rW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = rW
C:
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = rY
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = R9
	if base.I32_wrap_i64(rY) != 0 {
		goto hP
	}
	rZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = base.F64_convert_i32_u(jR)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = rZ
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = Sa
	Fn1040(m, b+13032, b+5696, 2)
	a = m.M
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Sc
hP:
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Se
bW:
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = So
	goto hi
hg:
	Cx = Fn1760(m, jK, 72)
	a = m.M
	cl = Cx
	goto hh
hI:
	if ak&-129 != 67 {
		goto hQ
	}
	rS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = rS
	rT = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = rT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = R2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = rS
	Fn584(m, b+13112, b+5808, b+5792)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R4
	goto bV
hK:
	CB = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	bQ = *(*int64)(unsafe.Add(a, uint32(jP+CB+32)))
	if bQ == 0 {
		rP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = rP
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = rP
		goto B
	}
	if !(18444492273895866367 < uint64(bQ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = bQ
		goto B
	}
	if bQ&4398046511104 != 0 {
		Fn1739(m, b+13160, bQ)
		a = m.M
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = int64(uint64(bQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bQ))
	goto B
hQ:
	rU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = rU
	rV = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = rV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = R6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = rU
	Fn1160(m, b+13080, b+5840, b+5824)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R8
	goto bV
hM:
	if jQ&-129 != 67 {
		goto hR
	}
	r0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = r0
	r1 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = Sg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = r0
	Fn584(m, b+13000, b+5728, b+5712)
	a = m.M
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Si
	goto bW
hO:
	CH = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	bR = *(*int64)(unsafe.Add(a, uint32(jT+CH+16)))
	if bR == 0 {
		rX = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = rX
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = rX
		goto C
	}
	if !(18444492273895866367 < uint64(bR)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = bR
		goto C
	}
	if bR&4398046511104 != 0 {
		Fn1739(m, b+13048, bR)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = int64(uint64(bR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bR))
	goto C
hR:
	r2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = r2
	r3 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = Sk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = r2
	Fn1160(m, b+12968, b+5760, b+5744)
	a = m.M
	CK = m.ExcPending
	if CK != 0 {
		goto a
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Sm
	goto bW
hj:
	if ak&-129 != 67 {
		goto hS
	}
	r8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = r8
	r9 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = Sy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = r8
	Fn584(m, b+12888, b+5648, b+5632)
	a = m.M
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = SA
	goto bR
hl:
	CN = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	bS = *(*int64)(unsafe.Add(a, uint32(jW+CN+32)))
	if bS == 0 {
		r5 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = r5
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = r5
		goto A
	}
	if !(18444492273895866367 < uint64(bS)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = bS
		goto A
	}
	if bS&4398046511104 != 0 {
		Fn1739(m, b+12936, bS)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = int64(uint64(bS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bS))
	goto A
hS:
	sa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = sa
	sb = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = SC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = sb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = sa
	Fn1160(m, b+12856, b+5680, b+5664)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = SE
	goto bR
hn:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
	jY = base.I32_wrap_i64(se)
	if jY&-129 != 67 {
		goto hT
	}
	if jX&-129 == 67 {
		SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
		*(*int64)(unsafe.Add(a, uint32(a8)+24)) = SI
		SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
		*(*int64)(unsafe.Add(a, uint32(a8)+16)) = SJ
		SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
		*(*int64)(unsafe.Add(a, uint32(a8))) = SK
		SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = SL
		CS = Fn1850(m, a8+16, a8)
		a = m.M
		dg = CS
		goto aD
	}
hT:
	if jY != jX {
		dg = 0
		goto aD
	}
	ad5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	ad6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	dg = base.B2i32(base.I32_trunc_sat_f64_u(ad5) == base.I32_trunc_sat_f64_u(ad6))
	goto aD
ho:
	if ak != 72 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ad7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	jZ = base.I32_trunc_sat_f64_u(ad7)
	j0 = 4
	j1 = *(*int32)(unsafe.Add(a, _consts[146]))
	fp = j1 + jZ
	CT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(CT) <= uint32(j0) {
		goto hV
	}
	CU = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if uint32(j0) < uint32(CU) {
		goto hW
	}
hV:
	sf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = sf
D:
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sh
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = SM
	if base.I32_wrap_i64(sh) != 0 {
		goto hX
	}
	si = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = si
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = base.F64_convert_i32_u(jZ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = si
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = SN
	Fn1040(m, b+12792, b+5504, 4)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = SP
hX:
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = SR
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if j2 != 72 {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	ad8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	j3 = base.I32_trunc_sat_f64_u(ad8)
	j4 = 3
	j5 = *(*int32)(unsafe.Add(a, _consts[146]))
	fq = j5 + j3
	CZ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if uint32(CZ) <= uint32(j4) {
		goto hZ
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	if uint32(j4) < uint32(C0) {
		goto h0
	}
hZ:
	sn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = sn
E:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = sp
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S0
	if base.I32_wrap_i64(sp) != 0 {
		goto h1
	}
	sq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = sq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = base.F64_convert_i32_u(j3)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = sq
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = S1
	Fn1040(m, b+12680, b+5424, 3)
	a = m.M
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S3
h1:
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = S5
bY:
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Tf
	goto hp
hU:
	if ak&-129 != 67 {
		goto h2
	}
	sj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = sj
	sk = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = sk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = ST
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = sj
	Fn584(m, b+12760, b+5536, b+5520)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = SV
	goto bX
hW:
	CV = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	bT = *(*int64)(unsafe.Add(a, uint32(j1+CV+32)))
	if bT == 0 {
		sg = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = sg
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = sg
		goto D
	}
	if !(18444492273895866367 < uint64(bT)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = bT
		goto D
	}
	if bT&4398046511104 != 0 {
		Fn1739(m, b+12808, bT)
		a = m.M
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = int64(uint64(bT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bT))
	goto D
h2:
	sl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = sl
	sm = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = sm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = SX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = sl
	Fn1160(m, b+12728, b+5568, b+5552)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	SY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = SZ
	goto bX
hY:
	if j2&-129 != 67 {
		goto h3
	}
	sr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = sr
	ss = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = ss
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = S7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = sr
	Fn584(m, b+12648, b+5456, b+5440)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = S9
	goto bY
h0:
	C1 = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(j5+C1+24)))
	if bU == 0 {
		so = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = so
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = so
		goto E
	}
	if !(18444492273895866367 < uint64(bU)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = bU
		goto E
	}
	if bU&4398046511104 != 0 {
		Fn1739(m, b+12696, bU)
		a = m.M
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = int64(uint64(bU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bU))
	goto E
h3:
	st = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = st
	su = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = su
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = Tb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = su
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = st
	Fn1160(m, b+12616, b+5488, b+5472)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Td
	goto bY
hq:
	sS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = sS
	sT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = sT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = TH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = sS
	Fn529(m, b+12360, b+5136, 82856, b+5120, 1216128, 1)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = TJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = TN
	Fn529(m, b+12328, b+5104, 83904, b+5088, 1216200, 1)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = TP
	al = l3 + 8
	Dk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Dk != 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	goto b
h4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = TT
	Fn529(m, b+12312, b+5072, 83856, b+5056, 1216272, 1)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	TU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = TV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = TX
	Fn1867(m, b+12296, b+5040, 83160, 1216344)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = TZ
	Do = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if Do != 0 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
	goto b
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = T3
	Fn529(m, b+12280, b+5024, 96704, b+5008, 1216416, 1)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = T5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	T6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136]))) = T9
	Fn529(m, b+12264, b+4992, 94096, b+4976, 1216488, 1)
	a = m.M
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	Ua = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ub
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Uc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = Ud
	Fn1867(m, b+12248, b+4960, 80112, 1216560)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = sV
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144]))) = Uf
	Fn205(m, b+12232, l1, b+4944, b+4928)
	a = m.M
	Dt = m.ExcPending
	if Dt != 0 {
		goto a
	}
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Uh
	Du = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if Du != 0 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	goto b
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = Ui
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = Ul
	Fn529(m, b+12216, b+4912, 94072, b+4896, 1216632, 1)
	a = m.M
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Un
	sW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = sW
	sX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Uo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = Up
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = sW
	Fn529(m, b+12200, b+4880, 83040, b+4864, 1216704, 1)
	a = m.M
	Dx = m.ExcPending
	if Dx != 0 {
		goto a
	}
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Uv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Dy = 3
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[457])))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(j6<<1)+uint32(_consts[172]))))
	fr = j6 * 12
	dh = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[173])))
	Dz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[174])))
	if uint32(Dz) <= uint32(dh) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[173]))) = dh + j7
	DA = *(*int32)(unsafe.Add(a, _consts[175]))
	DB = 7
	*(*uint8)(unsafe.Add(a, uint32(DA+int32(uint32(dh)>>4)))) = uint8(DB)
	di = dh
h8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = base.F64_convert_i32_u(di)
	DD = 0
	DE = *(*int32)(unsafe.Add(a, _consts[146]))
	dj = DE + di
	*(*uint16)(unsafe.Add(a, uint32(dj)+2)) = uint16(Dy)
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(DD)
	*(*int64)(unsafe.Add(a, uint32(dj)+4)) = 65536
	j8 = di + 16
	j9 = 2147483647
	if uint32(j8) < uint32(j9) {
		goto h9
	}
	ka = j9
ia:
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = ka
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Ux
	ad9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	a9 = j + base.I32_trunc_sat_f64_u(ad9)
	aea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(a9)+24)) = aea
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+16)) = uint8(Uy)
	aeb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(a9)+32)) = aeb
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+17)) = uint8(Uz)
	DF = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+18)) = uint8(DF)
	*(*int64)(unsafe.Add(a, uint32(a9)+40)) = 4607182418800017408
	DG = 3
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(DG)
	b5 = b + 16392
	b6 = b + 16408
	kb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1161])))
	if kb != 0 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	DH = 0
	DI = m.G0
	ba = DI - 32
	m.G0 = ba
	DJ = *(*int32)(unsafe.Add(a, _consts[146]))
	cm = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[1162])))
	fs = Fn1828(m, cm, cm)
	a = m.M
	kc = cm << 3
	if kc == DH {
		goto ic
	}
	ft = *(*int32)(unsafe.Add(a, _consts[146]))
	DK = *(*int32)(unsafe.Add(a, uint32(ft+fs)+4))
	base.MemoryCopy(m, ft+DK, ft+98008, kc)
ic:
	if cm < 1 {
		goto id
	}
	DL = 0
	DM = *(*int32)(unsafe.Add(a, _consts[146]))
	fu = 98008
	fv = DL
	fw = DM
ie:
	sY = *(*int64)(unsafe.Add(a, uint32(fw+fu)))
	if sY&-8796093022208 != -1618481116086272 {
		kd = fw
		goto ig
	}
	DN = Fn1837(m, base.I32_wrap_i64(sY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ba)+16)) = base.F64_convert_i32_u(DN)
	sZ = 72
	*(*int64)(unsafe.Add(a, uint32(ba)+24)) = sZ
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = sZ
	UA = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	*(*int64)(unsafe.Add(a, uint32(ba))) = UA
	Fn1834(m, fs, fv, ba)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, _consts[146]))
	kd = DO
ig:
	ke = fv + 1
	if cm != ke {
		fu = fu + 8
		fv = ke
		fw = kd
		goto ie
	}
id:
	m.G0 = ba + 32
	s0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = s0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = base.F64_convert_i32_u(fs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = UC
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = UD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = s0
	Fn721(m, b+12136, b+4848, 1060536, b+4832)
	a = m.M
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
ih:
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if DQ != 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Fn1758(m, 42, 67216)
	a = m.M
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	goto b
h7:
	DC = Fn1760(m, j7, 7)
	a = m.M
	di = DC
	goto h8
h9:
	ka = j8
	goto ia
ib:
	*(*uint16)(unsafe.Add(a, uint32(a9)+6)) = uint16(kb)
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171]))) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172]))) = UH
	Fn529(m, b+12120, b+4816, 93984, b+4800, 1216776, 1)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	DT = 0
	kf = *(*int32)(unsafe.Add(a, _consts[243]))
	kg = kf + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = kg
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = UJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = DT
	DU = *(*int32)(unsafe.Add(a, _consts[286]))
	if kf < DU {
		kk = kg
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	DV = 0
	kh = *(*int32)(unsafe.Add(a, _consts[243]))
	fx = *(*int32)(unsafe.Add(a, _consts[286]))
	if kh <= fx {
		ki = fx
		goto ij
	}
	fy = fx
ik:
	if fy != 0 {
		goto il
	}
	cn = 8
im:
	if cn < kh {
		fy = cn
		goto ik
	}
	*(*int32)(unsafe.Add(a, _consts[286])) = cn
	ki = cn
ij:
	DW = 0
	DX = *(*int32)(unsafe.Add(a, _consts[287]))
	kj = Fn386(m, DX, ki*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[287])) = kj
	if kj != 0 {
		goto in
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	DZ = *(*int32)(unsafe.Add(a, _consts[287]))
	kl = DZ + kk*164 + -164
	km = b + 9348
	if km == 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(kl)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	do = b6
	dp = b5
	dq = al
	dr = v
	ds = q
	el = p
	dt = o
	du = k
	dv = j
	ex = l
	dw = i
	kG = 0
	goto a0
in:
	DY = *(*int32)(unsafe.Add(a, _consts[243]))
	kk = DY
	goto bZ
il:
	cn = fy << 1
	goto im
io:
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	D7 = Fn1760(m, ko, 7)
	a = m.M
	dl = D7
	goto f3
f4:
	kr = kp
	goto f5
f6:
	*(*uint16)(unsafe.Add(a, uint32(bb)+6)) = uint16(ks)
	goto gb
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175]))) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = U9
	Fn529(m, b+16304, b+7856, 93984, b+7840, 1162560, 1)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	Eo = 0
	kw = *(*int32)(unsafe.Add(a, _consts[243]))
	kx = kw + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = kx
	Ep = *(*int32)(unsafe.Add(a, _consts[286]))
	if kw < Ep {
		kB = kx
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	Eq = 0
	ky = *(*int32)(unsafe.Add(a, _consts[243]))
	fF = *(*int32)(unsafe.Add(a, _consts[286]))
	if ky <= fF {
		kz = fF
		goto ip
	}
	fG = fF
iq:
	if fG != 0 {
		goto ir
	}
	cp = 8
is:
	if cp < ky {
		fG = cp
		goto iq
	}
	*(*int32)(unsafe.Add(a, _consts[286])) = cp
	kz = cp
ip:
	Er = 0
	Es = *(*int32)(unsafe.Add(a, _consts[287]))
	kA = Fn386(m, Es, kz*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[287])) = kA
	if kA != 0 {
		goto it
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Eu = *(*int32)(unsafe.Add(a, _consts[287]))
	kC = Eu + kB*164 + -164
	kD = b + 9348
	if kD == 0 {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(kC)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(kC))) = kD
	A = dn
	y = b7
	B = b8
	E = q
	C = p
	F = o
	z = k
	w = j
	D = l
	G = i
	lI = 0
	goto aZ
it:
	Et = *(*int32)(unsafe.Add(a, _consts[243]))
	kB = Et
	goto b0
ir:
	cp = fG << 1
	goto is
iu:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	EG = *(*int32)(unsafe.Add(a, _consts[287]))
	kM = EG + kL*164 + -164
	kN = b + 9348
	if kN == 0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	H = do
	I = dp
	J = dq
	K = dr
	L = ds
	Q = el
	N = dt
	O = du
	x = dv
	R = ex
	P = dw
	kO = 0
	goto a1
ds:
	EF = *(*int32)(unsafe.Add(a, _consts[243]))
	kL = EF
	goto be
dq:
	cq = fJ << 1
	goto dr
iv:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	E2 = 0
	E3 = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = E3 + -1
	VW = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = VW
	VX = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = VX
	tC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = tC
	tD = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = VZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183]))) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184]))) = tC
	Fn529(m, b+11576, b+4784, 68192, b+4768, 1217712, 1)
	a = m.M
	E4 = m.ExcPending
	if E4 != 0 {
		goto a
	}
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = V1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	V2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187]))) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188]))) = V3
	Fn1867(m, b+11544, b+4752, 93744, 1217784)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gW
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = V4
	if 1 < uint64(gW+-1) {
		goto iw
	}
	xu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	xv = float64(0)
	if base.F64_gt(xu, xv)|base.F64_lt(xu, xv) == 1 {
		goto b1
	}
	cs = b + 16008
aF:
	tE = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = tE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192]))) = Wc
	Fn1867(m, b+11512, b+4704, 94112, 1217928)
	a = m.M
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195]))) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196]))) = tH
	Fn193(m, b+11496, l1, b+4688)
	a = m.M
	Fb = m.ExcPending
	if Fb != 0 {
		goto a
	}
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = tJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1200]))) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1201]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1202]))) = Wg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1203]))) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204]))) = tI
	Fn209(m, b+11480, l1, b+4672, b+4656, b+4640)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto a
	}
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = tL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1207]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1208]))) = Wi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1209]))) = tL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1210]))) = tK
	Fn529(m, b+11464, b+4624, 84080, b+4608, 1218000, 1)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Wk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214]))) = Wm
	Fn1867(m, b+16040, b+4592, 93984, 1218072)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215]))) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216]))) = Wo
	Fn1867(m, b+16024, b+4576, 83048, 1218144)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if Fg != 1 {
		goto ix
	}
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1217]))) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218]))) = Wq
iy:
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = Wt
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 1
	aem = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = base.F64_add(aem, float64(-1))
	if base.I32_wrap_i64(tM) != 0 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Fn1758(m, 42, 67216)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto a
	}
	goto b
dk:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	kQ = base.I32_wrap_i64(tk)
	if kQ&-129 != 67 {
		goto iA
	}
	if kP&-129 == 67 {
		VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
		*(*int64)(unsafe.Add(a, uint32(bd)+24)) = VD
		VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
		*(*int64)(unsafe.Add(a, uint32(bd)+16)) = VE
		VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
		*(*int64)(unsafe.Add(a, uint32(bd))) = VF
		VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = VG
		EL = Fn1850(m, bd+16, bd)
		a = m.M
		dx = EL
		goto T
	}
iA:
	if kQ != kP {
		dx = 0
		goto T
	}
	aei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	aej = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	dx = base.B2i32(base.I32_trunc_sat_f64_u(aei) == base.I32_trunc_sat_f64_u(aej))
	goto T
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1219]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1220]))) = VL
	Fn1167(m, b+11992, b+4160)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = VN
	goto dm
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	kR = 72
	kS = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(kS<<1)+uint32(_consts[172]))))
	fK = kS * 12
	dy = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[173])))
	ES = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[174])))
	if uint32(ES) <= uint32(dy) {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[173]))) = dy + kT
	ET = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(ET+int32(uint32(dy)>>4)))) = uint8(kR)
	cr = dy
iC:
	dz = x + cr
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = cr + 16
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	tp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1223]))) = tp
	tq = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1224]))) = tq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226]))) = tq
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226])))
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225])))
	ts = tr + -1
	if 3 < uint64(ts) {
		goto aG
	}
	switch base.I32_wrap_i64(ts) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto iD
	}
	tt = base.I64_reinterpret_f64(aS)
	if 18444492273895866367 < uint64(tt) {
		goto iE
	}
	tu = tt
iF:
	em = tu
b2:
	EX = 0
	EY = *(*int32)(unsafe.Add(a, _consts[146]))
	kX = EY + cr
	*(*int32)(unsafe.Add(a, uint32(kX))) = 1
	if em == 0 {
		goto iG
	}
	tw = em
iH:
	*(*int64)(unsafe.Add(a, uint32(kX+EX)+16)) = tw
	*(*int32)(unsafe.Add(a, uint32(dz))) = 1
	tx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1227]))) = tx
	ty = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1228]))) = ty
	tz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1229]))) = tz
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1231]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234]))) = base.F64_convert_i32_u(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1235]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1236]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ty
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = tx
	VT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = VT
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = tz
	Fn214(m, b+11960, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1237])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = tB
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1239]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1240]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1241]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1242]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1243]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1244]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = tA
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = as
	Fn471(m, b+11880, b+4032, b+4016, b+4000, b+3984)
	a = m.M
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = VV
	Fn1756(m, b+3968)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	goto b
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1247]))) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1248]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1249]))) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1250]))) = VS
	EQ = Fn1862(m, b+4144, b+4128)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	if EQ != -1 {
		goto S
	}
	goto bd
iB:
	EU = Fn1760(m, kT, kR)
	a = m.M
	cr = EU
	goto iC
aG:
	em = tr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aS)) | -2251799813685248
	goto b2
iD:
	if base.F64_ge(aS, float64(0)) == 0 {
		goto iI
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		goto aG
	}
iI:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto b3
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto b3
	}
	kW = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
iJ:
	em = base.I64_extend_i32_u(kW) | -2212217395085312
	goto b2
iE:
	tu = 9221120237041090560
	goto iF
b3:
	EV = 0
	kU = Fn1738(m, EV, 4)
	a = m.M
	EW = *(*int32)(unsafe.Add(a, _consts[146]))
	fL = kU + EW
	tv = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = tv
	*(*int32)(unsafe.Add(a, uint32(fL))) = base.F64_lt(aS, float64(0))
	if uint64(tv) < 4294967296 {
		goto iK
	}
	kV = 2
iL:
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = kV
	kW = kU
	goto iJ
iK:
	kV = 1
	goto iL
iG:
	tw = -2243003720663040
	goto iH
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	V7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1251]))) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1252]))) = V8
	Fn1867(m, b+11528, b+4720, 93728, 1217856)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Wa
	cs = b + 16320
	goto aF
iw:
	kY = b + 16008
	if gW == 0 {
		cs = kY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256]))) = V6
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255])))
	if gX != 1 {
		goto iM
	}
	xw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256])))
	xx = float64(0)
	dA = base.F64_gt(xw, xx) | base.F64_lt(xw, xx)
aH:
	if dA == 0 {
		cs = kY
		goto aF
	}
	goto b1
iM:
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256])))
	if gX&-129 == 67 {
		E6 = 0
		E7 = *(*int32)(unsafe.Add(a, _consts[146]))
		E8 = *(*int32)(unsafe.Add(a, uint32(E7+base.I32_trunc_sat_f64_u(hr))))
		dA = base.B2i32(E8 != E6)
		goto aH
	}
	if gX == 4 {
		dA = base.F64_ne(hr, float64(0))
		goto aH
	}
	dA = base.B2i32(base.I32_trunc_sat_f64_u(hr) != 0)
	goto aH
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258]))) = Ws
	Fn477(m, b+11448, b+4560)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	goto iy
iz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1259]))) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260]))) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1261]))) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1262]))) = Wx
	Fn529(m, b+15960, b+4544, 83048, b+4528, 1218216, 1)
	a = m.M
	Fj = m.ExcPending
	if Fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1263]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1264]))) = Wz
	Fn1867(m, b+15992, b+4512, 84304, 1218288)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if Fl != 72 {
		goto iN
	}
	aen = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	Fm = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aen))+12))
	if Fm == 0 {
		goto iO
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = tO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1265]))) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1266]))) = tO
	Fn1867(m, b+15928, b+4432, 68168, 1218360)
	a = m.M
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268]))) = tQ
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269]))) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270]))) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1271]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1272]))) = WD
	Fn1159(m, b+11432, b+4416, b+4400, b+4384)
	a = m.M
	Fo = m.ExcPending
	if Fo != 0 {
		goto a
	}
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1273])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = WF
iP:
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = WO
iQ:
	Fz = *(*int32)(unsafe.Add(a, _consts[243]))
	li = Fz
	goto bc
iN:
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276]))) = tZ
	Fn1867(m, b+15896, b+4496, 68168, 1282512)
	a = m.M
	Fx = m.ExcPending
	if Fx != 0 {
		goto a
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = t1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277]))) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278]))) = t1
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1279]))) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1280]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1281]))) = WR
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1282]))) = WS
	Fn1159(m, b+15976, b+4480, b+4464, b+4448)
	a = m.M
	Fy = m.ExcPending
	if Fy != 0 {
		goto a
	}
	goto iQ
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	kZ = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	k0 = 72
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(kZ<<1)+uint32(_consts[172]))))
	fM = kZ * 12
	dB = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[173])))
	Fp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[174])))
	if uint32(Fp) <= uint32(dB) {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[173]))) = dB + k1
	Fq = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Fq+int32(uint32(dB)>>4)))) = uint8(k0)
	ct = dB
iS:
	dC = x + ct
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ct + 16
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283]))) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284]))) = WH
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284])))
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283])))
	tS = tR + -1
	if 3 < uint64(tS) {
		goto aI
	}
	switch base.I32_wrap_i64(tS) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto iT
	}
	tT = base.I64_reinterpret_f64(aT)
	if 18444492273895866367 < uint64(tT) {
		goto iU
	}
	tU = tT
iV:
	en = tU
b4:
	Fu = 0
	Fv = *(*int32)(unsafe.Add(a, _consts[146]))
	k5 = Fv + ct
	*(*int32)(unsafe.Add(a, uint32(k5))) = 1
	if en == 0 {
		goto iW
	}
	tW = en
iX:
	*(*int64)(unsafe.Add(a, uint32(k5+Fu)+16)) = tW
	*(*int32)(unsafe.Add(a, uint32(dC))) = 1
	tX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1285]))) = tX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286]))) = base.F64_convert_i32_u(ct)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1287]))) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1288]))) = WJ
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1289]))) = WK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1290]))) = tX
	Fn804(m, b+11416, b+4352, b+4336)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1291])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = WL
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1292])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = WM
	goto iP
iR:
	Fr = Fn1760(m, k1, k0)
	a = m.M
	ct = Fr
	goto iS
aI:
	en = tR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aT)) | -2251799813685248
	goto b4
iT:
	if base.F64_ge(aT, float64(0)) == 0 {
		goto iY
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) != 0 {
		goto aI
	}
iY:
	if base.F64_ge(aT, float64(2.251799813685248e+15)) == 0 {
		goto b5
	}
	if base.F64_lt(aT, float64(2.251804108652544e+15)) == 0 {
		goto b5
	}
	k4 = base.I32_trunc_sat_f64_u(base.F64_add(aT, float64(-2.251799813685248e+15)))
iZ:
	en = base.I64_extend_i32_u(k4) | -2212217395085312
	goto b4
iU:
	tU = 9221120237041090560
	goto iV
b5:
	Fs = 0
	k2 = Fn1738(m, Fs, 4)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, _consts[146]))
	fN = k2 + Ft
	tV = base.I64_trunc_sat_f64_u(base.F64_abs(aT))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = tV
	*(*int32)(unsafe.Add(a, uint32(fN))) = base.F64_lt(aT, float64(0))
	if uint64(tV) < 4294967296 {
		goto i0
	}
	k3 = 2
i1:
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = k3
	k4 = k2
	goto iZ
i0:
	k3 = 1
	goto i1
iW:
	tW = -2243003720663040
	goto iX
df:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = W1
	Fn477(m, b+11784, b+3920)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = W7
	Fn529(m, b+11768, b+3904, 83048, b+3888, 1217280, 1)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = W9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = Xb
	Fn1867(m, b+11752, b+3872, 83048, 1217352)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1295])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = t4
	g0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1297]))) = g0
	t5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1298]))) = t5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = t3
	cu = b + 3856
	b9 = b + 3840
	FI = m.G0
	be = FI - 32
	m.G0 = be
	t6 = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	if t6 != g0 {
		goto i2
	}
	Xc = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	aep = *(*float64)(unsafe.Add(a, uint32(cu)))
	aeq = *(*float64)(unsafe.Add(a, uint32(b9)))
	dD = base.B2i32(Xc == 1) & base.F64_eq(aep, aeq)
aJ:
	m.G0 = be + 32
	if dD == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = Xh
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = Xi
	Fn1867(m, b+11720, b+3824, 68192, 1217424)
	a = m.M
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t8
	g1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1301]))) = g1
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1302]))) = t9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = t7
	cv = b + 3808
	ca = b + 3792
	FL = m.G0
	bf = FL - 32
	m.G0 = bf
	ua = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	if ua != g1 {
		goto i3
	}
	Xj = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	aet = *(*float64)(unsafe.Add(a, uint32(cv)))
	aeu = *(*float64)(unsafe.Add(a, uint32(ca)))
	dE = base.B2i32(Xj == 1) & base.F64_eq(aet, aeu)
aK:
	m.G0 = bf + 32
	if dE == 0 {
		goto b6
	}
	ub = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1303]))) = ub
	uc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1304]))) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Xp
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ub
	Fn529(m, b+11688, b+3776, 68192, b+3760, 1217496, 1)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Xr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Xt
	Fn1867(m, b+11656, b+3744, 83800, 1217568)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Xv
	FP = *(*int32)(unsafe.Add(a, uint32(H)))
	if FP != 72 {
		goto i4
	}
	aex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	FQ = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aex))+12))
	if FQ == 0 {
		goto i5
	}
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ue
	Fn1867(m, b+16040, b+3664, 68168, 1217640)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ug
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = uf
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ug
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Xy
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Xz
	Fn1159(m, b+11640, b+3648, b+3632, b+3616)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = XB
i6:
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = XK
i7:
	F3 = 0
	F4 = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = F4 + -2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 3
	U = H
	V = I
	W = J
	X = K
	Y = L
	ab = Q
	T = N
	Z = O
	S = x
	ac = R
	aa = P
	goto R
i2:
	k6 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	k7 = base.I32_wrap_i64(t6)
	if k7&-129 != 67 {
		goto i8
	}
	if k6&-129 == 67 {
		Xd = *(*int64)(unsafe.Add(a, uint32(cu)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+24)) = Xd
		Xe = *(*int64)(unsafe.Add(a, uint32(cu)))
		*(*int64)(unsafe.Add(a, uint32(be)+16)) = Xe
		Xf = *(*int64)(unsafe.Add(a, uint32(b9)))
		*(*int64)(unsafe.Add(a, uint32(be))) = Xf
		Xg = *(*int64)(unsafe.Add(a, uint32(b9)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = Xg
		FJ = Fn1850(m, be+16, be)
		a = m.M
		dD = FJ
		goto aJ
	}
i8:
	if k7 != k6 {
		dD = 0
		goto aJ
	}
	aer = *(*float64)(unsafe.Add(a, uint32(cu)))
	aes = *(*float64)(unsafe.Add(a, uint32(b9)))
	dD = base.B2i32(base.I32_trunc_sat_f64_u(aer) == base.I32_trunc_sat_f64_u(aes))
	goto aJ
b6:
	F5 = *(*int32)(unsafe.Add(a, _consts[243]))
	li = F5 + -1
	goto bc
i3:
	k8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	k9 = base.I32_wrap_i64(ua)
	if k9&-129 != 67 {
		goto i9
	}
	if k8&-129 == 67 {
		Xk = *(*int64)(unsafe.Add(a, uint32(cv)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+24)) = Xk
		Xl = *(*int64)(unsafe.Add(a, uint32(cv)))
		*(*int64)(unsafe.Add(a, uint32(bf)+16)) = Xl
		Xm = *(*int64)(unsafe.Add(a, uint32(ca)))
		*(*int64)(unsafe.Add(a, uint32(bf))) = Xm
		Xn = *(*int64)(unsafe.Add(a, uint32(ca)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = Xn
		FM = Fn1850(m, bf+16, bf)
		a = m.M
		dE = FM
		goto aK
	}
i9:
	if k9 != k8 {
		dE = 0
		goto aK
	}
	aev = *(*float64)(unsafe.Add(a, uint32(cv)))
	aew = *(*float64)(unsafe.Add(a, uint32(ca)))
	dE = base.B2i32(base.I32_trunc_sat_f64_u(aev) == base.I32_trunc_sat_f64_u(aew))
	goto aK
i4:
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = up
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = up
	Fn1867(m, b+15992, b+3728, 68168, 1282440)
	a = m.M
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = ur
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ur
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = XO
	Fn1159(m, b+11592, b+3712, b+3696, b+3680)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = XQ
	goto i7
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	la = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	lb = 72
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(la<<1)+uint32(_consts[172]))))
	fO = la * 12
	dF = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[173])))
	FT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[174])))
	if uint32(FT) <= uint32(dF) {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[173]))) = dF + lc
	FU = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(FU+int32(uint32(dF)>>4)))) = uint8(lb)
	cw = dF
jb:
	dG = x + cw
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = XC
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = XD
	ld = b + 3600
	aU = *(*float64)(unsafe.Add(a, uint32(ld)))
	uh = *(*int64)(unsafe.Add(a, uint32(ld)+8))
	ui = uh + -1
	if 3 < uint64(ui) {
		goto aL
	}
	switch base.I32_wrap_i64(ui) {
	default:
	case 1, 2:
		goto aL
	case 3:
		goto jc
	}
	uj = base.I64_reinterpret_f64(aU)
	if 18444492273895866367 < uint64(uj) {
		goto jd
	}
	uk = uj
je:
	eo = uk
b7:
	FY = 0
	FZ = *(*int32)(unsafe.Add(a, _consts[146]))
	lh = FZ + cw
	*(*int32)(unsafe.Add(a, uint32(lh))) = 1
	if eo == 0 {
		goto jf
	}
	um = eo
jg:
	*(*int64)(unsafe.Add(a, uint32(lh+FY)+16)) = um
	*(*int32)(unsafe.Add(a, uint32(dG))) = 1
	un = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313]))) = un
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314]))) = base.F64_convert_i32_u(cw)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = XG
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = un
	Fn804(m, b+11624, b+3584, b+3568)
	a = m.M
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1315])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1316])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = XI
	goto i6
ja:
	FV = Fn1760(m, lc, lb)
	a = m.M
	cw = FV
	goto jb
aL:
	eo = uh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aU)) | -2251799813685248
	goto b7
jc:
	if base.F64_ge(aU, float64(0)) == 0 {
		goto jh
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) != 0 {
		goto aL
	}
jh:
	if base.F64_ge(aU, float64(2.251799813685248e+15)) == 0 {
		goto b8
	}
	if base.F64_lt(aU, float64(2.251804108652544e+15)) == 0 {
		goto b8
	}
	lg = base.I32_trunc_sat_f64_u(base.F64_add(aU, float64(-2.251799813685248e+15)))
ji:
	eo = base.I64_extend_i32_u(lg) | -2212217395085312
	goto b7
jd:
	uk = 9221120237041090560
	goto je
b8:
	FW = 0
	le = Fn1738(m, FW, 4)
	a = m.M
	FX = *(*int32)(unsafe.Add(a, _consts[146]))
	fP = le + FX
	ul = base.I64_trunc_sat_f64_u(base.F64_abs(aU))
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = ul
	*(*int32)(unsafe.Add(a, uint32(fP))) = base.F64_lt(aU, float64(0))
	if uint64(ul) < 4294967296 {
		goto jj
	}
	lf = 2
jk:
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = lf
	lg = le
	goto ji
jj:
	lf = 1
	goto jk
jf:
	um = -2243003720663040
	goto jg
de:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	XR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = XU
	Fn529(m, b+11384, b+3552, 83856, b+3536, 1218432, 1)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = XW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	XX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = X0
	Fn529(m, b+11368, b+3520, 96704, b+3504, 1218504, 1)
	a = m.M
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = X2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	X3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = X4
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = X6
	Fn529(m, b+11352, b+3488, 93984, b+3472, 1218576, 1)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = X8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	X9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = Yb
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = Yc
	Fn529(m, b+11336, b+3456, 94096, b+3440, 1218648, 1)
	a = m.M
	Gb = m.ExcPending
	if Gb != 0 {
		goto a
	}
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Yd
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Ye
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Yf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Yi
	Fn529(m, b+11320, b+3424, 94072, b+3408, 1218720, 1)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	Yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Yk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Yl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Ym
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Yo
	Fn529(m, b+11304, b+3392, 83040, b+3376, 1218792, 1)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Yq
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if Ge != 1 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Ys
	Fn1756(m, b+2464)
	a = m.M
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	goto b
jl:
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if Gg == 3 {
		av = U
		aw = V
		ax = W
		ay = X
		az = c
		aA = d
		aB = e
		aC = Y
		aF = ab
		aD = T
		aE = Z
		an = S
		aG = ac
		au = aa
		goto q
	}
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Yv
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Yy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Gh = 3
	lj = int32(*(*uint8)(unsafe.Add(a, _consts[457])))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj<<1)+uint32(_consts[172]))))
	fQ = lj * 12
	dH = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[173])))
	Gi = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[174])))
	if uint32(Gi) <= uint32(dH) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[173]))) = dH + lk
	Gj = *(*int32)(unsafe.Add(a, _consts[175]))
	Gk = 7
	*(*uint8)(unsafe.Add(a, uint32(Gj+int32(uint32(dH)>>4)))) = uint8(Gk)
	dI = dH
jn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = base.F64_convert_i32_u(dI)
	Gm = 0
	Gn = *(*int32)(unsafe.Add(a, _consts[146]))
	dJ = Gn + dI
	*(*uint16)(unsafe.Add(a, uint32(dJ)+2)) = uint16(Gh)
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(Gm)
	*(*int64)(unsafe.Add(a, uint32(dJ)+4)) = 65536
	ll = dI + 16
	lm = 2147483647
	if uint32(ll) < uint32(lm) {
		goto jo
	}
	ln = lm
jp:
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = ln
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Yz
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = YA
	aey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bg = S + base.I32_trunc_sat_f64_u(aey)
	aez = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(bg)+24)) = aez
	YB = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+16)) = uint8(YB)
	aeA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(bg)+32)) = aeA
	YC = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*uint8)(unsafe.Add(a, uint32(bg)+17)) = uint8(YC)
	Go = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+18)) = uint8(Go)
	*(*int64)(unsafe.Add(a, uint32(bg)+40)) = 0
	Gp = 3
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(Gp)
	lo = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1331])))
	if lo != 0 {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Gq = 0
	Gr = m.G0
	bh = Gr - 32
	m.G0 = bh
	Gs = *(*int32)(unsafe.Add(a, _consts[146]))
	cx = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[1332])))
	fR = Fn1828(m, cx, cx)
	a = m.M
	lp = cx << 3
	if lp == Gq {
		goto jr
	}
	fS = *(*int32)(unsafe.Add(a, _consts[146]))
	Gt = *(*int32)(unsafe.Add(a, uint32(fS+fR)+4))
	base.MemoryCopy(m, fS+Gt, fS+98304, lp)
jr:
	if cx < 1 {
		goto js
	}
	Gu = 0
	Gv = *(*int32)(unsafe.Add(a, _consts[146]))
	fT = 98304
	fU = Gu
	fV = Gv
jt:
	us = *(*int64)(unsafe.Add(a, uint32(fV+fT)))
	if us&-8796093022208 != -1618481116086272 {
		lq = fV
		goto ju
	}
	Gw = Fn1837(m, base.I32_wrap_i64(us))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bh)+16)) = base.F64_convert_i32_u(Gw)
	ut = 72
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = ut
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = ut
	YD = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(bh))) = YD
	Fn1834(m, fR, fU, bh)
	a = m.M
	Gx = *(*int32)(unsafe.Add(a, _consts[146]))
	lq = Gx
ju:
	lr = fU + 1
	if cx != lr {
		fT = fT + 8
		fU = lr
		fV = lq
		goto jt
	}
js:
	m.G0 = bh + 32
	uu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1333]))) = uu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334]))) = base.F64_convert_i32_u(fR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = YE
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = YF
	YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = YG
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = uu
	Fn721(m, b+11256, b+3360, 1060824, b+3344)
	a = m.M
	Gy = m.ExcPending
	if Gy != 0 {
		goto a
	}
jv:
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = YI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = YJ
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = YK
	Fn1867(m, b+11240, b+3328, 84232, 1226928)
	a = m.M
	Gz = m.ExcPending
	if Gz != 0 {
		goto a
	}
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	GA = 3
	ls = int32(*(*uint8)(unsafe.Add(a, _consts[316])))
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(ls<<1)+uint32(_consts[172]))))
	fW = ls * 12
	dK = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[173])))
	GB = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[174])))
	if uint32(GB) <= uint32(dK) {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[173]))) = dK + lt
	GC = *(*int32)(unsafe.Add(a, _consts[175]))
	GD = 72
	*(*uint8)(unsafe.Add(a, uint32(GC+int32(uint32(dK)>>4)))) = uint8(GD)
	bD = dK
jx:
	lu = 0
	GF = *(*int32)(unsafe.Add(a, _consts[146]))
	dL = GF + bD
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = lu
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = GA
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = bD + 16
	*(*int32)(unsafe.Add(a, uint32(dL))) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	lv = 0
	lw = *(*int32)(unsafe.Add(a, _consts[146]))
	fX = lw + T
	GG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if uint32(GG) <= uint32(lv) {
		goto jy
	}
	GH = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if uint32(lv) < uint32(GH) {
		goto jz
	}
jy:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = ux
F:
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uz
	YL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = YL
	if base.I32_wrap_i64(uz) != 0 {
		goto jA
	}
	uA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1339]))) = uA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340]))) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = uA
	YM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = YM
	Fn1040(m, b+11208, b+3312, 0)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = YO
jA:
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = uC
	GK = 0
	Fn1834(m, bD, GK, b+3296)
	a = m.M
	uD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343]))) = uD
	uE = 4681417045860941824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344]))) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = uE
	Fn1834(m, bD, 1, b+3280)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	aeB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	lx = base.I32_trunc_sat_f64_u(aeB)
	ly = 2
	lz = *(*int32)(unsafe.Add(a, _consts[146]))
	fY = lz + lx
	GL = *(*int32)(unsafe.Add(a, uint32(fY)))
	if uint32(GL) <= uint32(ly) {
		goto jB
	}
	GM = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if uint32(ly) < uint32(GM) {
		goto jC
	}
jB:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = uF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = uF
G:
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = uH
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = YP
	if base.I32_wrap_i64(uH) != 0 {
		goto jD
	}
	uI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347]))) = uI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348]))) = base.F64_convert_i32_u(lx)
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = uI
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = YQ
	Fn1040(m, b+11144, b+3264, 2)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto a
	}
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = YS
jD:
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = uK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = uK
	Fn1834(m, bD, 2, b+3248)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = base.F64_convert_i32_u(bD)
	YT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = YU
	Fn1867(m, b+15944, b+3232, 80112, 1227000)
	a = m.M
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = YW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	YX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = YY
	Fn1867(m, b+15912, b+3216, 94072, 1227072)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Y1
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y2
	Fn185(m, b+11112, b, b+3200, b+3184)
	a = m.M
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Y3
	Y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Y4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Y5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Y6
	Fn1867(m, b+15880, b+3168, 67256, 1227144)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Y7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Y7
	Y8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Y8
	Fn1867(m, b+15864, b+3152, 92968, 1227216)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Y9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Za
	Fn1867(m, b+15848, b+3136, 83040, 1227288)
	a = m.M
	GU = m.ExcPending
	if GU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Zb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Zc
	Fn1867(m, b+15832, b+3120, 94112, 1227360)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Zd
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Ze
	Fn208(m, b+11096, b+3104)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = uM
	uN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355]))) = uN
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356]))) = uO
	uP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357]))) = uP
	uQ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358]))) = uQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Zf
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Zg
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = uN
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Zj
	Zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Zk
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = uQ
	Zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Zl
	Zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Zn
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Zp
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Zr
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ZA
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = uM
	Fn317(m, b+11080, l1, b+3088, b+3072, b+3056, b+3040, b+3024, b+3008, b+2992, b+2976, b+2960, b+2944, b+2928, b+2912, b+2896, b+2880)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = uS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = uS
	Fn192(m, b+11032, l1, b+2864)
	a = m.M
	GY = m.ExcPending
	if GY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	ZB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ZC
	Fn1867(m, b+11016, b+2848, 82264, 1227432)
	a = m.M
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ZE
	G1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if G1 != 72 {
		goto jE
	}
	aeC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	G2 = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aeC))+12))
	if G2 == 0 {
		goto jF
	}
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = uU
	Fn1867(m, b+11000, b+2768, 68168, 1227504)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g3
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ZI
	Fn1159(m, b+10984, b+2752, b+2736, b+2720)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ZK
jG:
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ZT
	av = U
	aw = V
	ax = W
	ay = X
	az = c
	aA = d
	aB = e
	aC = Y
	aF = ab
	aD = T
	aE = Z
	an = S
	aG = ac
	au = aa
	goto q
jm:
	Gl = Fn1760(m, lk, 7)
	a = m.M
	dI = Gl
	goto jn
jo:
	ln = ll
	goto jp
jq:
	*(*uint16)(unsafe.Add(a, uint32(bg)+6)) = uint16(lo)
	goto jv
jw:
	GE = Fn1760(m, lt, 72)
	a = m.M
	bD = GE
	goto jx
jz:
	GI = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bV = *(*int64)(unsafe.Add(a, uint32(lw+GI+0)))
	if bV == 0 {
		uy = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = uy
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = uy
		goto F
	}
	if !(18444492273895866367 < uint64(bV)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = bV
		goto F
	}
	if bV&4398046511104 != 0 {
		Fn1739(m, b+11224, bV)
		a = m.M
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = int64(uint64(bV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bV))
	goto F
jC:
	GN = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(lz+GN+16)))
	if bW == 0 {
		uG = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = uG
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = uG
		goto G
	}
	if !(18444492273895866367 < uint64(bW)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = bW
		goto G
	}
	if bW&4398046511104 != 0 {
		Fn1739(m, b+11160, bW)
		a = m.M
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = int64(uint64(bW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bW))
	goto G
jE:
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = u3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = u3
	Fn1867(m, b+15784, b+2832, 68168, 1282728)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ZW
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ZY
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ZZ
	Fn1159(m, b+10936, b+2816, b+2800, b+2784)
	a = m.M
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Z1
	av = U
	aw = V
	ax = W
	ay = X
	az = c
	aA = d
	aB = e
	aC = Y
	aF = ab
	aD = T
	aE = Z
	an = S
	aG = ac
	au = aa
	goto q
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	lA = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	lB = 72
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(lA<<1)+uint32(_consts[172]))))
	fZ = lA * 12
	dM = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[173])))
	G5 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[174])))
	if uint32(G5) <= uint32(dM) {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[173]))) = dM + lC
	G6 = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(G6+int32(uint32(dM)>>4)))) = uint8(lB)
	cy = dM
jI:
	dN = S + cy
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = cy + 16
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ZM
	lD = b + 2704
	aV = *(*float64)(unsafe.Add(a, uint32(lD)))
	uV = *(*int64)(unsafe.Add(a, uint32(lD)+8))
	uW = uV + -1
	if 3 < uint64(uW) {
		goto aM
	}
	switch base.I32_wrap_i64(uW) {
	default:
	case 1, 2:
		goto aM
	case 3:
		goto jJ
	}
	uX = base.I64_reinterpret_f64(aV)
	if 18444492273895866367 < uint64(uX) {
		goto jK
	}
	uY = uX
jL:
	ep = uY
b9:
	Ha = 0
	Hb = *(*int32)(unsafe.Add(a, _consts[146]))
	lH = Hb + cy
	*(*int32)(unsafe.Add(a, uint32(lH))) = 1
	if ep == 0 {
		goto jM
	}
	u0 = ep
jN:
	*(*int64)(unsafe.Add(a, uint32(lH+Ha)+16)) = u0
	*(*int32)(unsafe.Add(a, uint32(dN))) = 1
	u1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369]))) = u1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370]))) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ZN
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ZP
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = u1
	Fn804(m, b+10968, b+2688, b+2672)
	a = m.M
	Hc = m.ExcPending
	if Hc != 0 {
		goto a
	}
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1371])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1372])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ZR
	goto jG
jH:
	G7 = Fn1760(m, lC, lB)
	a = m.M
	cy = G7
	goto jI
aM:
	ep = uV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aV)) | -2251799813685248
	goto b9
jJ:
	if base.F64_ge(aV, float64(0)) == 0 {
		goto jO
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) != 0 {
		goto aM
	}
jO:
	if base.F64_ge(aV, float64(2.251799813685248e+15)) == 0 {
		goto ca
	}
	if base.F64_lt(aV, float64(2.251804108652544e+15)) == 0 {
		goto ca
	}
	lG = base.I32_trunc_sat_f64_u(base.F64_add(aV, float64(-2.251799813685248e+15)))
jP:
	ep = base.I64_extend_i32_u(lG) | -2212217395085312
	goto b9
jK:
	uY = 9221120237041090560
	goto jL
ca:
	G8 = 0
	lE = Fn1738(m, G8, 4)
	a = m.M
	G9 = *(*int32)(unsafe.Add(a, _consts[146]))
	f0 = lE + G9
	uZ = base.I64_trunc_sat_f64_u(base.F64_abs(aV))
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = uZ
	*(*int32)(unsafe.Add(a, uint32(f0))) = base.F64_lt(aV, float64(0))
	if uint64(uZ) < 4294967296 {
		goto jQ
	}
	lF = 2
jR:
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = lF
	lG = lE
	goto jP
jQ:
	lF = 1
	goto jR
jM:
	u0 = -2243003720663040
	goto jN
cb:
	IX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if IX != 0 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	Fn1758(m, 42, 67216)
	a = m.M
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	goto b
c5:
	HE = 0
	HF = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = HF + -1
	aaC = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aaC
	vs = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = vs
	f3 = base.I32_wrap_i64(vs)
	if f3 != 33 {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaD = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1373]))) = aaD
	HG = 0
	aaE = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374]))) = aaE
	HH = m.G0
	ai = HH - 48
	m.G0 = ai
	lU = *(*int32)(unsafe.Add(a, _consts[146]))
	aeJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374])))
	f4 = lU + base.I32_trunc_sat_f64_u(aeJ)
	HI = *(*int32)(unsafe.Add(a, uint32(f4)))
	if HI == HG {
		goto jU
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	if HJ != 0 {
		goto jV
	}
jU:
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = vt
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = vt
H:
	vv = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = vv
	aaF = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = aaF
	lV = base.I32_wrap_i64(vv)
	if lV == 33 {
		goto jW
	}
	if lV != 6 {
		goto jX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = 4665131079630323712
cc:
	m.G0 = ai + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377]))) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378]))) = aaJ
	lW = 7664
	lX = 6
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377])))
	if vw&-129 == 67 {
		goto jY
	}
	cA = 0
I:
	hs = base.F64_convert_i32_s(cA)
jZ:
	*(*int64)(unsafe.Add(a, uint32(A))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hs
	if base.F64_eq(hs, float64(0)) != 0 {
		goto aN
	}
	vx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379]))) = vx
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380]))) = vy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381]))) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382]))) = vy
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383]))) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384]))) = aaL
	HS = m.G0
	bj = HS - 32
	m.G0 = bj
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381])))
	if vz != 1 {
		goto j0
	}
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384])))
	aeM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382])))
	aeN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383])))
	dR = base.B2i32(aaM == 1) & base.F64_eq(aeM, aeN)
aO:
	m.G0 = bj + 32
	if dR != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	vA = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385]))) = vA
	aeQ = *(*float64)(unsafe.Add(a, uint32(z)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386]))) = aeQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387]))) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388]))) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389]))) = aaT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390]))) = vA
	HU = m.G0
	bk = HU - 32
	m.G0 = bk
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
	if vB != 1 {
		goto j1
	}
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
	aeR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
	aeS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389])))
	dS = base.B2i32(aaU == 1) & base.F64_eq(aeR, aeS)
aP:
	m.G0 = bk + 32
	if dS != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391]))) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392]))) = aa0
	Fn1867(m, b+14264, b+7728, 31320, 1213608)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aa1
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1394])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aa2
	l6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if l6 != 33 {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395]))) = aa3
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396]))) = aa4
	HX = 0
	HY = m.G0
	aj = HY - 48
	m.G0 = aj
	l7 = *(*int32)(unsafe.Add(a, _consts[146]))
	aeV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396])))
	f8 = l7 + base.I32_trunc_sat_f64_u(aeV)
	HZ = *(*int32)(unsafe.Add(a, uint32(f8)))
	if HZ == HX {
		goto j3
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	if H0 != 0 {
		goto j4
	}
j3:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = vC
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = vC
J:
	vE = *(*int64)(unsafe.Add(a, uint32(aj)+40))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = vE
	aa5 = *(*int64)(unsafe.Add(a, uint32(aj)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = aa5
	l8 = base.I32_wrap_i64(vE)
	if l8 == 33 {
		goto j5
	}
	if l8 != 6 {
		goto j6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = 4665131079630323712
ce:
	m.G0 = aj + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399]))) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400]))) = aa9
	l9 = 7648
	ma = 8
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399])))
	if vF&-129 == 67 {
		goto j7
	}
	cB = 0
K:
	ht = base.F64_convert_i32_s(cB)
j8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ht
	if base.F64_ne(ht, float64(0)) != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401]))) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402]))) = abf
	Fn1867(m, b+14232, b+7680, 344, 1213680)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1404])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405]))) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406]))) = vH
	mb = 97936
	mc = 32
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405])))
	if vI&-129 == 67 {
		goto j9
	}
	dT = 0
aQ:
	if dT == 0 {
		goto aN
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1407]))) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408]))) = abh
	Fn1867(m, b+14216, b+7648, 94048, 1213752)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1409])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411]))) = vJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412]))) = vK
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413]))) = abi
	abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414]))) = abj
	Ia = m.G0
	bl = Ia - 32
	m.G0 = bl
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411])))
	if vL != 1 {
		goto ka
	}
	abk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414])))
	aeZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412])))
	ae0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413])))
	dU = base.B2i32(abk == 1) & base.F64_eq(aeZ, ae0)
aR:
	m.G0 = bl + 32
	if dU == 0 {
		goto kb
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Ic != 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	Fn1758(m, 42, 67216)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	goto b
c7:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	lM = base.I32_wrap_i64(va)
	if lM&-129 != 67 {
		goto kd
	}
	if lL&-129 == 67 {
		aaj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
		*(*int64)(unsafe.Add(a, uint32(bi)+24)) = aaj
		aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
		*(*int64)(unsafe.Add(a, uint32(bi)+16)) = aak
		aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
		*(*int64)(unsafe.Add(a, uint32(bi))) = aal
		aam = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = aam
		Hn = Fn1850(m, bi+16, bi)
		a = m.M
		dO = Hn
		goto Q
	}
kd:
	if lM != lL {
		dO = 0
		goto Q
	}
	aeF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	aeG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	dO = base.B2i32(base.I32_trunc_sat_f64_u(aeF) == base.I32_trunc_sat_f64_u(aeG))
	goto Q
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1415]))) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416]))) = aar
	Fn1167(m, b+14552, b+6752)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aat
	goto c9
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	lN = 72
	lO = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO<<1)+uint32(_consts[172]))))
	f1 = lO * 12
	dP = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[173])))
	Hu = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[174])))
	if uint32(Hu) <= uint32(dP) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[173]))) = dP + lP
	Hv = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Hv+int32(uint32(dP)>>4)))) = uint8(lN)
	cz = dP
kf:
	dQ = w + cz
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = cz + 16
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = 2
	vf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419]))) = vf
	vg = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420]))) = vg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421]))) = vf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422]))) = vg
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422])))
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421])))
	vi = vh + -1
	if 3 < uint64(vi) {
		goto aS
	}
	switch base.I32_wrap_i64(vi) {
	default:
	case 1, 2:
		goto aS
	case 3:
		goto kg
	}
	vj = base.I64_reinterpret_f64(aW)
	if 18444492273895866367 < uint64(vj) {
		goto kh
	}
	vk = vj
ki:
	eq = vk
cf:
	Hz = 0
	HA = *(*int32)(unsafe.Add(a, _consts[146]))
	lT = HA + cz
	*(*int32)(unsafe.Add(a, uint32(lT))) = 1
	if eq == 0 {
		goto kj
	}
	vm = eq
kk:
	*(*int64)(unsafe.Add(a, uint32(lT+Hz)+16)) = vm
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 1
	vn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1423]))) = vn
	vo = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1424]))) = vo
	vp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1425]))) = vp
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1426]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1427]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1428]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1429]))) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430]))) = base.F64_convert_i32_u(cz)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1431]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1432]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1433]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1434]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1435]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1436]))) = vn
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437]))) = aaz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438]))) = vp
	Fn214(m, b+14520, b+6688, b+6672, b+6656, b+6640)
	a = m.M
	HB = m.ExcPending
	if HB != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vr
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1441]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1442]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1443]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1444]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1445]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1446]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1447]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1448]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1449]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1451]))) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1452]))) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454]))) = at
	Fn471(m, b+14440, b+6624, b+6608, b+6592, b+6576)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456]))) = aaA
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458]))) = aaB
	Fn1756(m, b+6560)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	goto b
da:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1459]))) = aav
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1460]))) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1461]))) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1462]))) = aay
	Hs = Fn1862(m, b+6736, b+6720)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	if Hs != -1 {
		goto ba
	}
	goto bb
ke:
	Hw = Fn1760(m, lP, lN)
	a = m.M
	cz = Hw
	goto kf
aS:
	eq = vh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aW)) | -2251799813685248
	goto cf
kg:
	if base.F64_ge(aW, float64(0)) == 0 {
		goto kl
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) != 0 {
		goto aS
	}
kl:
	if base.F64_ge(aW, float64(2.251799813685248e+15)) == 0 {
		goto cg
	}
	if base.F64_lt(aW, float64(2.251804108652544e+15)) == 0 {
		goto cg
	}
	lS = base.I32_trunc_sat_f64_u(base.F64_add(aW, float64(-2.251799813685248e+15)))
km:
	eq = base.I64_extend_i32_u(lS) | -2212217395085312
	goto cf
kh:
	vk = 9221120237041090560
	goto ki
cg:
	Hx = 0
	lQ = Fn1738(m, Hx, 4)
	a = m.M
	Hy = *(*int32)(unsafe.Add(a, _consts[146]))
	f2 = lQ + Hy
	vl = base.I64_trunc_sat_f64_u(base.F64_abs(aW))
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = vl
	*(*int32)(unsafe.Add(a, uint32(f2))) = base.F64_lt(aW, float64(0))
	if uint64(vl) < 4294967296 {
		goto kn
	}
	lR = 2
ko:
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = lR
	lS = lQ
	goto km
kn:
	lR = 1
	goto ko
kj:
	vm = -2243003720663040
	goto kk
jT:
	hs = base.F64_convert_i32_u(base.B2i32(2 < uint32(f3&-5)) & base.B2i32(f3&-129 != 67))
	goto jZ
jV:
	HK = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	bX = *(*int64)(unsafe.Add(a, uint32(lU+HK)))
	if bX == 0 {
		vu = 0
		*(*int64)(unsafe.Add(a, uint32(ai)+40)) = vu
		*(*int64)(unsafe.Add(a, uint32(ai)+32)) = vu
		goto H
	}
	if !(18444492273895866367 < uint64(bX)) {
		*(*int64)(unsafe.Add(a, uint32(ai)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ai)+32)) = bX
		goto H
	}
	if bX&4398046511104 != 0 {
		Fn1739(m, ai+32, bX)
		a = m.M
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = int64(uint64(bX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ai)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bX))
	goto H
jX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = 4665148671816368128
	goto cc
jW:
	aaG = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ai))) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = aaH
	Fn732(m, ai+32, ai)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	aeK = *(*float64)(unsafe.Add(a, uint32(ai)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aeK))
	goto cc
jY:
	aeL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378])))
	f5 = base.I32_trunc_sat_f64_u(aeL)
	if lW == f5 {
		cA = 1
		goto I
	}
	HL = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[146]))
	f7 = f6 + f5
	HM = *(*int32)(unsafe.Add(a, uint32(f7)))
	if HM != lX {
		goto kp
	}
	if vw == 195 {
		goto kq
	}
	HN = Fn1848(m, lW, f5, lX)
	a = m.M
	cA = HN
	goto I
kp:
	cA = HL
	goto I
kq:
	HO = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	HP = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[367])))
	HQ = *(*int32)(unsafe.Add(a, uint32(f7+6)))
	HR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[368])))
	cA = base.B2i32(HO == HP) & base.B2i32(HQ == HR)
	goto I
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463]))) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464]))) = abQ
	Fn1867(m, b+14072, b+7360, 93984, 1213896)
	a = m.M
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1467]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1468]))) = g6
	Fn1867(m, b+14056, b+7344, 83048, 1213968)
	a = m.M
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = v8
	abR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1470])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = abR
	if base.I32_wrap_i64(v8) != 1 {
		goto kr
	}
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471]))) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472]))) = abT
ks:
	abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = abX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	ae3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(ae3, float64(-1))
	Iz = *(*int32)(unsafe.Add(a, uint32(y)))
	if Iz != 0 {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	Fn1758(m, 42, 67216)
	a = m.M
	IA = m.ExcPending
	if IA != 0 {
		goto a
	}
	goto b
j0:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1384])))
	lZ = base.I32_wrap_i64(vz)
	if lZ&-129 != 67 {
		goto ku
	}
	if lY&-129 == 67 {
		aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381])))
		*(*int64)(unsafe.Add(a, uint32(bj)+24)) = aaN
		aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382])))
		*(*int64)(unsafe.Add(a, uint32(bj)+16)) = aaO
		aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383])))
		*(*int64)(unsafe.Add(a, uint32(bj))) = aaP
		aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384])))
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = aaQ
		HT = Fn1850(m, bj+16, bj)
		a = m.M
		dR = HT
		goto aO
	}
ku:
	if lZ != lY {
		dR = 0
		goto aO
	}
	aeO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382])))
	aeP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383])))
	dR = base.B2i32(base.I32_trunc_sat_f64_u(aeO) == base.I32_trunc_sat_f64_u(aeP))
	goto aO
j1:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
	l5 = base.I32_wrap_i64(vB)
	if l5&-129 != 67 {
		goto kv
	}
	if l4&-129 == 67 {
		aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
		*(*int64)(unsafe.Add(a, uint32(bk)+24)) = aaV
		aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
		*(*int64)(unsafe.Add(a, uint32(bk)+16)) = aaW
		aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389])))
		*(*int64)(unsafe.Add(a, uint32(bk))) = aaX
		aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = aaY
		HV = Fn1850(m, bk+16, bk)
		a = m.M
		dS = HV
		goto aP
	}
kv:
	if l5 != l4 {
		dS = 0
		goto aP
	}
	aeT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
	aeU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389])))
	dS = base.B2i32(base.I32_trunc_sat_f64_u(aeT) == base.I32_trunc_sat_f64_u(aeU))
	goto aP
j2:
	if l6 == 6 {
		goto kw
	}
	xz = float64(0)
kx:
	ht = xz
	goto j8
j4:
	H1 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	bY = *(*int64)(unsafe.Add(a, uint32(l7+H1)))
	if bY == 0 {
		vD = 0
		*(*int64)(unsafe.Add(a, uint32(aj)+40)) = vD
		*(*int64)(unsafe.Add(a, uint32(aj)+32)) = vD
		goto J
	}
	if !(18444492273895866367 < uint64(bY)) {
		*(*int64)(unsafe.Add(a, uint32(aj)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(aj)+32)) = bY
		goto J
	}
	if bY&4398046511104 != 0 {
		Fn1739(m, aj+32, bY)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = int64(uint64(bY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aj)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bY))
	goto J
j6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = 4665148671816368128
	goto ce
j5:
	aa6 = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = aa7
	Fn732(m, aj+32, aj)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = 195
	aeW = *(*float64)(unsafe.Add(a, uint32(aj)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aeW))
	goto ce
j7:
	aeX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400])))
	f9 = base.I32_trunc_sat_f64_u(aeX)
	if l9 == f9 {
		cB = 1
		goto K
	}
	H2 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[146]))
	gb = ga + f9
	H3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if H3 != ma {
		goto ky
	}
	if vF == 195 {
		goto kz
	}
	H4 = Fn1848(m, l9, f9, ma)
	a = m.M
	cB = H4
	goto K
ky:
	cB = H2
	goto K
kz:
	aba = *(*int64)(unsafe.Add(a, uint32(gb+4)))
	abb = *(*int64)(unsafe.Add(a, uint32(ga)+uint32(_consts[482])))
	abc = *(*int64)(unsafe.Add(a, uint32(gb+4)))
	abd = *(*int64)(unsafe.Add(a, uint32(ga)+uint32(_consts[482])))
	cB = base.B2i32(aba == abb) & base.B2i32(abc == abd)
	goto K
kw:
	xz = float64(1)
	goto kx
j9:
	aeY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406])))
	gc = base.I32_trunc_sat_f64_u(aeY)
	if mb == gc {
		dT = 1
		goto aQ
	}
	H6 = 0
	md = *(*int32)(unsafe.Add(a, _consts[146]))
	me = md + gc
	H7 = *(*int32)(unsafe.Add(a, uint32(me)))
	if H7 != mc {
		gg = H6
		goto aT
	}
	if vI == 195 {
		goto kA
	}
	H8 = Fn1848(m, mb, gc, mc)
	a = m.M
	dT = H8
	goto aQ
aT:
	dT = gg
	goto aQ
kA:
	gd = me + 4
	ge = md + 97940
	gf = 31
kB:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	mh = base.B2i32(mf == mg)
	if mf != mg {
		gg = mh
		goto aT
	}
	mi = 1
	if gf != 0 {
		gd = gd + mi
		ge = ge + mi
		gf = gf + -1
		goto kB
	}
	gg = mh
	goto aT
ka:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1414])))
	mk = base.I32_wrap_i64(vL)
	if mk&-129 != 67 {
		goto kC
	}
	if mj&-129 == 67 {
		abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411])))
		*(*int64)(unsafe.Add(a, uint32(bl)+24)) = abl
		abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412])))
		*(*int64)(unsafe.Add(a, uint32(bl)+16)) = abm
		abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413])))
		*(*int64)(unsafe.Add(a, uint32(bl))) = abn
		abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414])))
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = abo
		Ib = Fn1850(m, bl+16, bl)
		a = m.M
		dU = Ib
		goto aR
	}
kC:
	if mk != mj {
		dU = 0
		goto aR
	}
	ae1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412])))
	ae2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413])))
	dU = base.B2i32(base.I32_trunc_sat_f64_u(ae1) == base.I32_trunc_sat_f64_u(ae2))
	goto aR
aU:
	abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = abM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1473]))) = abN
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1474]))) = abO
	Fn1756(m, b+7376)
	a = m.M
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	goto b
kb:
	if base.I32_wrap_i64(C) != 72 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	ml = 72
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<1)+uint32(_consts[172]))))
	gh = dV * 12
	dW = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[173])))
	If = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[174])))
	if uint32(If) <= uint32(dW) {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[173]))) = dW + mm
	Ig = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Ig+int32(uint32(dW)>>4)))) = uint8(ml)
	dX = dW
kF:
	gi = w + dX
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = dX + 16
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	*(*int64)(unsafe.Add(a, uint32(gi)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	mn = 72
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<1)+uint32(_consts[172]))))
	gj = dV * 12
	dY = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[173])))
	Ii = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[174])))
	if uint32(Ii) <= uint32(dY) {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[173]))) = dY + mo
	Ij = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Ij+int32(uint32(dY)>>4)))) = uint8(mn)
	cb = dY
kH:
	dZ = w + cb
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = cb + 16
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475]))) = abv
	abw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476]))) = abw
	aX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476])))
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475])))
	vN = vM + -1
	if 3 < uint64(vN) {
		goto aV
	}
	switch base.I32_wrap_i64(vN) {
	default:
	case 1, 2:
		goto aV
	case 3:
		goto kI
	}
	vO = base.I64_reinterpret_f64(aX)
	if 18444492273895866367 < uint64(vO) {
		goto kJ
	}
	vP = vO
kK:
	er = vP
ch:
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[146]))
	ms = Io + cb
	*(*int32)(unsafe.Add(a, uint32(ms))) = 1
	if er == 0 {
		goto kL
	}
	vR = er
kM:
	*(*int64)(unsafe.Add(a, uint32(ms+In)+16)) = vR
	vS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1477]))) = vS
	vT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1478]))) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480]))) = vT
	aY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480])))
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479])))
	vV = vU + -1
	if 3 < uint64(vV) {
		goto aW
	}
	switch base.I32_wrap_i64(vV) {
	default:
	case 1, 2:
		goto aW
	case 3:
		goto kN
	}
	vW = base.I64_reinterpret_f64(aY)
	if 18444492273895866367 < uint64(vW) {
		goto kO
	}
	vX = vW
kP:
	es = vX
ci:
	Ir = *(*int32)(unsafe.Add(a, _consts[146]))
	mw = Ir + cb
	*(*int32)(unsafe.Add(a, uint32(mw))) = 2
	if es == 0 {
		goto kQ
	}
	vZ = es
kR:
	*(*int64)(unsafe.Add(a, uint32(mw+8)+16)) = vZ
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 2
	v0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1481]))) = v0
	v1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1482]))) = v1
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1483]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1484]))) = et
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485]))) = base.F64_convert_i32_u(dX)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486]))) = base.F64_convert_i32_u(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	abx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489]))) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490]))) = abA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1491]))) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1492]))) = v0
	abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493]))) = abB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1494]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1495]))) = et
	abC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1496]))) = abC
	Fn994(m, b+14168, b+7456, b+7440, b+7424, b+7408, b+7392)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abE
	goto aU
kc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499]))) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1500]))) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1501]))) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502]))) = abs
	Fn529(m, b+14200, b+7600, 93984, b+7584, 1213824, 1)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abu
	goto aU
kD:
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = v3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1505]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506]))) = v3
	Fn1867(m, b+16024, b+7568, 100752, 1282224)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = v5
	v6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1507]))) = v6
	v7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1508]))) = v7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509]))) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510]))) = v5
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511]))) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512]))) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1513]))) = abH
	abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1514]))) = abI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1515]))) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1516]))) = v6
	Fn1166(m, b+14104, b+7552, b+7536, b+7520, b+7504)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abK
	goto aU
kE:
	Ih = Fn1760(m, mm, ml)
	a = m.M
	dX = Ih
	goto kF
kG:
	Ik = Fn1760(m, mo, mn)
	a = m.M
	cb = Ik
	goto kH
aV:
	er = vM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aX)) | -2251799813685248
	goto ch
kI:
	if base.F64_ge(aX, float64(0)) == 0 {
		goto kS
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) != 0 {
		goto aV
	}
kS:
	if base.F64_ge(aX, float64(2.251799813685248e+15)) == 0 {
		goto cj
	}
	if base.F64_lt(aX, float64(2.251804108652544e+15)) == 0 {
		goto cj
	}
	mr = base.I32_trunc_sat_f64_u(base.F64_add(aX, float64(-2.251799813685248e+15)))
kT:
	er = base.I64_extend_i32_u(mr) | -2212217395085312
	goto ch
kJ:
	vP = 9221120237041090560
	goto kK
cj:
	Il = 0
	mp = Fn1738(m, Il, 4)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, _consts[146]))
	gk = mp + Im
	vQ = base.I64_trunc_sat_f64_u(base.F64_abs(aX))
	*(*int64)(unsafe.Add(a, uint32(gk)+8)) = vQ
	*(*int32)(unsafe.Add(a, uint32(gk))) = base.F64_lt(aX, float64(0))
	if uint64(vQ) < 4294967296 {
		goto kU
	}
	mq = 2
kV:
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = mq
	mr = mp
	goto kT
kU:
	mq = 1
	goto kV
kL:
	vR = -2243003720663040
	goto kM
aW:
	es = vU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aY)) | -2251799813685248
	goto ci
kN:
	if base.F64_ge(aY, float64(0)) == 0 {
		goto kW
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) != 0 {
		goto aW
	}
kW:
	if base.F64_ge(aY, float64(2.251799813685248e+15)) == 0 {
		goto ck
	}
	if base.F64_lt(aY, float64(2.251804108652544e+15)) == 0 {
		goto ck
	}
	mv = base.I32_trunc_sat_f64_u(base.F64_add(aY, float64(-2.251799813685248e+15)))
kX:
	es = base.I64_extend_i32_u(mv) | -2212217395085312
	goto ci
kO:
	vX = 9221120237041090560
	goto kP
ck:
	Ip = 0
	mt = Fn1738(m, Ip, 4)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[146]))
	gl = mt + Iq
	vY = base.I64_trunc_sat_f64_u(base.F64_abs(aY))
	*(*int64)(unsafe.Add(a, uint32(gl)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(gl))) = base.F64_lt(aY, float64(0))
	if uint64(vY) < 4294967296 {
		goto kY
	}
	mu = 2
kZ:
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = mu
	mv = mt
	goto kX
kY:
	mu = 1
	goto kZ
kQ:
	vZ = -2243003720663040
	goto kR
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = abV
	Fn477(m, b+14040, b+7328)
	a = m.M
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	goto ks
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521]))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522]))) = abZ
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523]))) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524]))) = ab1
	Fn529(m, b+14024, b+7312, 83048, b+7296, 1214040, 1)
	a = m.M
	IB = m.ExcPending
	if IB != 0 {
		goto a
	}
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1525])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1526])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ab3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	ab4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1527]))) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1528]))) = ab5
	Fn1867(m, b+14008, b+7280, 94112, 1214112)
	a = m.M
	IC = m.ExcPending
	if IC != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = wa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532]))) = wa
	Fn193(m, b+16592, l1, b+7264)
	a = m.M
	ID = m.ExcPending
	if ID != 0 {
		goto a
	}
	ab6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ab7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	ab8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1533]))) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1534]))) = ab9
	Fn1867(m, b+13992, b+7248, 83856, 1214184)
	a = m.M
	IE = m.ExcPending
	if IE != 0 {
		goto a
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1535])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1536])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = wb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	aca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1537]))) = aca
	acb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1538]))) = acb
	Fn1867(m, b+13976, b+7232, 93744, 1214256)
	a = m.M
	IF = m.ExcPending
	if IF != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = g7
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1540])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = acc
	if 1 < uint64(g7+-1) {
		goto k0
	}
	xA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	xB = float64(0)
	if base.F64_gt(xA, xB)|base.F64_lt(xA, xB) == 1 {
		goto cl
	}
	cC = b + 16256
aX:
	g9 = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1541]))) = acj
	ack = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542]))) = ack
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1543]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544]))) = ha
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1545]))) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1546]))) = acm
	Fn209(m, b+13944, l1, b+7184, b+7168, b+7152)
	a = m.M
	IK = m.ExcPending
	if IK != 0 {
		goto a
	}
	acn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1547])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = acn
	aco = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aco
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	IL = 0
	IM = *(*int32)(unsafe.Add(a, _consts[184]))
	my = Fn1738(m, IL, 6)
	a = m.M
	IN = *(*int32)(unsafe.Add(a, _consts[146]))
	mz = my + IN
	*(*int32)(unsafe.Add(a, uint32(mz)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mz))) = IM + 279
	wd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = wd
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1549]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1550]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1551]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1552]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(my)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553]))) = wd
	acp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554]))) = acp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1557]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1558]))) = by
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1559]))) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1560]))) = acr
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561]))) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562]))) = act
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564]))) = acv
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1565]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1566]))) = acx
	acy = *(*int64)(unsafe.Add(a, uint32(l2)))
	acz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1567]))) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1568]))) = acB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1569]))) = acz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1570]))) = acy
	Fn242(m, b+13896, b+7136, l1, b+7120, b+7104, b+7088, b+7072, b+7056, b+7040, b+7024, b+7008)
	a = m.M
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	goto cb
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571]))) = acf
	acg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572]))) = acg
	Fn1867(m, b+13960, b+7200, 93728, 1214328)
	a = m.M
	IJ = m.ExcPending
	if IJ != 0 {
		goto a
	}
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1573])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ach
	aci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1574])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aci
	cC = b + 16384
	goto aX
k0:
	mx = b + 16256
	if g7 == 0 {
		cC = mx
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1575]))) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1576]))) = ace
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1575])))
	if g8 != 1 {
		goto k1
	}
	xC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1576])))
	xD = float64(0)
	d0 = base.F64_gt(xC, xD) | base.F64_lt(xC, xD)
aY:
	if d0 == 0 {
		cC = mx
		goto aX
	}
	goto cl
k1:
	hu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1576])))
	if g8&-129 == 67 {
		IG = 0
		IH = *(*int32)(unsafe.Add(a, _consts[146]))
		II = *(*int32)(unsafe.Add(a, uint32(IH+base.I32_trunc_sat_f64_u(hu))))
		d0 = base.B2i32(II != IG)
		goto aY
	}
	if g8 == 4 {
		d0 = base.F64_ne(hu, float64(0))
		goto aY
	}
	d0 = base.B2i32(base.I32_trunc_sat_f64_u(hu) != 0)
	goto aY
db:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577]))) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578]))) = acI
	Fn477(m, b+14344, b+6512)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579]))) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580]))) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1581]))) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1582]))) = acO
	Fn529(m, b+14328, b+6496, 83048, b+6480, 1213536, 1)
	a = m.M
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	IV = 0
	IW = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = IW + -1
	acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1583])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1584])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = acQ
	goto cb
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
	acR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1585]))) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1586]))) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1587]))) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1588]))) = acU
	Fn529(m, b+13880, b+6464, 93984, b+6448, 1215408, 1)
	a = m.M
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1589])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = acW
	av = f
	aw = g
	ax = h
	ay = n
	az = A
	aA = y
	aB = B
	aC = E
	aF = C
	aD = F
	aE = z
	an = w
	aG = D
	au = G
	goto q
cQ:
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ww
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ww
	Fn1867(m, b+10840, b+2656, 100752, 1282800)
	a = m.M
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1591])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1592])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = wy
	wz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1593]))) = wz
	wA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1594]))) = wA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = wy
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ac8
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = wA
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = wz
	Fn1166(m, b+10824, b+2640, b+2624, b+2608, b+2592)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto a
	}
	goto g
cR:
	I3 = Fn1760(m, mB, mA)
	a = m.M
	d3 = I3
	goto cS
cT:
	I6 = Fn1760(m, mD, mC)
	a = m.M
	cc = I6
	goto cU
O:
	eu = wf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aZ)) | -2251799813685248
	goto a8
cV:
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto k2
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) != 0 {
		goto O
	}
k2:
	if base.F64_ge(aZ, float64(2.251799813685248e+15)) == 0 {
		goto cm
	}
	if base.F64_lt(aZ, float64(2.251804108652544e+15)) == 0 {
		goto cm
	}
	mH = base.I32_trunc_sat_f64_u(base.F64_add(aZ, float64(-2.251799813685248e+15)))
k3:
	eu = base.I64_extend_i32_u(mH) | -2212217395085312
	goto a8
cW:
	wi = 9221120237041090560
	goto cX
cm:
	I7 = 0
	mF = Fn1738(m, I7, 4)
	a = m.M
	I8 = *(*int32)(unsafe.Add(a, _consts[146]))
	gq = mF + I8
	wj = base.I64_trunc_sat_f64_u(base.F64_abs(aZ))
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = wj
	*(*int32)(unsafe.Add(a, uint32(gq))) = base.F64_lt(aZ, float64(0))
	if uint64(wj) < 4294967296 {
		goto k4
	}
	mG = 2
k5:
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = mG
	mH = mF
	goto k3
k4:
	mG = 1
	goto k5
cY:
	wk = -2243003720663040
	goto cZ
P:
	ev = wn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a0)) | -2251799813685248
	goto a9
c0:
	if base.F64_ge(a0, float64(0)) == 0 {
		goto k6
	}
	if base.F64_lt(a0, float64(4.294967296e+09)) != 0 {
		goto P
	}
k6:
	if base.F64_ge(a0, float64(2.251799813685248e+15)) == 0 {
		goto cn
	}
	if base.F64_lt(a0, float64(2.251804108652544e+15)) == 0 {
		goto cn
	}
	mM = base.I32_trunc_sat_f64_u(base.F64_add(a0, float64(-2.251799813685248e+15)))
k7:
	ev = base.I64_extend_i32_u(mM) | -2212217395085312
	goto a9
c1:
	wq = 9221120237041090560
	goto c2
cn:
	Jb = 0
	mK = Fn1738(m, Jb, 4)
	a = m.M
	Jc = *(*int32)(unsafe.Add(a, _consts[146]))
	gr = mK + Jc
	wr = base.I64_trunc_sat_f64_u(base.F64_abs(a0))
	*(*int64)(unsafe.Add(a, uint32(gr)+8)) = wr
	*(*int32)(unsafe.Add(a, uint32(gr))) = base.F64_lt(a0, float64(0))
	if uint64(wr) < 4294967296 {
		goto k8
	}
	mL = 2
k9:
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = mL
	mM = mK
	goto k7
k8:
	mL = 1
	goto k9
c3:
	ws = -2243003720663040
	goto c4
cO:
	mO = int32(ac9)
	m.G0 = b
	mP = *(*int32)(unsafe.Add(a, uint32(mO+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = b + 9348
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if mR == 0 {
		goto co
	}
	if mQ == 0 {
		goto co
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(gs)))
	if Ji == mQ {
		goto la
	}
	gt = 0
lb:
	if gt != 0 {
		Jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		ae5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		Jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		Jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		Jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		Jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		Jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		Jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		Jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		Jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		Js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		Jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		Ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		hv = gt
		f = Jt
		g = Ju
		h = Js
		n = Jr
		c = Jq
		d = Jp
		e = Jo
		r = Jn
		t = ada
		u = Jm
		ad = Jl
		ae = Jk
		af = ae5
		bz = Jj
		cD = mP
		goto cp
	}
	Fn22(m, gs, mP)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
co:
	base.Wasm_trap_unreachable()
	for {
	}
la:
	gt = mR
	goto lb
}
