package p4

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p3"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, xQ, b, j, hI, f, g, h, n, c, d, e, s, u, ad, ae int32
	var bA, cI, xR, xS, xT, xU, b1, xV, xW, ag, hJ, eF, xX, xY, xZ, hK int32
	var hL, hM, eG, x0, eH, eI, x1, x2, x3, x4, x5, x6, ch, x7, i, k int32
	var cJ, hN, x8, cK, hO, x9, cL, hP, ya, yb, eJ, yc, yd, ye, cM, yf int32
	var yg, hQ, yh, hR, yi, yj, hS, yk, yl, ym, yn, yo, yp, yq, yr, hT int32
	var ys, yt, yu, yv, yw, yx, yy, yz, yA, eK, yB, yC, yD, cN, yE, eL int32
	var yF, yG, yH, cO, yI, yJ, yK, yL, yM, eM, yN, yO, yP, cP, yQ, yR int32
	var eN, yS, yT, yU, cQ, hU, hV, eO, cR, yV, yW, yX, yY, ci, yZ, hW int32
	var cS, hX, hY, y0, hZ, h0, eP, cT, y1, y2, y3, cj, cU, h1, y4, h2 int32
	var y5, eQ, h3, h4, y6, y7, h5, y8, y9, za, zb, zc, zd, eR, ze, zf int32
	var zg, cV, zh, zi, h6, zj, h7, zk, zl, h8, zm, zn, ah, h9, eS, zo int32
	var zp, zq, ia, ib, ic, id, eT, zr, eU, eV, zs, zt, ck, zu, zv, zw int32
	var zx, zy, zz, cl, b2, zA, a1, ie, ig, zB, cW, zC, zD, eW, zE, zF int32
	var zG, cX, zH, zI, zJ, ih, ii, ij, eX, zK, eY, eZ, zL, zM, cm, zN int32
	var zO, e0, zP, zQ, e1, zR, zS, ik, il, im, e2, cY, zT, zU, zV, b3 int32
	var cZ, in, zW, io, zX, e3, ip, iq, zY, zZ, ir, is, z0, it, z1, e4 int32
	var iu, iv, z2, iw, z3, z4, z5, z6, z7, z8, z9, e5, Aa, Ab, Ac, c0 int32
	var Ad, Ae, ix, iy, iz, e6, c1, Af, Ag, Ah, cn, c2, iA, Ai, iB, Aj int32
	var e7, iC, iD, Ak, Al, iE, Am, An, Ao, Ap, Aq, Ar, As, At, Au, iF int32
	var Av, iG, Aw, c3, iH, iI, Ax, a2, Ay, iJ, iK, e8, c4, Az, AA, AB int32
	var AC, o, iL, AD, c5, AE, AF, AG, AH, iM, c6, iN, iO, iP, c7, aH int32
	var AI, AJ, AK, AL, AM, e9, b4, bB, AN, AO, AP, AQ, AR, AS, AT, q int32
	var ak, AU, iQ, fa, AV, AW, AX, AY, AZ, A0, iR, A1, A2, A3, iS, A4 int32
	var a3, iT, iU, A5, c8, iV, iW, iX, fb, A6, A7, A8, A9, Ba, a4, iY int32
	var iZ, Bb, c9, i0, i1, i2, fc, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, a5 int32
	var i3, i4, Bk, da, Bl, Bm, i5, i6, i7, fd, db, Bn, Bo, Bp, bC, dc int32
	var Bq, i8, Br, fe, i9, ja, Bs, Bt, jb, Bu, jc, Bv, ff, jd, je, Bw int32
	var jf, Bx, jg, By, fg, jh, ji, Bz, jj, BA, BB, BC, dd, jk, jl, fh int32
	var BD, BE, BF, BG, jm, jn, fi, BH, BI, BJ, BK, BL, BM, v, BN, a6 int32
	var jo, jp, BO, de, BP, BQ, jq, BR, jr, BS, fj, BT, BU, BV, df, js int32
	var jt, ju, fk, dg, BW, BX, BY, bD, dh, jv, BZ, jw, B0, fl, jx, jy int32
	var B1, B2, jz, jA, B3, jB, B4, fm, jC, jD, B5, jE, jF, B6, jG, B7 int32
	var fn, jH, jI, B8, jJ, B9, Ca, Cb, jK, jL, jM, fo, Cc, Cd, Ce, Cf int32
	var b5, jN, jO, fp, Cg, Ch, Ci, Cj, jP, jQ, fq, Ck, Cl, Cm, Cn, jR int32
	var jS, fr, Co, Cp, Cq, Cr, jT, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA int32
	var a7, jU, jV, CB, di, jW, jX, fs, dj, CC, CD, CE, CF, co, CG, jY int32
	var dk, jZ, j0, j1, j2, ft, CH, CI, CJ, CK, CL, CM, j3, j4, j5, j6 int32
	var fu, CN, CO, CP, CQ, CR, CS, j7, j8, j9, fv, CT, CU, CV, CW, CX int32
	var CY, CZ, a8, ka, kb, C0, dl, kc, kd, ke, fw, C1, C2, C3, C4, C5 int32
	var C6, kf, kg, kh, ki, fx, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg int32
	var Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, kj, kk, fy int32
	var dm, Du, Dv, Dw, Dx, dn, Dy, Dz, do, kl, km, kn, b6, DA, ko, DB int32
	var DC, a9, DD, cp, fz, kp, fA, DE, DF, DG, fB, fC, fD, DH, DI, kq int32
	var kr, DJ, DK, DL, DM, DN, DO, al, DP, DQ, DR, DS, DT, DU, DV, DW int32
	var DX, DY, DZ, D0, D1, D2, D3, ks, kt, fE, dp, D4, D5, D6, D7, dq int32
	var D8, D9, dr, ku, kv, kw, ba, Ea, Eb, b7, b8, kx, Ec, Ed, bb, Ee int32
	var cq, fF, ky, fG, Ef, Eg, Eh, fH, fI, fJ, Ei, Ej, kz, kA, Ek, El int32
	var Em, En, Eo, kB, kC, Ep, Eq, kD, fK, fL, cr, kE, Er, Es, kF, Et int32
	var kG, Eu, kH, kI, Ev, Ew, Ex, Ey, kJ, kK, fM, ds, Ez, EA, EB, EC int32
	var dt, ED, EE, du, kL, kM, kN, bc, EF, EG, b9, ca, kO, EH, EI, bd int32
	var EJ, cs, fN, kP, fO, EK, EL, EM, fP, fQ, fR, EN, EO, kQ, kR, EP int32
	var dv, EQ, ER, ES, ET, kS, kT, EU, EV, kU, fS, fT, ct, kV, EW, EX int32
	var kW, EY, kX, EZ, kY, kZ, E0, E1, E2, k0, E3, k1, E4, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, k2, fU, E5, k3, E6, E7, k4, fV, fW, cu int32
	var k5, E8, E9, k6, Fa, k7, Fb, k8, k9, H, I, J, K, L, N, O int32
	var G, P, la, Fc, Fd, Fe, cv, cb, Ff, be, lb, lc, Fg, dF, Fh, Fi int32
	var Fj, Fk, Fl, Fm, ld, le, lf, fX, dG, Fn, Fo, Fp, cw, dH, lg, Fq int32
	var lh, Fr, fY, li, lj, Fs, Ft, lk, Fu, Fv, Fw, Fx, Fy, Fz, FA, ll int32
	var FB, FC, FD, dI, FE, cx, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO int32
	var lm, ln, lo, fZ, dJ, FP, FQ, FR, cy, dK, FS, lp, FT, f0, lq, lr int32
	var FU, FV, ls, FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6, F7, cz int32
	var cc, F8, bf, lt, lu, F9, dL, Ga, cA, cd, Gb, bg, lv, lw, Gc, dM int32
	var Gd, Ge, Gf, lx, ly, lz, f1, dN, Gg, Gh, Gi, cB, dO, lA, Gj, lB int32
	var Gk, f2, lC, lD, Gl, Gm, lE, Gn, Go, Gp, Gq, Gr, Gs, lF, U, V int32
	var W, X, Y, T, Z, S, aa, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, lG, lH, f3, dP, GF, GG, GH, GI, dQ, GJ, GK, dR, lI int32
	var lJ, lK, bh, GL, GM, lL, GN, GO, bi, GP, cC, f4, lM, f5, GQ, GR int32
	var GS, f6, f7, f8, GT, GU, lN, lO, GV, GW, GX, lP, lQ, f9, dS, GY int32
	var GZ, G1, G2, bE, lR, G3, dT, lS, lT, ga, G4, G5, G6, G7, G8, lU int32
	var lV, lW, gb, G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl int32
	var Hm, Hn, Ho, lX, lY, lZ, gc, dU, Hp, Hq, Hr, cD, dV, l4, Hs, l5 int32
	var Ht, gd, l6, l7, Hu, Hv, l8, Hw, Hx, Hy, z, x, A, D, E, y int32
	var w, F, l9, Hz, HA, HB, ma, HC, mb, HD, HE, HF, HG, bj, mc, md int32
	var HH, dW, HI, HJ, HK, HL, HM, HN, me, mf, mg, ge, dX, HO, HP, HQ int32
	var cE, dY, HR, mh, HS, gf, mi, mj, HT, HU, mk, HV, HW, HX, HY, HZ int32
	var gg, H0, H1, ai, ml, gh, H2, H3, H4, mm, mn, mo, gi, H5, gj, gk int32
	var H6, H7, H8, H9, Ia, Ib, cF, Ic, bk, mp, mq, Id, dZ, Ie, bl, mr int32
	var ms, If, d0, Ig, mt, Ih, Ii, aj, mu, gl, Ij, Ik, Il, mv, mw, mx int32
	var gm, Im, gn, gp, In, Io, cG, Ip, my, mz, gq, Iq, mA, mB, Ir, Is int32
	var gr, gs, gt, mC, mD, mE, mF, gu, d1, It, Iu, bm, mG, mH, Iv, d2 int32
	var Iw, Ix, Iy, d3, mI, mJ, gv, d4, Iz, IA, IB, d5, gw, mK, mL, gx int32
	var d6, IC, ID, IE, ce, d7, IF, mM, IG, gy, mN, mO, IH, II, mP, IJ int32
	var mQ, IK, gz, mR, mS, IL, mT, IM, IN, IO, IP, IQ, IR, IS, IT, IU int32
	var IV, IW, IX, IY, IZ, mU, I0, I1, I2, d8, I3, cH, I4, I5, I6, mV int32
	var I7, mW, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, an, au, Jk, d9, mX, mY, gA, ea int32
	var Jl, Jm, Jn, eb, gB, mZ, m0, gC, ec, Jo, Jp, Jq, cf, ed, m1, Jr int32
	var m2, Js, gD, m3, m4, Jt, Ju, m5, m6, Jv, m7, Jw, gE, m8, m9, Jx int32
	var na, Jy, Jz, JA, JB, nb, nc, gF, nd, ne, JC, gG, JD, JE, JF, JG int32
	var JH, JI, JJ, JK, JL, JM, JN, JO, JP int32
	var t, r, JQ, JR, nf, JS, JT, ng, JU, JV, nh, bF, ni, nj, JW, JX int64
	var JY, JZ, J0, nk, J1, J2, ee, nl, J3, J4, J5, J6, nm, J7, J8, J9 int64
	var Ka, nn, Kb, Kc, Kd, Ke, ef, no, Kf, Kg, Kh, np, Ki, Kj, gH, nq int64
	var bn, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, nr, Kt, Ku, ns, nt, nu int64
	var nv, nw, Kv, Kw, nx, ny, Kx, Ky, nz, nA, Kz, KA, KB, KC, KD, KE int64
	var KF, KG, KH, KI, KJ, KK, KL, KM, nB, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, KN, KO, KP, KQ, nK, nL, KR, KS, nM, nN, KT, KU, KV, KW, KX int64
	var KY, KZ, K0, K1, K2, K3, K4, nO, K5, K6, gI, K7, K8, K9, gJ, La int64
	var Lb, nP, Lc, Ld, gK, nQ, nR, gL, gM, Le, Lf, Lg, Lh, Li, Lj, nS int64
	var nT, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly int64
	var Lz, gN, LA, LB, LC, gO, LD, LE, LF, LG, gP, LH, LI, LJ, gQ, gR int64
	var nU, LK, LL, LM, LN, LO, LP, nV, nW, nX, nY, nZ, eg, n0, n1, LQ int64
	var LR, LS, LT, LU, n2, n3, LV, LW, LX, LY, LZ, L0, L5, L6, Ma, Mb int64
	var Mc, Md, Me, Mf, n4, n5, gS, Mg, Mh, Mi, gT, Mj, n6, bo, Mk, Ml int64
	var Mm, Mn, Mo, Mp, Mq, Mr, Ms, n7, Mt, Mu, n8, Mv, Mw, Mx, n9, bG int64
	var oa, ob, My, Mz, MA, MB, MC, oc, MD, ME, MF, MG, od, oe, MH, MI int64
	var MJ, MK, ML, MM, MN, MO, MP, MQ, of, og, MR, MS, MT, MU, MV, MW int64
	var MX, MY, oh, oi, oj, MZ, ok, M0, M1, M2, M3, M4, M5, M6, M7, M8 int64
	var M9, Na, ol, om, Nb, Nc, Nd, Ne, Nf, Ng, on, oo, op, Nh, Ni, gU int64
	var oq, or, gV, gW, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu int64
	var Nv, Nw, os, Nx, Ny, Nz, NA, NB, NC, ot, ou, ov, ow, ox, ND, oy int64
	var oz, NE, NF, NG, NH, NI, NJ, oA, oB, NK, NL, oC, NM, oD, oE, NN int64
	var NO, NP, NQ, NR, NS, oF, oG, NT, NU, NV, NW, NX, NY, oH, oI, oJ int64
	var oK, oL, oM, oN, eh, oO, NZ, N0, oP, oQ, oR, oS, oT, ei, oU, bp int64
	var oV, oW, oX, N1, oY, oZ, ao, N2, N3, N4, N5, gX, gY, N6, N7, o0 int64
	var o1, ej, N8, N9, Oa, Ob, gZ, Oc, Od, Oe, g0, o2, o3, Of, Og, Oh int64
	var Oi, Oj, Ok, Ol, Om, o4, o5, o6, o7, o8, o9, pa, pb, ek, pc, bq int64
	var pd, pe, pf, On, pg, ph, ap, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, pi int64
	var pj, Ow, Ox, g1, g2, g3, pk, Oy, Oz, pl, pm, pn, br, OA, OB, OC int64
	var OD, po, pp, OE, OF, OG, OH, OI, OJ, pq, pr, OK, OL, ps, pt, OM int64
	var ON, OO, OP, OQ, OR, pu, OS, OT, OU, g4, g5, pv, el, p, pw, px int64
	var OV, OW, OX, OY, OZ, O0, O1, O2, O3, bH, O4, O5, O6, O7, O8, O9 int64
	var Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, py, pz, Pk, pA, Pl, Pm int64
	var Pn, pB, Po, Pp, Pq, bI, pC, pD, Pr, Ps, Pt, Pu, pE, pF, Pv, Pw int64
	var Px, Py, pG, pH, Pz, pI, PA, PB, PC, pJ, PD, PE, PF, PG, PH, PI int64
	var pK, PJ, pL, pM, PK, PL, pN, PM, PN, PO, PP, PQ, PR, PS, pO, bJ int64
	var pP, pQ, PT, pR, PU, PV, PW, pS, pT, PX, PY, pU, PZ, P0, P1, P2 int64
	var P3, pV, bK, pW, pX, P4, pY, P5, P6, P7, P8, P9, pZ, p0, Qa, Qb int64
	var Qc, Qd, p1, p2, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, p3, Qm, Qn, Qo int64
	var Qp, Qq, p4, p5, Qr, Qs, Qt, Qu, p6, p7, Qv, Qw, Qx, Qy, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, em, qg, Qz, QA, qh, qi, qj, qk, ql, en int64
	var qm, QB, QC, qn, qo, qp, qq, qr, eo, qs, bs, qt, qu, qv, QD, qw int64
	var qx, aq, QE, QF, qy, bL, qz, qA, QG, qB, QH, QI, QJ, qC, qD, qE int64
	var bM, qF, qG, QK, qH, QL, QM, QN, QO, QP, qI, qJ, QQ, QR, qK, qL int64
	var qM, qN, QS, QT, QU, QV, qO, QW, QX, QY, qP, QZ, Q0, Q1, Q2, Q3 int64
	var bt, Q4, Q5, Q6, Q7, g6, Q8, Q9, Ra, g7, qQ, qR, qS, qT, qU, qV int64
	var qW, qX, ep, qY, qZ, q0, q1, q2, q3, q4, q5, eq, q6, Rb, Rc, q7 int64
	var q8, q9, ra, rb, er, rc, bu, rd, re, rf, Rd, rg, rh, ar, Re, Rf int64
	var ri, bN, rj, rk, Rg, rl, Rh, Ri, Rj, rm, rn, ro, bO, rp, rq, Rk int64
	var rr, Rl, Rm, Rn, rs, rt, ru, bP, rv, rw, Ro, rx, Rp, Rq, Rr, ry int64
	var rz, rA, bQ, rB, rC, Rs, rD, Rt, Ru, Rv, Rw, Rx, rE, rF, Ry, Rz int64
	var RA, RB, rG, rH, RC, RD, RE, RF, RG, RH, rI, rJ, RI, RJ, rK, rL int64
	var rM, rN, RK, RL, rO, rP, rQ, rR, RM, RN, RO, RP, rS, rT, RQ, RR int64
	var rU, rV, rW, rX, RS, RT, rY, rZ, r0, r1, RU, RV, RW, RX, r2, r3 int64
	var RY, RZ, r4, R0, R1, R2, R3, R4, r5, bR, r6, r7, R5, r8, R6, R7 int64
	var R8, R9, Sa, r9, sa, Sb, Sc, Sd, Se, sb, sc, Sf, Sg, Sh, Si, sd int64
	var bS, se, sf, Sj, sg, Sk, Sl, Sm, Sn, So, sh, si, Sp, Sq, Sr, Ss int64
	var sj, sk, St, Su, Sv, Sw, Sx, Sy, Sz, SA, sl, bT, sm, sn, SB, so int64
	var SC, SD, SE, SF, SG, sp, sq, SH, SI, SJ, SK, sr, ss, SL, SM, SN int64
	var SO, st, su, SP, SQ, sv, SR, SS, ST, SU, SV, sw, bU, sx, sy, SW int64
	var sz, SX, SY, SZ, S0, S1, sA, sB, S2, S3, S4, S5, sC, sD, S6, S7 int64
	var S8, S9, sE, bV, sF, sG, Ta, sH, Tb, Tc, Td, Te, Tf, sI, sJ, Tg int64
	var Th, Ti, Tj, sK, sL, Tk, Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, sM int64
	var sN, Tu, Tv, sO, sP, Tw, Tx, sQ, sR, Ty, Tz, sS, sT, TA, TB, sU int64
	var sV, TC, TD, sW, sX, TE, TF, sY, sZ, TG, TH, s0, s1, s2, s3, s4 int64
	var cg, TI, TJ, TK, TL, s5, s6, TM, TN, s7, s8, s9, TO, ta, TP, TQ int64
	var TR, TS, TT, TU, tb, tc, TV, td, TW, TX, TY, TZ, T0, te, tf, T1 int64
	var T2, T3, T4, T5, T6, T7, T8, tg, th, T9, Ua, Ub, Uc, Ud, Ue, Uf int64
	var Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv int64
	var Uw, Ux, Uy, Uz, UA, UB, UC, UD, UE, UF, UG, ti, tj, UH, UI, UJ int64
	var UK, UL, UM, UN, UO, UP, UQ, tk, tl, UR, US, UT, UU, UV, UW, UX int64
	var UY, UZ, U0, U1, U2, tm, tn, U3, to, U4, U5, U6, U7, U8, U9, Va int64
	var Vb, Vc, tp, tq, Vd, Ve, tr, ts, tt, tu, Vf, Vg, Vh, Vi, Vj, Vk int64
	var Vl, Vm, tv, tw, Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, tx, ty, Vv, tz int64
	var Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, tA, bv, VF, VG, VH, VI, VJ int64
	var VK, VL, VM, VN, VO, VP, VQ, VR, VS, es, Q, tB, tC, VT, VU, VV int64
	var VW, VX, VY, VZ, V0, V1, V2, V3, V4, tD, tE, tF, tG, g8, tH, tI int64
	var V5, V6, V7, V8, V9, Wa, Wb, tJ, tK, tL, Wc, Wd, We, Wf, Wg, tM int64
	var Wh, Wi, Wj, Wk, Wl, tN, tO, tP, tQ, tR, tS, tT, et, tU, tV, tW int64
	var tX, bw, Wm, tY, tZ, as, Wn, Wo, Wp, Wq, t0, t1, Wr, Ws, Wt, Wu int64
	var Wv, Ww, g9, Wx, Wy, Wz, ha, WA, WB, WC, WD, t2, t3, WE, WF, t4 int64
	var t5, t6, t7, WG, WH, WI, WJ, t8, t9, WK, WL, WM, WN, WO, WP, WQ int64
	var WR, ua, WS, WT, WU, WV, WW, WX, ub, WY, WZ, W0, W1, W2, W3, uc int64
	var W4, W5, W6, ud, ue, uf, ug, uh, eu, ui, uj, W7, W8, W9, Xa, Xb int64
	var uk, ul, um, un, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl, hb, hc int64
	var uo, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz, XA int64
	var up, uq, hd, ur, us, XB, XC, XD, XE, XF, XG, XH, ut, uu, he, uv int64
	var uw, XI, XJ, XK, XL, XM, ux, uy, XN, XO, XP, XQ, XR, XS, XT, XU int64
	var XV, XW, uz, uA, uB, uC, uD, ev, uE, uF, XX, XY, XZ, X0, X1, uG int64
	var uH, hf, hg, X2, X3, X4, X5, X6, X7, ab, X8, X9, Ya, Yb, Yc, Yd int64
	var Ye, Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt int64
	var Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, YF, YG, YH, YI, YJ int64
	var YK, YL, YM, YN, YO, YP, YQ, YR, YS, YT, uI, uJ, YU, uK, YV, YW int64
	var YX, YY, YZ, Y0, Y1, uL, uM, uN, bW, uO, uP, Y2, uQ, Y3, Y4, Y5 int64
	var uR, uS, uT, uU, uV, bX, uW, uX, Y6, uY, Y7, Y8, Y9, uZ, u0, Za int64
	var Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, Zq int64
	var Zr, Zs, Zt, u1, u2, u3, u4, u5, u6, Zu, Zv, Zw, Zx, Zy, Zz, ZA int64
	var ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, u7 int64
	var u8, ZQ, ZR, ZS, ZT, ZU, ZV, u9, va, vb, vc, vd, ew, ve, vf, ZW int64
	var ZX, ZY, ZZ, Z0, vg, vh, Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, B, vi int64
	var bx, Z9, aaa, aab, aac, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam, aan int64
	var aao, vj, vk, vl, vm, hh, vn, vo, aap, aaq, aar, aas, aat, aau, aav, vp int64
	var vq, vr, aaw, aax, aay, aaz, aaA, vs, aaB, aaC, aaD, aaE, aaF, vt, vu, vv int64
	var vw, vx, vy, vz, ex, vA, vB, vC, vD, by, aaG, vE, vF, at, aaH, aaI int64
	var aaJ, vG, aaK, aaL, vH, bY, vI, vJ, aaM, aaN, aaO, aaP, aaQ, vK, vL, vM int64
	var aaR, aaS, vN, aaT, aaU, aaV, aaW, aaX, vO, aaY, aaZ, aa0, vP, aa1, aa2, aa3 int64
	var aa4, aa5, aa6, aa7, aa8, aa9, aba, abb, vQ, bZ, vR, vS, abc, abd, abe, abf int64
	var abg, vT, abh, abi, abj, abk, abl, abm, vU, vV, vW, abn, abo, vX, vY, abp int64
	var abq, vZ, abr, abs, abt, abu, abv, abw, abx, aby, abz, abA, abB, abC, abD, v0 int64
	var v1, v2, v3, v4, ey, v5, v6, v7, v8, v9, wa, wb, wc, ez, wd, we int64
	var wf, eA, abE, abF, abG, abH, abI, abJ, abK, abL, abM, abN, wg, wh, wi, wj int64
	var abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ, hi, hj, wk, ab0 int64
	var ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc, acd, ace, wl, wm int64
	var acf, acg, ach, aci, wn, wo, acj, ack, hk, acl, acm, acn, hl, aco, acp, acq int64
	var acr, hm, hn, acs, act, acu, acv, acw, acx, wp, bz, acy, acz, acA, acB, acC int64
	var acD, acE, acF, acG, acH, acI, acJ, acK, acL, acM, ho, hp, wq, acN, acO, acP int64
	var acQ, acR, acS, acT, acU, acV, acW, acX, acY, acZ, ac0, ac1, ac2, ac3, ac4, ac5 int64
	var aF, ac6, ac7, wr, ws, wt, wu, wv, eB, ww, wx, wy, wz, wA, wB, wC int64
	var wD, eC, wE, wF, wG, eD, ac8, ac9, ada, adb, adc, add, wH, wI, wJ, wK int64
	var wL, wM, ade, adf, adg, adh, adi, adj, wN int64
	var af, wO, wP, adk, adl, adm, wQ, l, hq, wR, hr, wS, hs, wT, adn, wU float64
	var wV, wW, wX, ht, wY, wZ, w0, w1, w2, w3, w4, w5, hu, w6, w7, w8 float64
	var w9, hv, xa, xb, xc, xd, hw, xe, xf, xg, xh, hx, xi, aI, xj, xk float64
	var xl, xm, hy, ado, adp, adq, xn, hz, adr, ads, adt, adu, adv, xo, xp, xq float64
	var xr, hA, adw, adx, ady, aJ, aK, xs, xt, xu, xv, hB, aL, adz, adA, hC float64
	var xw, adB, adC, xx, b0, adD, adE, adF, xy, adG, xz, adH, xA, adI, adJ, adK float64
	var adL, adM, adN, adO, adP, adQ, adR, adS, adT, adU, adV, aM, aN, aO, adW, adX float64
	var adY, adZ, ad0, ad1, xB, xC, xD, xE, hD, aP, aQ, aR, ad2, ad3, ad4, ad5 float64
	var ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, aej, aek, ael float64
	var aem, aen, aeo, aep, aeq, aer, xF, eE, R, aes, aet, aeu, aev, aew, aex, aS float64
	var xG, xH, xI, xJ, hE, aey, aT, aez, aeA, aeB, aeC, aeD, aeE, aeF, aeG, aeH float64
	var aU, ac, aeI, aeJ, aeK, aeL, aV, C, xK, aeM, aeN, aeO, aeP, aeQ, aeR, aW float64
	var aeS, aeT, aeU, hF, aeV, aeW, aeX, aeY, aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6 float64
	var xL, hG, ae7, ae8, ae9, afa, afb, aX, aY, afc, xM, xN, xO, xP, hH, afd float64
	var aG, aZ, a0, afe float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AI, AU, Bg, Eq, Er, ET, EV, EW, E5, E7, E8, Fx, F0, Gq, HY, Jf
	am = 0
	xQ = m.G0
	b = xQ - 18784
	m.G0 = b
	j = b + 16520
	hI = -1
	f = am
	g = am
	h = am
	n = am
	c = am
	d = am
	e = am
	s = am
	t = 0
	u = am
	ad = am
	ae = am
	af = float64(0)
	bA = am
	cI = am
cq:
	switch hI + -1 {
	case 0:
		z = c
		x = d
		A = e
		D = s
		B = t
		E = u
		y = ad
		w = ae
		C = af
		F = bA
		l9 = cI
		goto aZ
	case 1:
		dw = f
		dx = g
		dy = h
		dz = n
		dA = s
		es = t
		dB = u
		dC = ad
		dD = ae
		eE = af
		dE = bA
		k2 = cI
		goto a0
	case 2:
		H = f
		I = g
		J = h
		K = n
		L = s
		Q = t
		N = u
		O = ad
		G = ae
		R = af
		P = bA
		la = cI
		goto a1
	default:
	}
	if 33030144 <= uint32(b+16544) {
		goto a2
	}
	xR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(xR-(b+16544)) < 131073 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bA
	Fn474(m, b+16544)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
a2:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bA
	JQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = JR
	Fn2110(m, b+15560, b+9152, 101248, 1150056)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nf
	wO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bA
	JS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = JT
	Fn2110(m, b+15544, b+9136, 101336, 1150128)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ng
	wP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wP
	b1 = base.I32_wrap_i64(nf)
	if b1 != 7 {
		goto cr
	}
	if base.I32_trunc_sat_f64_u(wO) == 0 {
		goto d
	}
cr:
	if b1 != 33 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = JV
	xV = 0
	xW = m.G0
	ag = xW - 48
	m.G0 = ag
	hJ = *(*int32)(unsafe.Add(a, _consts[146]))
	adk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	eF = hJ + base.I32_trunc_sat_f64_u(adk)
	xX = *(*int32)(unsafe.Add(a, uint32(eF)))
	if xX == xV {
		goto ct
	}
	xY = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if xY != 0 {
		goto cu
	}
ct:
	nh = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = nh
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = nh
j:
	nj = *(*int64)(unsafe.Add(a, uint32(ag)+40))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = nj
	JW = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = JW
	hK = base.I32_wrap_i64(nj)
	if hK == 33 {
		goto cv
	}
	if hK != 6 {
		goto cw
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = J0
	hL = 7664
	hM = 6
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if nk&-129 == 67 {
		goto cx
	}
	ch = 0
k:
	wQ = base.F64_convert_i32_s(ch)
cy:
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = J1
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = J2
	Fn2110(m, b+15512, b+8736, 73488, 1150200)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ee
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nl
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ee
	i = *(*int32)(unsafe.Add(a, _consts[146]))
	k = i + l1
	hq = *(*float64)(unsafe.Add(a, uint32(k)+2952))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.I64_extend_i32_u(cJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hq
	wR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if ee != 1 {
		goto cA
	}
	if cJ != 1 {
		goto l
	}
	if base.F64_eq(wR, hq) != 0 {
		goto L
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	hr = *(*float64)(unsafe.Add(a, uint32(k)+2040))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2048)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.I64_extend_i32_u(cK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hr
	wS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if nm != 1 {
		goto cB
	}
	if cK != 1 {
		goto m
	}
	if base.F64_eq(wS, hr) != 0 {
		goto M
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	hs = *(*float64)(unsafe.Add(a, uint32(k)+2136))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = base.I64_extend_i32_u(cL)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hs
	wT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if nn != 1 {
		goto cC
	}
	if cL != 1 {
		goto n
	}
	if base.F64_eq(wT, hs) != 0 {
		goto N
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ef
	no = int64(*(*uint8)(unsafe.Add(a, uint32(k)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = no
	adn = *(*float64)(unsafe.Add(a, uint32(k)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = adn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = no
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Kf
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ef
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Kh
	Fn1300(m, b+10264, b+1536, b+1520, b+1504)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if 1 < uint64(np+-1) {
		goto cD
	}
	wU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	wV = float64(0)
	if base.F64_gt(wU, wV)|base.F64_lt(wU, wV) == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = K6
	Fn315(m, b+10184, l1, b+1360)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gI
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = K7
	if 1 < uint64(gI+-1) {
		goto cE
	}
	w2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	w3 = float64(0)
	if base.F64_gt(w2, w3)|base.F64_lt(w2, w3) == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Mu
	Fn2110(m, b+9912, b+768, 31320, 1215864)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = n8
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Mv
	h8 = base.I32_wrap_i64(n8)
	if h8 != 33 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Mx
	zm = 0
	zn = m.G0
	ah = zn - 48
	m.G0 = ah
	h9 = *(*int32)(unsafe.Add(a, _consts[146]))
	ado = *(*float64)(unsafe.Add(a, uint32(b+752)))
	eS = h9 + base.I32_trunc_sat_f64_u(ado)
	zo = *(*int32)(unsafe.Add(a, uint32(eS)))
	if zo == zm {
		goto cG
	}
	zp = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if zp != 0 {
		goto cH
	}
cG:
	n9 = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = n9
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = n9
o:
	ob = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = ob
	My = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = My
	ia = base.I32_wrap_i64(ob)
	if ia == 33 {
		goto cI
	}
	if ia != 6 {
		goto cJ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = MC
	ib = b + 736
	ic = 7648
	id = 8
	oc = *(*int64)(unsafe.Add(a, uint32(ib)+8))
	if oc&-129 == 67 {
		goto cK
	}
	ck = 0
p:
	hz = base.F64_convert_i32_s(ck)
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hz
	if base.F64_eq(hz, float64(0)) != 0 {
		goto cM
	}
	zu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zu != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 18784
	return
cO:
	wN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wN
	*(*int64)(unsafe.Add(a, uint32(l0))) = wN
	goto c
g:
	goto cO
a:
	JB = int32(m.ExcTag)
	adi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if JB == 0 {
		goto cP
	}
	m.ExcPending = 1
cQ:
	return
q:
	Jk = *(*int32)(unsafe.Add(a, uint32(au)))
	if Jk != 72 {
		goto cR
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
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	mX = 72
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[172]))))
	gA = d9 * 12
	ea = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[173])))
	Jl = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[174])))
	if uint32(Jl) <= uint32(ea) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[173]))) = ea + mY
	Jm = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Jm+int32(uint32(ea)>>4)))) = uint8(mX)
	eb = ea
cT:
	gB = an + eb
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = eb + 16
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = 2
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
	mZ = 72
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[172]))))
	gC = d9 * 12
	ec = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[173])))
	Jo = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[174])))
	if uint32(Jo) <= uint32(ec) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[173]))) = ec + m0
	Jp = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Jp+int32(uint32(ec)>>4)))) = uint8(mZ)
	cf = ec
cV:
	ed = an + cf
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = cf + 16
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = 2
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
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ac7
	m1 = b + 2496
	aZ = *(*float64)(unsafe.Add(a, uint32(m1)))
	wr = *(*int64)(unsafe.Add(a, uint32(m1)+8))
	ws = wr + -1
	if 3 < uint64(ws) {
		goto O
	}
	switch base.I32_wrap_i64(ws) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto cW
	}
	wt = base.I64_reinterpret_f64(aZ)
	if 18444492273895866367 < uint64(wt) {
		goto cX
	}
	wu = wt
cY:
	eB = wu
a8:
	Jt = 0
	Ju = *(*int32)(unsafe.Add(a, _consts[146]))
	m5 = Ju + cf
	*(*int32)(unsafe.Add(a, uint32(m5))) = 1
	if eB == 0 {
		goto cZ
	}
	ww = eB
c0:
	*(*int64)(unsafe.Add(a, uint32(m5+Jt)+16)) = ww
	wx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = wx
	wy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = wy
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
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = wy
	m6 = b + 2480
	a0 = *(*float64)(unsafe.Add(a, uint32(m6)))
	wz = *(*int64)(unsafe.Add(a, uint32(m6)+8))
	wA = wz + -1
	if 3 < uint64(wA) {
		goto P
	}
	switch base.I32_wrap_i64(wA) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto c1
	}
	wB = base.I64_reinterpret_f64(a0)
	if 18444492273895866367 < uint64(wB) {
		goto c2
	}
	wC = wB
c3:
	eC = wC
a9:
	Jx = *(*int32)(unsafe.Add(a, _consts[146]))
	na = Jx + cf
	*(*int32)(unsafe.Add(a, uint32(na))) = 2
	if eC == 0 {
		goto c4
	}
	wE = eC
c5:
	*(*int64)(unsafe.Add(a, uint32(na+8)+16)) = wE
	*(*int32)(unsafe.Add(a, uint32(ed))) = 2
	wF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = wF
	wG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = wG
	eD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = eD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_convert_i32_u(eb)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(cf)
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
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = adb
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = wF
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = adc
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eD
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = add
	Fn590(m, b+10680, b+2464, b+2448, b+2432, b+2416, b+2400)
	a = m.M
	Jy = m.ExcPending
	if Jy != 0 {
		goto a
	}
	goto g
aZ:
	if l9 != 0 {
		goto c6
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if Hz == 6 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[184]))
	ma = Fn1981(m, HA, 6)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, _consts[146]))
	mb = ma + HC
	*(*int32)(unsafe.Add(a, uint32(mb)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mb))) = HB + 287
	xK = base.F64_convert_i32_u(ma)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = xK
	vi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = vi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = vi
c7:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = bx
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = aaa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = bx
	aab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = aab
	aac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = aaf
	aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = aah
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = aai
	aaj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = aal
	aam = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = aam
	Fn324(m, b+14456, b+6816, l1, b+6800, b+6784, b+6768, b+6752, b+6736, b+6720, b+6704, b+6688)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aan = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = aan
	aao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = aao
	Fn2110(m, b+14440, b+6672, 101184, 1198584)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = vk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = vk
	Fn2110(m, b+14424, b+6656, 88688, 1198656)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vm
	hh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hh
	vn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = vn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = vm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = vl
	HG = m.G0
	bj = HG - 32
	m.G0 = bj
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if vo != hh {
		goto c8
	}
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	aeM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	aeN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	dW = base.B2i32(aap == 1) & base.F64_eq(aeM, aeN)
Q:
	m.G0 = bj + 32
	if dW == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aau = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = aav
	Fn2110(m, b+14392, b+6608, 101184, 1198728)
	a = m.M
	HI = m.ExcPending
	if HI != 0 {
		goto a
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = vq
	Fn2110(m, b+14376, b+6592, 101504, 1198800)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vr
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aaw
	if base.I32_wrap_i64(vr) != 72 {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
	aeQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	HK = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(aeQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(HK)
da:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 0
	vs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = vs
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if aaB != vs {
		goto db
	}
	aeR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.F64_gt(aeR, float64(0)) != 0 {
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = acM
	Fn2110(m, b+14184, b+6368, 101184, 1198872)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = hp
	Fn2110(m, b+14168, b+6352, 88688, 1198944)
	a = m.M
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = wq
	acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = acN
	if base.I32_wrap_i64(wq) != 1 {
		goto dc
	}
	acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = acP
dd:
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = acT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	afd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(afd, float64(-1))
	Jc = *(*int32)(unsafe.Add(a, uint32(x)))
	if Jc != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	Fn2001(m, 42, 72808)
	a = m.M
	Jd = m.ExcPending
	if Jd != 0 {
		goto a
	}
	goto b
R:
	Gt = *(*int32)(unsafe.Add(a, uint32(W)))
	if Gt != 0 {
		goto df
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
	Fn2001(m, 42, 72808)
	a = m.M
	Gu = m.ExcPending
	if Gu != 0 {
		goto a
	}
	goto b
bc:
	*(*int32)(unsafe.Add(a, _consts[243])) = lF + -1
	U = H
	V = I
	W = J
	X = K
	Y = L
	ab = Q
	T = N
	Z = O
	S = G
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Xl
	Fn2110(m, b+11576, b+3744, 101184, 1202616)
	a = m.M
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = hb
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = hc
	Fn2110(m, b+11560, b+3728, 88688, 1202688)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uo
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Xm
	if base.I32_wrap_i64(uo) != 1 {
		goto dg
	}
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Xn
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = Xo
dh:
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Xs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	aez = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(aez, float64(-1))
	F4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if F4 != 0 {
		goto di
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Fn2001(m, 42, 72808)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	goto b
dj:
	F0 = 0
	*(*int32)(unsafe.Add(a, _consts[243])) = fU + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 1
	Xi = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Xi
	Xj = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = Xj
	U = dw
	V = dx
	W = dy
	X = dz
	Y = dA
	ab = es
	T = dB
	Z = dC
	S = dD
	ac = eE
	aa = dE
	goto R
a1:
	if la != 0 {
		goto dk
	}
	tB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = tB
	tC = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = tC
	VT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = VW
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	VX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = V0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = VZ
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = V2
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = tC
	Fn284(m, b+11848, l1, b+4112, b+4096, b+4080, b+4064)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	V3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = V4
	Fn2110(m, b+11832, b+4048, 101184, 1202328)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = tE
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = tE
	Fn2110(m, b+11816, b+4032, 88688, 1202400)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = tG
	g8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = g8
	tH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = tH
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = tF
	cv = b + 4016
	cb = b + 4000
	Ff = m.G0
	be = Ff - 32
	m.G0 = be
	tI = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	if tI != g8 {
		goto dl
	}
	V5 = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	aes = *(*float64)(unsafe.Add(a, uint32(cv)))
	aet = *(*float64)(unsafe.Add(a, uint32(cb)))
	dF = base.B2i32(V5 == 1) & base.F64_eq(aes, aet)
T:
	m.G0 = be + 32
	if dF == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Wb
	Fn2110(m, b+11784, b+3984, 101184, 1202472)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = tK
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = tK
	Fn2110(m, b+11768, b+3968, 101504, 1202544)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = tL
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Wc
	if base.I32_wrap_i64(tL) != 72 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
	aew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	Fj = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(aew))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(Fj)
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 0
	tM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = tM
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if Wh != tM {
		goto do
	}
	aex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.F64_gt(aex, float64(0)) != 0 {
		goto bd
	}
	goto S
a0:
	fU = *(*int32)(unsafe.Add(a, _consts[243]))
	if k2 != 0 {
		goto dj
	}
	E5 = 0
	k3 = fU + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = k3
	E6 = *(*int32)(unsafe.Add(a, _consts[270]))
	if fU < E6 {
		k7 = k3
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dE
	E7 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[243]))
	fV = *(*int32)(unsafe.Add(a, _consts[270]))
	if k4 <= fV {
		k5 = fV
		goto dp
	}
	fW = fV
dq:
	if fW != 0 {
		goto dr
	}
	cu = 8
ds:
	if cu < k4 {
		fW = cu
		goto dq
	}
	*(*int32)(unsafe.Add(a, _consts[270])) = cu
	k5 = cu
dp:
	E8 = 0
	E9 = *(*int32)(unsafe.Add(a, _consts[271]))
	k6 = Fn470(m, E9, k5*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[271])) = k6
	if k6 != 0 {
		goto dt
	}
	Fn1128(m)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = Or
	Fn2110(m, b+16464, b+8688, 73696, 1150272)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ot
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Ov
	Fn2110(m, b+15496, b+8672, 73544, 1150344)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = Ox
	Fn2110(m, b+15480, b+8656, 72792, 1150416)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = g2
	Fn2110(m, b+15464, b+8640, 73688, 1150488)
	a = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = g3
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g3
	if base.I32_wrap_i64(g3) != 0 {
		goto bf
	}
	adz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(adz) != 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
bf:
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Oz
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))))
	if pl == 6 {
		pn = pl
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	At = 0
	Au = *(*int32)(unsafe.Add(a, _consts[184]))
	iF = Fn1981(m, At, 6)
	a = m.M
	Av = *(*int32)(unsafe.Add(a, _consts[146]))
	iG = iF + Av
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(iG))) = Au + 189
	pm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(iF)
	pn = pm
du:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = OB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = br
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = OD
	Fn201(m, b+16352, b+8624, l1, b+8608, b+8592, b+8576)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if po == 0 {
		goto h
	}
	if po != 7 {
		goto dv
	}
	adA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(adA) == 0 {
		goto h
	}
dv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	hC = *(*float64)(unsafe.Add(a, uint32(k)+3144))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = base.I64_extend_i32_u(c3)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = hC
	xw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if pp != 1 {
		goto dw
	}
	iH = b + 16400
	if c3 != 1 {
		a2 = iH
		goto e
	}
	if base.F64_eq(xw, hC) != 0 {
		goto h
	}
	a2 = iH
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	pq = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ay = 3
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(iJ<<1)+uint32(_consts[172]))))
	e8 = iJ * 12
	c4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[173])))
	Az = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[174])))
	if uint32(Az) <= uint32(c4) {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[173]))) = c4 + iK
	AA = *(*int32)(unsafe.Add(a, _consts[175]))
	AB = 72
	*(*uint8)(unsafe.Add(a, uint32(AA+int32(uint32(c4)>>4)))) = uint8(AB)
	o = c4
dy:
	iL = 0
	AD = *(*int32)(unsafe.Add(a, _consts[146]))
	c5 = AD + o
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = iL
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = Ay
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(c5))) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = OL
	Fn2110(m, b+15416, b+8528, 101296, 1151640)
	a = m.M
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = pt
	Fn2077(m, o, 0, b+8512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = ON
	Fn2077(m, o, 1, b+8496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = OP
	Fn2077(m, o, 2, b+8480)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = OR
	Fn2110(m, b+15400, b+8464, 101184, 1151712)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pu
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = OS
	if base.I32_wrap_i64(pu) != 7 {
		goto dz
	}
	adB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(adB) == 0 {
		goto dA
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = OU
	Fn2110(m, b+15384, b+8448, 101184, 1151784)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = g5
	Fn2110(m, b+15368, b+8432, 101504, 1151856)
	a = m.M
	AH = m.ExcPending
	if AH != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pv
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = el
	p = el & 4294967295
	adC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	iM = base.I32_trunc_sat_f64_u(adC)
	c6 = i + iM
	xx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iN = base.I32_wrap_i64(pw)
	iO = -129
	iP = 67
	c7 = base.I32_wrap_i64(el)
	aH = s
	b0 = float64(0)
dB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b0
	px = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = px
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = OV
	AI = base.B2i32(c7 != 72)
	if c7 != 72 {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	AJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(AJ)
dD:
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if OY != 1 {
		goto bg
	}
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if OZ != 1 {
		goto bg
	}
	adD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	adE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if base.F64_lt(adD, adE) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	ix = 72
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(iy<<1)+uint32(_consts[172]))))
	e6 = iy * 12
	c1 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[173])))
	Af = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[174])))
	if uint32(Af) <= uint32(c1) {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[173]))) = c1 + iz
	Ag = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Ag+int32(uint32(c1)>>4)))) = uint8(ix)
	cn = c1
dF:
	c2 = i + cn
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = cn + 16
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = 2
	o5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = o5
	o6 = 4643228808005025792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = o6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = o6
	iA = b + 1920
	aL = *(*float64)(unsafe.Add(a, uint32(iA)))
	o7 = *(*int64)(unsafe.Add(a, uint32(iA)+8))
	o8 = o7 + -1
	if 3 < uint64(o8) {
		goto U
	}
	switch base.I32_wrap_i64(o8) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto dG
	}
	o9 = base.I64_reinterpret_f64(aL)
	if 18444492273895866367 < uint64(o9) {
		goto dH
	}
	pa = o9
dI:
	ek = pa
bi:
	Ak = 0
	Al = *(*int32)(unsafe.Add(a, _consts[146]))
	iE = Al + cn
	*(*int32)(unsafe.Add(a, uint32(iE))) = 1
	if ek == 0 {
		goto dJ
	}
	pc = ek
dK:
	*(*int64)(unsafe.Add(a, uint32(iE+Ak)+16)) = pc
	*(*int32)(unsafe.Add(a, uint32(c2))) = 1
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = bq
	pd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = pd
	pe = 4643228808005025792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = pe
	pf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = pf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = base.F64_convert_i32_u(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pd
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = On
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pf
	Fn240(m, b+10504, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ph
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ap
	Fn751(m, b+10424, b+1840, b+1824, b+1808, b+1792)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Op
	Fn1999(m, b+1776)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = N5
	Fn2110(m, b+10360, b+1728, 73504, 1212912)
	a = m.M
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N7
	Fn2110(m, b+10344, b+1712, 73520, 1212984)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = o1
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = o0
	Fn1300(m, b+16528, b+1696, b+1680, b+1664)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Oa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Ob
	Fn2110(m, b+10312, b+1648, 100776, 1213056)
	a = m.M
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gZ
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Oc
	if 1 < uint64(gZ+-1) {
		goto dL
	}
	xs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	xt = float64(0)
	if base.F64_gt(xs, xt)|base.F64_lt(xs, xt) == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Of = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Oi = *(*int64)(unsafe.Add(a, uint32(l3)))
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Oj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Oh
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Om
	Fn323(m, b+10280, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	o4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o4
	*(*int64)(unsafe.Add(a, uint32(l0))) = o4
	goto c
d:
	nO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nO
	*(*int64)(unsafe.Add(a, uint32(l0))) = nO
	goto c
cs:
	wQ = base.F64_convert_i32_u(base.B2i32(2 < uint32(b1&-5)) & base.B2i32(b1&-129 != 67))
	goto cy
cu:
	xZ = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	bF = *(*int64)(unsafe.Add(a, uint32(hJ+xZ)))
	if bF == 0 {
		ni = 0
		*(*int64)(unsafe.Add(a, uint32(ag)+40)) = ni
		*(*int64)(unsafe.Add(a, uint32(ag)+32)) = ni
		goto j
	}
	if !(18444492273895866367 < uint64(bF)) {
		*(*int64)(unsafe.Add(a, uint32(ag)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ag)+32)) = bF
		goto j
	}
	if bF&4398046511104 != 0 {
		Fn1982(m, ag+32, bF)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = int64(uint64(bF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ag)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bF))
	goto j
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 4665148671816368128
	goto a3
cv:
	JX = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = JY
	Fn1045(m, ag+32, ag)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 195
	adl = *(*float64)(unsafe.Add(a, uint32(ag)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(adl))
	goto a3
cx:
	adm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	eG = base.I32_trunc_sat_f64_u(adm)
	if hL == eG {
		ch = 1
		goto k
	}
	x0 = 0
	eH = *(*int32)(unsafe.Add(a, _consts[146]))
	eI = eH + eG
	x1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if x1 != hM {
		goto dM
	}
	if nk == 195 {
		goto dN
	}
	x2 = Fn2091(m, hL, eG, hM)
	a = m.M
	ch = x2
	goto k
dM:
	ch = x0
	goto k
dN:
	x3 = *(*int32)(unsafe.Add(a, uint32(eI+4)))
	x4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[351])))
	x5 = *(*int32)(unsafe.Add(a, uint32(eI+6)))
	x6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[352])))
	ch = base.B2i32(x3 == x4) & base.B2i32(x5 == x6)
	goto k
cz:
	if b1&-129 != 67 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = Ku
	Fn2110(m, b+9384, b+8896, 89536, 1216224)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ns
	wY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wY
	if base.I32_wrap_i64(ns) == 7 {
		goto dP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4607182418800017408
dQ:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = nu
	Fn2110(m, b+9368, b+8880, 88664, 1216296)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Kw
	Fn2110(m, b+9352, b+8864, 85864, 1216368)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = Ky
	Fn2110(m, b+9336, b+8848, 88600, 1216440)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = KE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = nz
	Fn227(m, b+9320, l1, b+8832, b+8816, b+8800, b+8784)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = KG
	yo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if yo != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	goto b
cA:
	hN = base.I32_wrap_i64(ee)
	if hN&-129 != 67 {
		goto dS
	}
	if cJ&127 == 67 {
		goto dT
	}
dS:
	if hN != cJ {
		goto l
	}
	if base.I32_trunc_sat_f64_u(wR) != base.I32_trunc_sat_f64_u(hq) {
		goto l
	}
	goto L
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = J5
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = J6
	x8 = Fn2093(m, b+8720, b+8704)
	a = m.M
	if x8 != 0 {
		goto L
	}
	goto l
cB:
	hO = base.I32_wrap_i64(nm)
	if hO&-129 != 67 {
		goto dU
	}
	if cK&127 == 67 {
		goto dV
	}
dU:
	if hO != cK {
		goto m
	}
	if base.I32_trunc_sat_f64_u(wS) != base.I32_trunc_sat_f64_u(hr) {
		goto m
	}
	goto M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Ka
	x9 = Fn2093(m, b+1952, b+1936)
	a = m.M
	if x9 != 0 {
		goto M
	}
	goto m
cC:
	hP = base.I32_wrap_i64(nn)
	if hP&-129 != 67 {
		goto dW
	}
	if cL&127 == 67 {
		goto dX
	}
dW:
	if hP != cL {
		goto n
	}
	if base.I32_trunc_sat_f64_u(wT) != base.I32_trunc_sat_f64_u(hs) {
		goto n
	}
	goto N
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Ke
	ya = Fn2093(m, b+1760, b+1744)
	a = m.M
	if ya != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	yf = 0
	yg = *(*int32)(unsafe.Add(a, _consts[184]))
	hQ = Fn1981(m, yf, 6)
	a = m.M
	yh = *(*int32)(unsafe.Add(a, _consts[146]))
	hR = hQ + yh
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(hR))) = yg + 291
	nq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nq
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(hQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nq
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Kk
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bn
	Kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Ks
	Fn269(m, b+10200, b+1472, l1, b+1456, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	nr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nr
	*(*int64)(unsafe.Add(a, uint32(l0))) = nr
	goto c
cD:
	if np == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Kj
	eJ = b + 1488
	gH = *(*int64)(unsafe.Add(a, uint32(eJ)+8))
	if gH != 1 {
		goto dY
	}
	wW = *(*float64)(unsafe.Add(a, uint32(eJ)))
	wX = float64(0)
	cM = base.F64_gt(wW, wX) | base.F64_lt(wW, wX)
V:
	if cM == 0 {
		goto a5
	}
	goto a4
dY:
	ht = *(*float64)(unsafe.Add(a, uint32(eJ)))
	if gH&-129 == 67 {
		yc = 0
		yd = *(*int32)(unsafe.Add(a, _consts[146]))
		ye = *(*int32)(unsafe.Add(a, uint32(yd+base.I32_trunc_sat_f64_u(ht))))
		cM = base.B2i32(ye != yc)
		goto V
	}
	if gH == 4 {
		cM = base.F64_ne(ht, float64(0))
		goto V
	}
	cM = base.B2i32(base.I32_trunc_sat_f64_u(ht) != 0)
	goto V
dO:
	switch b1 + -1 {
	case 0, 3:
		goto dZ
	default:
		goto d
	}
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	hS = base.I32_trunc_sat_f64_u(wY)
	if hS != 0 {
		goto d0
	}
	wZ = float64(0)
d1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wZ
	if hS == 0 {
		goto d
	}
	goto dQ
d0:
	wZ = float64(1)
	goto d1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = KK
	Fn727(m, b+9304, b+8768, 88600, b+8752, 1216512, 1)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	goto d
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	KL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = KL
	KM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = KM
	Fn2110(m, b+9288, b+9088, 89536, 1216584)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nB
	w0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = w0
	if base.I32_wrap_i64(nB) == 7 {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4607182418800017408
d3:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = nD
	Fn2110(m, b+9272, b+9072, 88664, 1216656)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nE
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nH
	nI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = nI
	nJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = nH
	Fn897(m, b+9256, b+9056, b+9040)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = KO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	KP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = KQ
	Fn2110(m, b+9224, b+9024, 85864, 1216728)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = KS
	Fn2110(m, b+9208, b+9008, 88600, 1216800)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = KY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = nM
	Fn227(m, b+9192, l1, b+8992, b+8976, b+8960, b+8944)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = K0
	yx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if yx != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	goto b
d2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	hT = base.I32_trunc_sat_f64_u(w0)
	if hT != 0 {
		goto d5
	}
	w1 = float64(0)
d6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w1
	if hT == 0 {
		goto d
	}
	goto d3
d5:
	w1 = float64(1)
	goto d6
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = K4
	Fn727(m, b+9176, b+8928, 88600, b+8912, 1216872, 1)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	goto d
a6:
	yE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if yE != 6 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Lb
	Fn581(m, b+10168, b+1264)
	a = m.M
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	if 1 < uint64(nP+-1) {
		goto d8
	}
	w6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	w7 = float64(0)
	if base.F64_gt(w6, w7)|base.F64_lt(w6, w7) == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Lv
	Fn1311(m, b+10120, b+1168, b+1152)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Lx
d9:
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Lz
ea:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gN
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = LA
	if 1 < uint64(gN+-1) {
		goto eb
	}
	xa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	xb = float64(0)
	if base.F64_gt(xa, xb)|base.F64_lt(xa, xb) != 1 {
		goto f
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = LE
	Fn1309(m, b+16528, b+1120)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = LG
	Fn2110(m, b+10088, b+1104, 4384, 1215648)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gP
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = LH
	if 1 < uint64(gP+-1) {
		goto ed
	}
	xe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	xf = float64(0)
	if base.F64_gt(xe, xf)|base.F64_lt(xe, xf) != 1 {
		goto W
	}
bn:
	n7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n7
	*(*int64)(unsafe.Add(a, uint32(l0))) = n7
	goto c
cE:
	if gI == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K9
	eK = b + 1344
	gJ = *(*int64)(unsafe.Add(a, uint32(eK)+8))
	if gJ != 1 {
		goto ee
	}
	w4 = *(*float64)(unsafe.Add(a, uint32(eK)))
	w5 = float64(0)
	cN = base.F64_gt(w4, w5) | base.F64_lt(w4, w5)
X:
	if cN == 0 {
		goto f
	}
	goto a6
ee:
	hu = *(*float64)(unsafe.Add(a, uint32(eK)))
	if gJ&-129 == 67 {
		yB = 0
		yC = *(*int32)(unsafe.Add(a, _consts[146]))
		yD = *(*int32)(unsafe.Add(a, uint32(yC+base.I32_trunc_sat_f64_u(hu))))
		cN = base.B2i32(yD != yB)
		goto X
	}
	if gJ == 4 {
		cN = base.F64_ne(hu, float64(0))
		goto X
	}
	cN = base.B2i32(base.I32_trunc_sat_f64_u(hu) != 0)
	goto X
d7:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nT
	Fn2110(m, b+15592, b+1328, 72288, 1267272)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Lk
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Lp
	Fn1300(m, b+10104, b+1312, b+1296, b+1280)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Lr
	goto ea
bl:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nR
	Fn2110(m, b+10152, b+1232, 72288, 1215576)
	a = m.M
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gM
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Lh
	Fn1300(m, b+10136, b+1216, b+1200, b+1184)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	Li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Lj
	goto d9
d8:
	if nP == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Ld
	eL = b + 1248
	gK = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	if gK != 1 {
		goto ef
	}
	w8 = *(*float64)(unsafe.Add(a, uint32(eL)))
	w9 = float64(0)
	cO = base.F64_gt(w8, w9) | base.F64_lt(w8, w9)
Y:
	if cO == 0 {
		goto bm
	}
	goto bl
ef:
	hv = *(*float64)(unsafe.Add(a, uint32(eL)))
	if gK&-129 == 67 {
		yF = 0
		yG = *(*int32)(unsafe.Add(a, _consts[146]))
		yH = *(*int32)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(hv))))
		cO = base.B2i32(yH != yF)
		goto Y
	}
	if gK == 4 {
		cO = base.F64_ne(hv, float64(0))
		goto Y
	}
	cO = base.B2i32(base.I32_trunc_sat_f64_u(hv) != 0)
	goto Y
eb:
	if gN == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = LC
	eM = b + 1136
	gO = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	if gO != 1 {
		goto eg
	}
	xc = *(*float64)(unsafe.Add(a, uint32(eM)))
	xd = float64(0)
	cP = base.F64_gt(xc, xd) | base.F64_lt(xc, xd)
Z:
	if cP == 0 {
		goto f
	}
	goto ec
eg:
	hw = *(*float64)(unsafe.Add(a, uint32(eM)))
	if gO&-129 == 67 {
		yN = 0
		yO = *(*int32)(unsafe.Add(a, _consts[146]))
		yP = *(*int32)(unsafe.Add(a, uint32(yO+base.I32_trunc_sat_f64_u(hw))))
		cP = base.B2i32(yP != yN)
		goto Z
	}
	if gO == 4 {
		cP = base.F64_ne(hw, float64(0))
		goto Z
	}
	cP = base.B2i32(base.I32_trunc_sat_f64_u(hw) != 0)
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[441])))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(hU<<1)+uint32(_consts[172]))))
	eO = hU * 12
	cR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[173])))
	yV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[174])))
	if uint32(yV) <= uint32(cR) {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[173]))) = cR + hV
	yW = *(*int32)(unsafe.Add(a, _consts[175]))
	yX = 72
	*(*uint8)(unsafe.Add(a, uint32(yW+int32(uint32(cR)>>4)))) = uint8(yX)
	ci = cR
ei:
	yZ = 0
	hW = *(*int32)(unsafe.Add(a, _consts[146]))
	cS = hW + ci
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = yZ
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = 4
	hX = ci + 16
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = hX
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	base.MemoryFill(m, hW+hX, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+ci))) = 0
	xi = base.F64_convert_i32_u(ci)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = xi
	gR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gR
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	nU = gR
ej:
	if base.I32_wrap_i64(nU) != 72 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = LL
	Fn2110(m, b+10072, b+992, 4392, 1215792)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = LN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	hZ = 72
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(hY<<1)+uint32(_consts[172]))))
	eP = hY * 12
	cT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[173])))
	y1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[174])))
	if uint32(y1) <= uint32(cT) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[173]))) = cT + h0
	y2 = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(y2+int32(uint32(cT)>>4)))) = uint8(hZ)
	cj = cT
em:
	cU = i + cj
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cj + 16
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = LP
	h1 = b + 976
	aI = *(*float64)(unsafe.Add(a, uint32(h1)))
	nV = *(*int64)(unsafe.Add(a, uint32(h1)+8))
	nW = nV + -1
	if 3 < uint64(nW) {
		goto aa
	}
	switch base.I32_wrap_i64(nW) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto en
	}
	nX = base.I64_reinterpret_f64(aI)
	if 18444492273895866367 < uint64(nX) {
		goto eo
	}
	nY = nX
ep:
	eg = nY
bo:
	y6 = 0
	y7 = *(*int32)(unsafe.Add(a, _consts[146]))
	h5 = y7 + cj
	*(*int32)(unsafe.Add(a, uint32(h5))) = 1
	if eg == 0 {
		goto eq
	}
	n0 = eg
er:
	*(*int64)(unsafe.Add(a, uint32(h5+y6)+16)) = n0
	*(*int32)(unsafe.Add(a, uint32(cU))) = 1
	n1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = n1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = LS
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n1
	Fn669(m, b+10056, b+960, b+944)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LU
es:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Mf
	Fn1309(m, b+9992, b+928)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n5
	Fn2110(m, b+9976, b+912, 4384, 1215720)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gS
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Mg
	if 1 < uint64(gS+-1) {
		goto et
	}
	xj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	xk = float64(0)
	if base.F64_gt(xj, xk)|base.F64_lt(xj, xk) != 1 {
		goto ab
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	zh = 0
	zi = *(*int32)(unsafe.Add(a, _consts[184]))
	h6 = Fn1981(m, zh, 6)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, _consts[146]))
	h7 = h6 + zj
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h7))) = zi + 291
	n6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = n6
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.F64_convert_i32_u(h6)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n6
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Mk
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	Ml = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Ms
	Fn269(m, b+9928, b+880, l1, b+864, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	goto bn
ed:
	if gP == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = LJ
	eN = b + 1088
	gQ = *(*int64)(unsafe.Add(a, uint32(eN)+8))
	if gQ != 1 {
		goto ev
	}
	xg = *(*float64)(unsafe.Add(a, uint32(eN)))
	xh = float64(0)
	cQ = base.F64_gt(xg, xh) | base.F64_lt(xg, xh)
ac:
	if cQ != 0 {
		goto bn
	}
	goto W
ev:
	hx = *(*float64)(unsafe.Add(a, uint32(eN)))
	if gQ&-129 == 67 {
		yS = 0
		yT = *(*int32)(unsafe.Add(a, _consts[146]))
		yU = *(*int32)(unsafe.Add(a, uint32(yT+base.I32_trunc_sat_f64_u(hx))))
		cQ = base.B2i32(yU != yS)
		goto ac
	}
	if gQ == 4 {
		cQ = base.F64_ne(hx, float64(0))
		goto ac
	}
	cQ = base.B2i32(base.I32_trunc_sat_f64_u(hx) != 0)
	goto ac
eh:
	yY = Fn2003(m, hV, 72)
	a = m.M
	ci = yY
	goto ei
ek:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = n3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n3
	Fn2110(m, b+10024, b+1072, 108584, 1267344)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = LW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = LY
	Fn2110(m, b+15576, b+1056, 4392, 1267416)
	a = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L0
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = L5
	L6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = L6
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Mb
	Fn1300(m, b+10008, b+1040, b+1024, b+1008)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Md
	goto es
el:
	y3 = Fn2003(m, h0, hZ)
	a = m.M
	cj = y3
	goto em
aa:
	eg = nV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aI)) | -2251799813685248
	goto bo
en:
	if base.F64_ge(aI, float64(0)) == 0 {
		goto ew
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		goto aa
	}
ew:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto bp
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto bp
	}
	h4 = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
ex:
	eg = base.I64_extend_i32_u(h4) | -2212217395085312
	goto bo
eo:
	nY = 9221120237041090560
	goto ep
bp:
	y4 = 0
	h2 = Fn1981(m, y4, 4)
	a = m.M
	y5 = *(*int32)(unsafe.Add(a, _consts[146]))
	eQ = h2 + y5
	nZ = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = nZ
	*(*int32)(unsafe.Add(a, uint32(eQ))) = base.F64_lt(aI, float64(0))
	if uint64(nZ) < 4294967296 {
		goto ey
	}
	h3 = 2
ez:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = h3
	h4 = h2
	goto ex
ey:
	h3 = 1
	goto ez
eq:
	n0 = -2243003720663040
	goto er
ab:
	Mj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))))
	nU = Mj
	goto ej
et:
	if gS == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Mi
	eR = b + 896
	gT = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	if gT != 1 {
		goto eA
	}
	xl = *(*float64)(unsafe.Add(a, uint32(eR)))
	xm = float64(0)
	cV = base.F64_gt(xl, xm) | base.F64_lt(xl, xm)
ad:
	if cV != 0 {
		goto eu
	}
	goto ab
eA:
	hy = *(*float64)(unsafe.Add(a, uint32(eR)))
	if gT&-129 == 67 {
		ze = 0
		zf = *(*int32)(unsafe.Add(a, _consts[146]))
		zg = *(*int32)(unsafe.Add(a, uint32(zf+base.I32_trunc_sat_f64_u(hy))))
		cV = base.B2i32(zg != ze)
		goto ad
	}
	if gT == 4 {
		cV = base.F64_ne(hy, float64(0))
		goto ad
	}
	cV = base.B2i32(base.I32_trunc_sat_f64_u(hy) != 0)
	goto ad
cF:
	if h8 == 6 {
		goto eB
	}
	xn = float64(0)
eC:
	hz = xn
	goto cL
cH:
	zq = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	bG = *(*int64)(unsafe.Add(a, uint32(h9+zq)))
	if bG == 0 {
		oa = 0
		*(*int64)(unsafe.Add(a, uint32(ah)+40)) = oa
		*(*int64)(unsafe.Add(a, uint32(ah)+32)) = oa
		goto o
	}
	if !(18444492273895866367 < uint64(bG)) {
		*(*int64)(unsafe.Add(a, uint32(ah)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ah)+32)) = bG
		goto o
	}
	if bG&4398046511104 != 0 {
		Fn1982(m, ah+32, bG)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = int64(uint64(bG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ah)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bG))
	goto o
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 4665148671816368128
	goto a7
cI:
	Mz = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = MA
	Fn1045(m, ah+32, ah)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 195
	adp = *(*float64)(unsafe.Add(a, uint32(ah)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(adp))
	goto a7
cK:
	adq = *(*float64)(unsafe.Add(a, uint32(ib)))
	eT = base.I32_trunc_sat_f64_u(adq)
	if ic == eT {
		ck = 1
		goto p
	}
	zr = 0
	eU = *(*int32)(unsafe.Add(a, _consts[146]))
	eV = eU + eT
	zs = *(*int32)(unsafe.Add(a, uint32(eV)))
	if zs != id {
		goto eD
	}
	if oc == 195 {
		goto eE
	}
	zt = Fn2091(m, ic, eT, id)
	a = m.M
	ck = zt
	goto p
eD:
	ck = zr
	goto p
eE:
	MD = *(*int64)(unsafe.Add(a, uint32(eV+4)))
	ME = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[460])))
	MF = *(*int64)(unsafe.Add(a, uint32(eV+4)))
	MG = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[460])))
	ck = base.B2i32(MD == ME) & base.B2i32(MF == MG)
	goto p
eB:
	xn = float64(1)
	goto eC
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = MY
	Fn2110(m, b+9832, b+720, 73488, 1216008)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = l
	oj = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2064)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = oj
	adr = *(*float64)(unsafe.Add(a, uint32(k)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = adr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oi
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = MZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = oj
	cl = b + 704
	b2 = b + 688
	zA = m.G0
	a1 = zA - 32
	m.G0 = a1
	ok = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	if ok != 1 {
		goto eF
	}
	M0 = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	ads = *(*float64)(unsafe.Add(a, uint32(cl)))
	adt = *(*float64)(unsafe.Add(a, uint32(b2)))
	cW = base.B2i32(M0 == 1) & base.F64_eq(ads, adt)
ae:
	m.G0 = a1 + 32
	if cW == 0 {
		goto eG
	}
	M5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = M8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Na
	Fn2110(m, b+9800, b+672, 74768, 1216080)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = om
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Ne = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ol
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Ng
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Ne
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Nd
	Fn323(m, l0, l1, b+656, b+640, b+624, b+608)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	goto c
cN:
	od = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = od
	oe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	MH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = MI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = od
	Fn727(m, b+9880, b+96, 101728, b+80, 1215936, 1)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = MO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = MQ
	Fn300(m, b+9848, l1, b+64)
	a = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = og
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	MR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	MU = *(*int64)(unsafe.Add(a, uint32(l3)))
	MV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = MV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = of
	MW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b))) = MW
	Fn323(m, l0, l1, b+48, b+32, b+16, b)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	goto c
eF:
	ie = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ig = base.I32_wrap_i64(ok)
	if ig&-129 != 67 {
		goto eH
	}
	if ie&-129 == 67 {
		M1 = *(*int64)(unsafe.Add(a, uint32(cl)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+24)) = M1
		M2 = *(*int64)(unsafe.Add(a, uint32(cl)))
		*(*int64)(unsafe.Add(a, uint32(a1)+16)) = M2
		M3 = *(*int64)(unsafe.Add(a, uint32(b2)))
		*(*int64)(unsafe.Add(a, uint32(a1))) = M3
		M4 = *(*int64)(unsafe.Add(a, uint32(b2)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = M4
		zB = Fn2093(m, a1+16, a1)
		a = m.M
		cW = zB
		goto ae
	}
eH:
	if ig != ie {
		cW = 0
		goto ae
	}
	adu = *(*float64)(unsafe.Add(a, uint32(cl)))
	adv = *(*float64)(unsafe.Add(a, uint32(b2)))
	cW = base.B2i32(base.I32_trunc_sat_f64_u(adu) == base.I32_trunc_sat_f64_u(adv))
	goto ae
eG:
	on = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = on
	oo = 4678995921256579072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oo
	Fn581(m, b+9784, b+592)
	a = m.M
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	if 1 < uint64(op+-1) {
		goto eI
	}
	xo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	xp = float64(0)
	if base.F64_gt(xo, xp)|base.F64_lt(xo, xp) == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Ns
	Fn1311(m, b+9736, b+496, b+480)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Nu
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Nw
	ih = b + 464
	ii = 73912
	ij = 15
	os = *(*int64)(unsafe.Add(a, uint32(ih)+8))
	if os&-129 == 67 {
		goto eK
	}
	cm = 0
r:
	if cm == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = NC
	Fn1091(m, b+9720, b+448)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ou
	ov = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = ov
	ow = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ov
	Fn770(m, b+9704, b+432, b+416)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ox
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ND
	e0 = base.I32_wrap_i64(ox)
	if e0 < 6 {
		goto af
	}
	adx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.B2i32(e0 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(adx) == 0) != 0 {
		goto af
	}
	if e0|128 == 195 {
		goto af
	}
	oy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = oy
	oz = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = oy
	Fn660(m, b+9672, b+400, b+384)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = NH
eM:
	oA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = oA
	oB = 4679817256442527744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oB
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = NL
	Fn897(m, b+9640, b+368, b+352)
	a = m.M
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oC
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = NM
	e1 = base.I32_wrap_i64(oC)
	if e1 < 6 {
		goto ag
	}
	ady = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if base.B2i32(e1 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ady) == 0) != 0 {
		goto ag
	}
	if e1|128 == 195 {
		goto ag
	}
	oD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = oD
	oE = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = oE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oD
	Fn660(m, b+9608, b+336, b+320)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = NQ
eN:
	oF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = oF
	oG = 4679819455465783296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oF
	Fn897(m, b+9576, b+304, b+288)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = NW
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	ik = 72
	il = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il<<1)+uint32(_consts[172]))))
	e2 = il * 12
	cY = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[173])))
	zT = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[174])))
	if uint32(zT) <= uint32(cY) {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[173]))) = cY + im
	zU = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(zU+int32(uint32(cY)>>4)))) = uint8(ik)
	b3 = cY
eQ:
	cZ = i + b3
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = b3 + 16
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 2
	oH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = oH
	oI = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = oI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oI
	in = b + 272
	aJ = *(*float64)(unsafe.Add(a, uint32(in)))
	oJ = *(*int64)(unsafe.Add(a, uint32(in)+8))
	oK = oJ + -1
	if 3 < uint64(oK) {
		goto ah
	}
	switch base.I32_wrap_i64(oK) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto eR
	}
	oL = base.I64_reinterpret_f64(aJ)
	if 18444492273895866367 < uint64(oL) {
		goto eS
	}
	oM = oL
eT:
	eh = oM
bs:
	zY = 0
	zZ = *(*int32)(unsafe.Add(a, _consts[146]))
	ir = zZ + b3
	*(*int32)(unsafe.Add(a, uint32(ir))) = 1
	if eh == 0 {
		goto eU
	}
	oO = eh
eV:
	*(*int64)(unsafe.Add(a, uint32(ir+zY)+16)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N0
	is = b + 256
	aK = *(*float64)(unsafe.Add(a, uint32(is)))
	oP = *(*int64)(unsafe.Add(a, uint32(is)+8))
	oQ = oP + -1
	if 3 < uint64(oQ) {
		goto ai
	}
	switch base.I32_wrap_i64(oQ) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto eW
	}
	oR = base.I64_reinterpret_f64(aK)
	if 18444492273895866367 < uint64(oR) {
		goto eX
	}
	oS = oR
eY:
	ei = oS
bt:
	z2 = *(*int32)(unsafe.Add(a, _consts[146]))
	iw = z2 + b3
	*(*int32)(unsafe.Add(a, uint32(iw))) = 2
	if ei == 0 {
		goto eZ
	}
	oU = ei
e0:
	*(*int64)(unsafe.Add(a, uint32(iw+8)+16)) = oU
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 2
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = bp
	oV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = oV
	oW = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = oW
	oX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = oX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_convert_i32_u(b3)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oV
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oX
	Fn240(m, b+9528, b+240, b+224, b+208, b+192)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oZ
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn751(m, b+9448, b+176, b+160, b+144, b+128)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N3
	Fn1999(m, b+112)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	goto b
bq:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = or
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = or
	Fn2110(m, b+9768, b+560, 72288, 1216152)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gW
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Nm
	Fn1300(m, b+9752, b+544, b+528, b+512)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = No
	goto eJ
eI:
	if op == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Ni
	eW = b + 576
	gU = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	if gU != 1 {
		goto e1
	}
	xq = *(*float64)(unsafe.Add(a, uint32(eW)))
	xr = float64(0)
	cX = base.F64_gt(xq, xr) | base.F64_lt(xq, xr)
aj:
	if cX == 0 {
		goto br
	}
	goto bq
e1:
	hA = *(*float64)(unsafe.Add(a, uint32(eW)))
	if gU&-129 == 67 {
		zE = 0
		zF = *(*int32)(unsafe.Add(a, _consts[146]))
		zG = *(*int32)(unsafe.Add(a, uint32(zF+base.I32_trunc_sat_f64_u(hA))))
		cX = base.B2i32(zG != zE)
		goto aj
	}
	if gU == 4 {
		cX = base.F64_ne(hA, float64(0))
		goto aj
	}
	cX = base.B2i32(base.I32_trunc_sat_f64_u(hA) != 0)
	goto aj
eK:
	adw = *(*float64)(unsafe.Add(a, uint32(ih)))
	eX = base.I32_trunc_sat_f64_u(adw)
	if ii == eX {
		cm = 1
		goto r
	}
	zK = 0
	eY = *(*int32)(unsafe.Add(a, _consts[146]))
	eZ = eY + eX
	zL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if zL != ij {
		goto e2
	}
	if os == 195 {
		goto e3
	}
	zM = Fn2091(m, ii, eX, ij)
	a = m.M
	cm = zM
	goto r
e2:
	cm = zK
	goto r
e3:
	Nx = *(*int64)(unsafe.Add(a, uint32(eZ+4)))
	Ny = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[523])))
	Nz = *(*int64)(unsafe.Add(a, uint32(eZ+11)))
	NA = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[524])))
	cm = base.B2i32(Nx == Ny) & base.B2i32(Nz == NA)
	goto r
eL:
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = NY
	goto eO
af:
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = NJ
	goto eM
ag:
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = NS
	goto eN
eP:
	zV = Fn2003(m, im, ik)
	a = m.M
	b3 = zV
	goto eQ
ah:
	eh = oJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aJ)) | -2251799813685248
	goto bs
eR:
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto e4
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		goto ah
	}
e4:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto bu
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto bu
	}
	iq = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
e5:
	eh = base.I64_extend_i32_u(iq) | -2212217395085312
	goto bs
eS:
	oM = 9221120237041090560
	goto eT
bu:
	zW = 0
	io = Fn1981(m, zW, 4)
	a = m.M
	zX = *(*int32)(unsafe.Add(a, _consts[146]))
	e3 = io + zX
	oN = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(e3))) = base.F64_lt(aJ, float64(0))
	if uint64(oN) < 4294967296 {
		goto e6
	}
	ip = 2
e7:
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = ip
	iq = io
	goto e5
e6:
	ip = 1
	goto e7
eU:
	oO = -2243003720663040
	goto eV
ai:
	ei = oP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aK)) | -2251799813685248
	goto bt
eW:
	if base.F64_ge(aK, float64(0)) == 0 {
		goto e8
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		goto ai
	}
e8:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto bv
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto bv
	}
	iv = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
e9:
	ei = base.I64_extend_i32_u(iv) | -2212217395085312
	goto bt
eX:
	oS = 9221120237041090560
	goto eY
bv:
	z0 = 0
	it = Fn1981(m, z0, 4)
	a = m.M
	z1 = *(*int32)(unsafe.Add(a, _consts[146]))
	e4 = it + z1
	oT = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = oT
	*(*int32)(unsafe.Add(a, uint32(e4))) = base.F64_lt(aK, float64(0))
	if uint64(oT) < 4294967296 {
		goto fa
	}
	iu = 2
fb:
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = iu
	iv = it
	goto e9
fa:
	iu = 1
	goto fb
eZ:
	oU = -2243003720663040
	goto e0
bj:
	o2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = o2
	o3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = o3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = o3
	Fn1999(m, b+1616)
	a = m.M
	Ad = m.ExcPending
	if Ad != 0 {
		goto a
	}
	goto b
dL:
	if gZ == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Oe
	e5 = b + 1632
	g0 = *(*int64)(unsafe.Add(a, uint32(e5)+8))
	if g0 != 1 {
		goto fc
	}
	xu = *(*float64)(unsafe.Add(a, uint32(e5)))
	xv = float64(0)
	c0 = base.F64_gt(xu, xv) | base.F64_lt(xu, xv)
ak:
	if c0 == 0 {
		goto bk
	}
	goto bj
fc:
	hB = *(*float64)(unsafe.Add(a, uint32(e5)))
	if g0&-129 == 67 {
		Aa = 0
		Ab = *(*int32)(unsafe.Add(a, _consts[146]))
		Ac = *(*int32)(unsafe.Add(a, uint32(Ab+base.I32_trunc_sat_f64_u(hB))))
		c0 = base.B2i32(Ac != Aa)
		goto ak
	}
	if g0 == 4 {
		c0 = base.F64_ne(hB, float64(0))
		goto ak
	}
	c0 = base.B2i32(base.I32_trunc_sat_f64_u(hB) != 0)
	goto ak
dE:
	Ah = Fn2003(m, iz, ix)
	a = m.M
	cn = Ah
	goto dF
U:
	ek = o7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aL)) | -2251799813685248
	goto bi
dG:
	if base.F64_ge(aL, float64(0)) == 0 {
		goto fd
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		goto U
	}
fd:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto bw
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto bw
	}
	iD = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
fe:
	ek = base.I64_extend_i32_u(iD) | -2212217395085312
	goto bi
dH:
	pa = 9221120237041090560
	goto dI
bw:
	Ai = 0
	iB = Fn1981(m, Ai, 4)
	a = m.M
	Aj = *(*int32)(unsafe.Add(a, _consts[146]))
	e7 = iB + Aj
	pb = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = pb
	*(*int32)(unsafe.Add(a, uint32(e7))) = base.F64_lt(aL, float64(0))
	if uint64(pb) < 4294967296 {
		goto ff
	}
	iC = 2
fg:
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = iC
	iD = iB
	goto fe
ff:
	iC = 1
	goto fg
dJ:
	pc = -2243003720663040
	goto dK
h:
	if ng != 1 {
		goto bx
	}
	if base.F64_ne(wP, float64(-1)) != 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 0
	a2 = b + 16448
	goto e
dw:
	iI = base.I32_wrap_i64(pp)
	if iI&-129 != 67 {
		goto fh
	}
	if c3&127 == 67 {
		goto fi
	}
fh:
	if iI == c3 {
		goto fj
	}
	a2 = b + 16400
	goto e
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = OH
	Ax = Fn2093(m, b+8560, b+8544)
	a = m.M
	if Ax != 0 {
		goto h
	}
	a2 = b + 16400
	goto e
fj:
	if base.I32_trunc_sat_f64_u(xw) == base.I32_trunc_sat_f64_u(hC) {
		goto h
	}
	a2 = b + 16400
	goto e
bx:
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = OJ
	a2 = b + 16448
	goto e
dx:
	AC = Fn2003(m, iK, 72)
	a = m.M
	o = AC
	goto dy
dA:
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if E0 == 6 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[184]))
	k0 = Fn1981(m, E1, 6)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, _consts[146]))
	k1 = k0 + E3
	*(*int32)(unsafe.Add(a, uint32(k1)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(k1))) = E2 + 287
	xF = base.F64_convert_i32_u(k0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xF
	tA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = tA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = xF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tA
fk:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bv
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = VG
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	VH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = VL
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = VS
	Fn324(m, b+10536, b+2096, l1, b+2080, b+2064, b+2048, b+2032, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	E4 = m.ExcPending
	if E4 != 0 {
		goto a
	}
	goto g
dC:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = OX
	Fn1308(m, b+16432, b+8416)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	goto dD
bh:
	if c7 != 72 {
		goto fl
	}
	if base.F64_gt(b0, float64(-1)) == 0 {
		goto by
	}
	if base.F64_lt(b0, float64(4.294967296e+09)) == 0 {
		goto by
	}
	b4 = aH
	bB = base.I32_trunc_sat_f64_u(b0)
fm:
	if 2147483646 < uint32(bB) {
		goto bz
	}
	if base.F64_ne(b0, base.F64_convert_i32_u(bB)) != 0 {
		goto bz
	}
	AN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if uint32(AN) <= uint32(bB) {
		goto al
	}
	AO = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if uint32(AO) <= uint32(bB) {
		goto al
	}
	AP = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	bH = *(*int64)(unsafe.Add(a, uint32(i+AP+bB<<3)))
	if bH == 0 {
		goto al
	}
	if 18444492273895866367 < uint64(bH) {
		goto fn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = bH
am:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pz
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Pk
	if base.I32_wrap_i64(pz) != 0 {
		goto fo
	}
	pA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = pA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = base.F64_convert_i32_u(iM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = pA
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Pl
	Fn1095(m, b+16256, b+8272, bB)
	a = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
fo:
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pn
	q = b4
an:
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pB
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pq
	ak = base.I32_wrap_i64(pB)
	AU = base.B2i32(ak != 72)
	if ak != 72 {
		goto fp
	}
	adF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	iQ = base.I32_trunc_sat_f64_u(adF)
	fa = i + iQ
	AV = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(AV) < 2 {
		goto ao
	}
	AW = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if uint32(AW) <= 1 {
		goto ao
	}
	AX = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	bI = *(*int64)(unsafe.Add(a, uint32(i+AX)+8))
	if bI == 0 {
		goto ao
	}
	if 18444492273895866367 < uint64(bI) {
		goto fq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = bI
ap:
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pH
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Pz
	if base.I32_wrap_i64(pH) != 0 {
		goto fr
	}
	pI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = pI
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = base.F64_convert_i32_u(iQ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = pI
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = PA
	Fn1095(m, b+16240, b+8192, 1)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
fr:
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = PC
bA:
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	xy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if pw != 1 {
		goto fs
	}
	if pJ != 1 {
		goto i
	}
	if base.F64_ne(xx, xy) != 0 {
		goto i
	}
bB:
	if ak != 72 {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	adG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	A2 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(adG))))
	xz = base.F64_convert_i32_u(A2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = xz
	xA = xz
	iS = 0
fu:
	if iS != 0 {
		goto bC
	}
	if base.F64_ne(xA, float64(4)) != 0 {
		goto bC
	}
	pL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = pL
	pM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = pM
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = pM
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = PK
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = PL
	A4 = m.G0
	a3 = A4 - 32
	m.G0 = a3
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	if pN != 1 {
		goto fv
	}
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	adI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	adJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	c8 = base.B2i32(PM == 1) & base.F64_eq(adI, adJ)
aq:
	m.G0 = a3 + 32
	if c8 != 0 {
		goto bD
	}
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = PS
	if ak != 72 {
		goto fw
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	adM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	iV = base.I32_trunc_sat_f64_u(adM)
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[146]))
	fb = iX + iV
	A6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(A6) <= uint32(iW) {
		goto fx
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if uint32(iW) < uint32(A7) {
		goto fy
	}
fx:
	pO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = pO
s:
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = pQ
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = PT
	if base.I32_wrap_i64(pQ) != 0 {
		goto fz
	}
	pR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = pR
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = base.F64_convert_i32_u(iV)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = pR
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = PU
	Fn1095(m, b+15144, b+7808, 0)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = PW
fz:
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = pT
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = PX
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = PY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = pS
	Ba = m.G0
	a4 = Ba - 32
	m.G0 = a4
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	if pU != 1 {
		goto fA
	}
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	adN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	adO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	c9 = base.B2i32(PZ == 1) & base.F64_eq(adN, adO)
ar:
	m.G0 = a4 + 32
	if c9 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	adR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	i0 = base.I32_trunc_sat_f64_u(adR)
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[146]))
	fc = i2 + i0
	Bc = *(*int32)(unsafe.Add(a, uint32(fc)))
	if uint32(Bc) <= uint32(i1) {
		goto fB
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if uint32(i1) < uint32(Bd) {
		goto fC
	}
fB:
	pV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = pV
t:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = pX
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = P4
	if base.I32_wrap_i64(pX) != 0 {
		goto fD
	}
	pY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = pY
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = base.F64_convert_i32_u(i0)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = pY
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = P5
	Fn1095(m, b+15032, b+6256, 0)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = P7
fD:
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = P9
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	i5 = 72
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[172]))))
	fd = i6 * 12
	db = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[173])))
	Bn = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[174])))
	if uint32(Bn) <= uint32(db) {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[173]))) = db + i7
	Bo = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Bo+int32(uint32(db)>>4)))) = uint8(i5)
	bC = db
fF:
	dc = i + bC
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bC + 16
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	p8 = 3
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = p8
	p9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = p9
	qa = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = qa
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	qc = qb + -1
	if uint64(p8) < uint64(qc) {
		goto as
	}
	switch base.I32_wrap_i64(qc) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto fG
	}
	qd = base.I64_reinterpret_f64(aM)
	if 18444492273895866367 < uint64(qd) {
		goto fH
	}
	qe = qd
fI:
	em = qe
bG:
	Bs = 0
	Bt = *(*int32)(unsafe.Add(a, _consts[146]))
	jb = Bt + bC
	*(*int32)(unsafe.Add(a, uint32(jb))) = 1
	if em == 0 {
		goto fJ
	}
	qg = em
fK:
	*(*int64)(unsafe.Add(a, uint32(jb+Bs)+16)) = qg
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = QA
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	qi = qh + -1
	if 3 < uint64(qi) {
		goto at
	}
	switch base.I32_wrap_i64(qi) {
	default:
	case 1, 2:
		goto at
	case 3:
		goto fL
	}
	qj = base.I64_reinterpret_f64(aN)
	if 18444492273895866367 < uint64(qj) {
		goto fM
	}
	qk = qj
fN:
	en = qk
bH:
	Bw = *(*int32)(unsafe.Add(a, _consts[146]))
	jf = Bw + bC
	*(*int32)(unsafe.Add(a, uint32(jf))) = 2
	if en == 0 {
		goto fO
	}
	qm = en
fP:
	*(*int64)(unsafe.Add(a, uint32(jf+8)+16)) = qm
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = QC
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	qo = qn + -1
	if 3 < uint64(qo) {
		goto au
	}
	switch base.I32_wrap_i64(qo) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto fQ
	}
	qp = base.I64_reinterpret_f64(aO)
	if 18444492273895866367 < uint64(qp) {
		goto fR
	}
	qq = qp
fS:
	eo = qq
bI:
	Bz = *(*int32)(unsafe.Add(a, _consts[146]))
	jj = Bz + bC
	*(*int32)(unsafe.Add(a, uint32(jj))) = 3
	if eo == 0 {
		goto fT
	}
	qs = eo
fU:
	*(*int64)(unsafe.Add(a, uint32(jj+16)+16)) = qs
	*(*int32)(unsafe.Add(a, uint32(dc))) = 3
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = bs
	qt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = qt
	qu = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = qu
	qv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = qv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = base.F64_convert_i32_u(bC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = qt
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = QD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = qv
	Fn240(m, b+14920, b+6192, b+6176, b+6160, b+6144)
	a = m.M
	BA = m.ExcPending
	if BA != 0 {
		goto a
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = qx
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = aq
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = aq
	Fn751(m, b+14840, b+6128, b+6112, b+6096, b+6080)
	a = m.M
	BB = m.ExcPending
	if BB != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = QF
	Fn1999(m, b+6064)
	a = m.M
	BC = m.ExcPending
	if BC != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = O3
	AL = Fn2105(m, b+8400, b+8384)
	a = m.M
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	if AL != -1 {
		goto g
	}
	goto bh
al:
	py = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = py
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = py
	goto am
fl:
	if c7&iO != iP {
		goto fV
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = Pb
	Fn697(m, b+15320, b+8336, b+8320)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pd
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	if base.F64_gt(b0, float64(0)) != 0 {
		goto fW
	}
	e9 = 0
fX:
	b4 = e9
	bB = e9
	goto fm
fW:
	e9 = -1
	goto fX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = O7
	Fn1301(m, b+16288, b+8304, b+8288)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	q = b4
	goto an
fn:
	if bH&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b4
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bH)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = int64(uint64(bH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bH))
	goto am
fV:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Ph
	Fn1301(m, b+15304, b+8368, b+8352)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pj
	q = aH
	goto an
ao:
	pG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = pG
	goto ap
fp:
	if ak&-129 != 67 {
		goto fY
	}
	pC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = pC
	pD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = pD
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = Ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = pC
	Fn697(m, b+15256, b+8224, b+8208)
	a = m.M
	AY = m.ExcPending
	if AY != 0 {
		goto a
	}
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Pu
	goto bA
fq:
	if bI&4398046511104 != 0 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bI)), float64(2.251799813685248e+15))
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = int64(uint64(bI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bI))
	goto ap
fY:
	pE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = pE
	pF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = pF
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = Pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = pE
	Fn1301(m, b+15224, b+8256, b+8240)
	a = m.M
	AZ = m.ExcPending
	if AZ != 0 {
		goto a
	}
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Py
	goto bA
i:
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = VD
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = VE
	aer = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aH = q
	b0 = base.F64_add(aer, float64(1))
	goto dB
fs:
	iR = base.I32_wrap_i64(pJ)
	if iN&iO != iP {
		goto fZ
	}
	if iR&-129 == 67 {
		goto f0
	}
fZ:
	if iN != iR {
		goto i
	}
	if base.I32_trunc_sat_f64_u(xx) == base.I32_trunc_sat_f64_u(xy) {
		goto bB
	}
	goto i
f0:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = PG
	A1 = Fn2093(m, b+8176, b+8160)
	a = m.M
	if A1 == 0 {
		goto i
	}
	goto bB
ft:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = PI
	Fn1308(m, b+15192, b+8144)
	a = m.M
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pK
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = PJ
	adH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	xA = adH
	iS = base.B2i32(pK != 1)
	goto fu
av:
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Vk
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Vl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = Vm
	Fn2110(m, b+14552, b+7728, 101248, 1151928)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = tw
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Vs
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ey = 3
	kJ = int32(*(*uint8)(unsafe.Add(a, _consts[441])))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(kJ<<1)+uint32(_consts[172]))))
	fM = kJ * 12
	ds = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[173])))
	Ez = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[174])))
	if uint32(Ez) <= uint32(ds) {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[173]))) = ds + kK
	EA = *(*int32)(unsafe.Add(a, _consts[175]))
	EB = 7
	*(*uint8)(unsafe.Add(a, uint32(EA+int32(uint32(ds)>>4)))) = uint8(EB)
	dt = ds
f2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(dt)
	ED = 0
	EE = *(*int32)(unsafe.Add(a, _consts[146]))
	du = EE + dt
	*(*uint16)(unsafe.Add(a, uint32(du)+2)) = uint16(Ey)
	*(*uint16)(unsafe.Add(a, uint32(du))) = uint16(ED)
	*(*int64)(unsafe.Add(a, uint32(du)+4)) = 65536
	kL = dt + 16
	kM = 2147483647
	if uint32(kL) < uint32(kM) {
		goto f3
	}
	kN = kM
f4:
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = kN
	aeo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bc = i + base.I32_trunc_sat_f64_u(aeo)
	aep = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(bc)+24)) = aep
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(bc)+16)) = uint8(Vt)
	aeq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(bc)+32)) = aeq
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(bc)+17)) = uint8(Vu)
	EF = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+18)) = uint8(EF)
	*(*int64)(unsafe.Add(a, uint32(bc)+40)) = 4607182418800017408
	EG = 3
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(EG)
	b9 = b + 16200
	ca = b + 16216
	kO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[667])))
	if kO != 0 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	EH = 0
	EI = m.G0
	bd = EI - 32
	m.G0 = bd
	EJ = *(*int32)(unsafe.Add(a, _consts[146]))
	cs = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[668])))
	fN = Fn2071(m, cs, cs)
	a = m.M
	kP = cs << 3
	if kP == EH {
		goto f6
	}
	fO = *(*int32)(unsafe.Add(a, _consts[146]))
	EK = *(*int32)(unsafe.Add(a, uint32(fO+fN)+4))
	base.MemoryCopy(m, fO+EK, fO+101536, kP)
f6:
	if cs < 1 {
		goto f7
	}
	EL = 0
	EM = *(*int32)(unsafe.Add(a, _consts[146]))
	fP = 101536
	fQ = EL
	fR = EM
f8:
	tx = *(*int64)(unsafe.Add(a, uint32(fR+fP)))
	if tx&-8796093022208 != -1618481116086272 {
		kQ = fR
		goto f9
	}
	EN = Fn2080(m, base.I32_wrap_i64(tx))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bd)+16)) = base.F64_convert_i32_u(EN)
	ty = 72
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = ty
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = ty
	Vv = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	*(*int64)(unsafe.Add(a, uint32(bd))) = Vv
	Fn2077(m, fN, fQ, bd)
	a = m.M
	EO = *(*int32)(unsafe.Add(a, _consts[146]))
	kQ = EO
f9:
	kR = fQ + 1
	if cs != kR {
		fP = fP + 8
		fQ = kR
		fR = kQ
		goto f8
	}
f7:
	m.G0 = bd + 32
	tz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = tz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = Vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = tz
	Fn1003(m, b+14520, b+7712, 1057536, b+7696)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
ga:
	dv = b + 16232
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if EQ != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	goto b
gc:
	tp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = tp
	tq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = tq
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = tp
	Fn697(m, b+14728, b+7936, b+7920)
	a = m.M
	Ev = m.ExcPending
	if Ev != 0 {
		goto a
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ts
	tt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = tt
	tu = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = tu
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = Vg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = tu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = tt
	Fn697(m, b+14616, b+7904, b+7888)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto a
	}
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Vi
	goto av
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = l
	qO = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = qO
	adX = *(*float64)(unsafe.Add(a, uint32(k)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = adX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	v = b + 16232
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = QY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = qO
	BN = m.G0
	a6 = BN - 32
	m.G0 = a6
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
	if qP != 1 {
		goto gd
	}
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
	adY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
	adZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[695])))
	de = base.B2i32(QZ == 1) & base.F64_eq(adY, adZ)
aw:
	m.G0 = a6 + 32
	if de != 0 {
		goto ge
	}
	if base.I32_wrap_i64(pn) == 6 {
		goto gf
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	BP = 0
	BQ = *(*int32)(unsafe.Add(a, _consts[184]))
	jq = Fn1981(m, BP, 6)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, _consts[146]))
	jr = jq + BR
	*(*int32)(unsafe.Add(a, uint32(jr)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jr))) = BQ + 189
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(jq)
gf:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = bt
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Q5
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bt
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Q7
	Fn201(m, b+13656, b+2368, l1, b+2352, b+2336, b+2320)
	a = m.M
	BS = m.ExcPending
	if BS != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = g6
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Q8
	if 1 < uint64(g6+-1) {
		goto gg
	}
	xB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	xC = float64(0)
	if base.F64_gt(xB, xC)|base.F64_lt(xB, xC) != 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	js = 72
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(jt<<1)+uint32(_consts[172]))))
	fk = jt * 12
	dg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[173])))
	BW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[174])))
	if uint32(BW) <= uint32(dg) {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[173]))) = dg + ju
	BX = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(BX+int32(uint32(dg)>>4)))) = uint8(js)
	bD = dg
gi:
	dh = i + bD
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = bD + 16
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	qQ = 3
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = qQ
	qR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = qR
	qS = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = qS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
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
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qS
	jv = b + 2288
	aP = *(*float64)(unsafe.Add(a, uint32(jv)))
	qT = *(*int64)(unsafe.Add(a, uint32(jv)+8))
	qU = qT + -1
	if uint64(qQ) < uint64(qU) {
		goto ay
	}
	switch base.I32_wrap_i64(qU) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto gj
	}
	qV = base.I64_reinterpret_f64(aP)
	if 18444492273895866367 < uint64(qV) {
		goto gk
	}
	qW = qV
gl:
	ep = qW
bK:
	B1 = 0
	B2 = *(*int32)(unsafe.Add(a, _consts[146]))
	jz = B2 + bD
	*(*int32)(unsafe.Add(a, uint32(jz))) = 1
	if ep == 0 {
		goto gm
	}
	qY = ep
gn:
	*(*int64)(unsafe.Add(a, uint32(jz+B1)+16)) = qY
	qZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = qZ
	q0 = 4679847493012291584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = q0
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = q0
	jA = b + 2272
	aQ = *(*float64)(unsafe.Add(a, uint32(jA)))
	q1 = *(*int64)(unsafe.Add(a, uint32(jA)+8))
	q2 = q1 + -1
	if 3 < uint64(q2) {
		goto az
	}
	switch base.I32_wrap_i64(q2) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto gp
	}
	q3 = base.I64_reinterpret_f64(aQ)
	if 18444492273895866367 < uint64(q3) {
		goto gq
	}
	q4 = q3
gr:
	eq = q4
bL:
	B5 = *(*int32)(unsafe.Add(a, _consts[146]))
	jE = B5 + bD
	*(*int32)(unsafe.Add(a, uint32(jE))) = 2
	if eq == 0 {
		goto gs
	}
	q6 = eq
gt:
	*(*int64)(unsafe.Add(a, uint32(jE+8)+16)) = q6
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Rc
	jF = b + 2256
	aR = *(*float64)(unsafe.Add(a, uint32(jF)))
	q7 = *(*int64)(unsafe.Add(a, uint32(jF)+8))
	q8 = q7 + -1
	if 3 < uint64(q8) {
		goto aA
	}
	switch base.I32_wrap_i64(q8) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto gu
	}
	q9 = base.I64_reinterpret_f64(aR)
	if 18444492273895866367 < uint64(q9) {
		goto gv
	}
	ra = q9
gw:
	er = ra
bM:
	B8 = *(*int32)(unsafe.Add(a, _consts[146]))
	jJ = B8 + bD
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 3
	if er == 0 {
		goto gx
	}
	rc = er
gy:
	*(*int64)(unsafe.Add(a, uint32(jJ+16)+16)) = rc
	*(*int32)(unsafe.Add(a, uint32(dh))) = 3
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = bu
	rd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = rd
	re = 4647327787353374720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = re
	rf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = rf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = base.F64_convert_i32_u(bD)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = rd
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Rd
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = rf
	Fn240(m, b+13576, b+2240, b+2224, b+2208, b+2192)
	a = m.M
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = rh
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = ar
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ar
	Fn751(m, b+13496, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	Ca = m.ExcPending
	if Ca != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Rf
	Fn1999(m, b+2112)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	goto b
fv:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	iU = base.I32_wrap_i64(pN)
	if iU&-129 != 67 {
		goto gz
	}
	if iT&-129 == 67 {
		PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
		*(*int64)(unsafe.Add(a, uint32(a3)+24)) = PN
		PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
		*(*int64)(unsafe.Add(a, uint32(a3)+16)) = PO
		PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
		*(*int64)(unsafe.Add(a, uint32(a3))) = PP
		PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = PQ
		A5 = Fn2093(m, a3+16, a3)
		a = m.M
		c8 = A5
		goto aq
	}
gz:
	if iU != iT {
		c8 = 0
		goto aq
	}
	adK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	adL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	c8 = base.B2i32(base.I32_trunc_sat_f64_u(adK) == base.I32_trunc_sat_f64_u(adL))
	goto aq
gA:
	if ak&-129 == 67 {
		goto gc
	}
	qI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = qI
	qJ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = qJ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = QR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = qI
	Fn1301(m, b+14696, b+8000, b+7984)
	a = m.M
	BL = m.ExcPending
	if BL != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = qL
	qM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = qM
	qN = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = qN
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = QT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = qM
	Fn1301(m, b+14584, b+7968, b+7952)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = QV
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	adW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	dd = base.I32_trunc_sat_f64_u(adW)
	jk = 2
	jl = *(*int32)(unsafe.Add(a, _consts[146]))
	fh = jl + dd
	BD = *(*int32)(unsafe.Add(a, uint32(fh)))
	if uint32(BD) <= uint32(jk) {
		goto gB
	}
	BE = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if uint32(jk) < uint32(BE) {
		goto gC
	}
gB:
	qy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = qy
u:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qA
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QG
	if base.I32_wrap_i64(qA) != 0 {
		goto gD
	}
	qB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = qB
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = base.F64_convert_i32_u(dd)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = qB
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = QH
	Fn1095(m, b+14760, b+7760, 2)
	a = m.M
	BG = m.ExcPending
	if BG != 0 {
		goto a
	}
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QJ
gD:
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = qD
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	jm = 3
	jn = *(*int32)(unsafe.Add(a, _consts[146]))
	fi = jn + dd
	BH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if uint32(BH) <= uint32(jm) {
		goto gE
	}
	BI = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if uint32(jm) < uint32(BI) {
		goto gF
	}
gE:
	qE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = qE
v:
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qG
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QK
	if base.I32_wrap_i64(qG) != 0 {
		goto gG
	}
	qH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = qH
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = base.F64_convert_i32_u(dd)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = qH
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = QL
	Fn1095(m, b+14648, b+7744, 3)
	a = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = QN
gG:
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = QP
	goto av
bD:
	if ak != 72 {
		goto gA
	}
	goto bE
fw:
	Bg = base.B2i32(ak&-129 != 67)
	if ak&-129 != 67 {
		goto gH
	}
	pZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = pZ
	p0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = p0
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = Qb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = pZ
	Fn697(m, b+15112, b+8064, b+8048)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Qd
gI:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = Ql
	Bj = m.G0
	a5 = Bj - 32
	m.G0 = a5
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
	if p3 != 1 {
		goto gJ
	}
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
	adS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
	adT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[767])))
	da = base.B2i32(Qm == 1) & base.F64_eq(adS, adT)
aB:
	m.G0 = a5 + 32
	if da != 0 {
		goto bD
	}
	if ak&-129 != 67 {
		goto gK
	}
	p4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = p4
	p5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = p5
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = Qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = p4
	Fn697(m, b+15000, b+7840, b+7824)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qu
	goto bF
fy:
	A8 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	bJ = *(*int64)(unsafe.Add(a, uint32(iX+A8+0)))
	if bJ == 0 {
		pP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = pP
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = pP
		goto s
	}
	if !(18444492273895866367 < uint64(bJ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = bJ
		goto s
	}
	if bJ&4398046511104 != 0 {
		Fn1982(m, b+15160, bJ)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = int64(uint64(bJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bJ))
	goto s
fA:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	iZ = base.I32_wrap_i64(pU)
	if iZ&-129 != 67 {
		goto gL
	}
	if iY&-129 == 67 {
		P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
		*(*int64)(unsafe.Add(a, uint32(a4)+24)) = P0
		P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
		*(*int64)(unsafe.Add(a, uint32(a4)+16)) = P1
		P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
		*(*int64)(unsafe.Add(a, uint32(a4))) = P2
		P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = P3
		Bb = Fn2093(m, a4+16, a4)
		a = m.M
		c9 = Bb
		goto ar
	}
gL:
	if iZ != iY {
		c9 = 0
		goto ar
	}
	adP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	adQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	c9 = base.B2i32(base.I32_trunc_sat_f64_u(adP) == base.I32_trunc_sat_f64_u(adQ))
	goto ar
fC:
	Be = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	bK = *(*int64)(unsafe.Add(a, uint32(i2+Be+0)))
	if bK == 0 {
		pW = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = pW
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = pW
		goto t
	}
	if !(18444492273895866367 < uint64(bK)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = bK
		goto t
	}
	if bK&4398046511104 != 0 {
		Fn1982(m, b+15048, bK)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = int64(uint64(bK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bK))
	goto t
gH:
	p1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = p1
	p2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = p2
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = Qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = p1
	Fn1301(m, b+15080, b+8096, b+8080)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Qh
	goto gI
gJ:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
	i4 = base.I32_wrap_i64(p3)
	if i4&-129 != 67 {
		goto gM
	}
	if i3&-129 == 67 {
		Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
		*(*int64)(unsafe.Add(a, uint32(a5)+24)) = Qn
		Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
		*(*int64)(unsafe.Add(a, uint32(a5)+16)) = Qo
		Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767])))
		*(*int64)(unsafe.Add(a, uint32(a5))) = Qp
		Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = Qq
		Bk = Fn2093(m, a5+16, a5)
		a = m.M
		da = Bk
		goto aB
	}
gM:
	if i4 != i3 {
		da = 0
		goto aB
	}
	adU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
	adV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[767])))
	da = base.B2i32(base.I32_trunc_sat_f64_u(adU) == base.I32_trunc_sat_f64_u(adV))
	goto aB
gK:
	p6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = p6
	p7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = p7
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = Qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = p6
	Fn1301(m, b+14968, b+7872, b+7856)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qy
	goto bF
fE:
	Bp = Fn2003(m, i7, i5)
	a = m.M
	bC = Bp
	goto fF
as:
	em = qb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aM)) | -2251799813685248
	goto bG
fG:
	if base.F64_ge(aM, float64(0)) == 0 {
		goto gN
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		goto as
	}
gN:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	ja = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
gO:
	em = base.I64_extend_i32_u(ja) | -2212217395085312
	goto bG
fH:
	qe = 9221120237041090560
	goto fI
bN:
	Bq = 0
	i8 = Fn1981(m, Bq, 4)
	a = m.M
	Br = *(*int32)(unsafe.Add(a, _consts[146]))
	fe = i8 + Br
	qf = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = qf
	*(*int32)(unsafe.Add(a, uint32(fe))) = base.F64_lt(aM, float64(0))
	if uint64(qf) < 4294967296 {
		goto gP
	}
	i9 = 2
gQ:
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = i9
	ja = i8
	goto gO
gP:
	i9 = 1
	goto gQ
fJ:
	qg = -2243003720663040
	goto fK
at:
	en = qh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aN)) | -2251799813685248
	goto bH
fL:
	if base.F64_ge(aN, float64(0)) == 0 {
		goto gR
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		goto at
	}
gR:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	je = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
gS:
	en = base.I64_extend_i32_u(je) | -2212217395085312
	goto bH
fM:
	qk = 9221120237041090560
	goto fN
bO:
	Bu = 0
	jc = Fn1981(m, Bu, 4)
	a = m.M
	Bv = *(*int32)(unsafe.Add(a, _consts[146]))
	ff = jc + Bv
	ql = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(ff)+8)) = ql
	*(*int32)(unsafe.Add(a, uint32(ff))) = base.F64_lt(aN, float64(0))
	if uint64(ql) < 4294967296 {
		goto gT
	}
	jd = 2
gU:
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = jd
	je = jc
	goto gS
gT:
	jd = 1
	goto gU
fO:
	qm = -2243003720663040
	goto fP
au:
	eo = qn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aO)) | -2251799813685248
	goto bI
fQ:
	if base.F64_ge(aO, float64(0)) == 0 {
		goto gV
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		goto au
	}
gV:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	ji = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
gW:
	eo = base.I64_extend_i32_u(ji) | -2212217395085312
	goto bI
fR:
	qq = 9221120237041090560
	goto fS
bP:
	Bx = 0
	jg = Fn1981(m, Bx, 4)
	a = m.M
	By = *(*int32)(unsafe.Add(a, _consts[146]))
	fg = jg + By
	qr = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = qr
	*(*int32)(unsafe.Add(a, uint32(fg))) = base.F64_lt(aO, float64(0))
	if uint64(qr) < 4294967296 {
		goto gX
	}
	jh = 2
gY:
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = jh
	ji = jg
	goto gW
gX:
	jh = 1
	goto gY
fT:
	qs = -2243003720663040
	goto fU
gC:
	BF = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	bL = *(*int64)(unsafe.Add(a, uint32(jl+BF+16)))
	if bL == 0 {
		qz = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = qz
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = qz
		goto u
	}
	if !(18444492273895866367 < uint64(bL)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = bL
		goto u
	}
	if bL&4398046511104 != 0 {
		Fn1982(m, b+14776, bL)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = int64(uint64(bL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bL))
	goto u
gF:
	BJ = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	bM = *(*int64)(unsafe.Add(a, uint32(jn+BJ+24)))
	if bM == 0 {
		qF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = qF
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = qF
		goto v
	}
	if !(18444492273895866367 < uint64(bM)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = bM
		goto v
	}
	if bM&4398046511104 != 0 {
		Fn1982(m, b+14664, bM)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = int64(uint64(bM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bM))
	goto v
gd:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
	jp = base.I32_wrap_i64(qP)
	if jp&-129 != 67 {
		goto gZ
	}
	if jo&-129 == 67 {
		Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
		*(*int64)(unsafe.Add(a, uint32(a6)+24)) = Q0
		Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
		*(*int64)(unsafe.Add(a, uint32(a6)+16)) = Q1
		Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695])))
		*(*int64)(unsafe.Add(a, uint32(a6))) = Q2
		Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = Q3
		BO = Fn2093(m, a6+16, a6)
		a = m.M
		de = BO
		goto aw
	}
gZ:
	if jp != jo {
		de = 0
		goto aw
	}
	ad0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
	ad1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[695])))
	de = base.B2i32(base.I32_trunc_sat_f64_u(ad0) == base.I32_trunc_sat_f64_u(ad1))
	goto aw
ge:
	if ak != 72 {
		goto g0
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	ad2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	jK = base.I32_trunc_sat_f64_u(ad2)
	jL = 5
	jM = *(*int32)(unsafe.Add(a, _consts[146]))
	fo = jM + jK
	Cc = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(Cc) <= uint32(jL) {
		goto g1
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if uint32(jL) < uint32(Cd) {
		goto g2
	}
g1:
	ri = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = ri
w:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rk
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rg
	if base.I32_wrap_i64(rk) != 0 {
		goto g3
	}
	rl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = rl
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = base.F64_convert_i32_u(jK)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = rl
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Rh
	Fn1095(m, b+13416, b+5760, 5)
	a = m.M
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rj
g3:
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	ad3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	b5 = base.I32_trunc_sat_f64_u(ad3)
	jN = 2
	jO = *(*int32)(unsafe.Add(a, _consts[146]))
	fp = jO + b5
	Cg = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(Cg) <= uint32(jN) {
		goto g4
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if uint32(jN) < uint32(Ch) {
		goto g5
	}
g4:
	ro = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = ro
x:
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rq
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rk
	if base.I32_wrap_i64(rq) != 0 {
		goto g6
	}
	rr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = rr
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = base.F64_convert_i32_u(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = rr
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = Rl
	Fn1095(m, b+13304, b+5744, 2)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rn
g6:
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rs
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	jP = 3
	jQ = *(*int32)(unsafe.Add(a, _consts[146]))
	fq = jQ + b5
	Ck = *(*int32)(unsafe.Add(a, uint32(fq)))
	if uint32(Ck) <= uint32(jP) {
		goto g7
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	if uint32(jP) < uint32(Cl) {
		goto g8
	}
g7:
	ru = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = ru
y:
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rw
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Ro
	if base.I32_wrap_i64(rw) != 0 {
		goto g9
	}
	rx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = rx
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = base.F64_convert_i32_u(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = rx
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = Rp
	Fn1095(m, b+13192, b+5728, 3)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rr
g9:
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ry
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	jR = 4
	jS = *(*int32)(unsafe.Add(a, _consts[146]))
	fr = jS + b5
	Co = *(*int32)(unsafe.Add(a, uint32(fr)))
	if uint32(Co) <= uint32(jR) {
		goto ha
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	if uint32(jR) < uint32(Cp) {
		goto hb
	}
ha:
	rA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = rA
z:
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rC
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rs
	if base.I32_wrap_i64(rC) != 0 {
		goto hc
	}
	rD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = rD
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = base.F64_convert_i32_u(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = rD
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = Rt
	Fn1095(m, b+13080, b+5712, 4)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Rv
hc:
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Rx
bQ:
	r2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = r2
	r3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = r3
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = r3
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = RZ
	CA = m.G0
	a7 = CA - 32
	m.G0 = a7
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827])))
	if r4 != 1 {
		goto hd
	}
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	ad4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
	ad5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	di = base.B2i32(R0 == 1) & base.F64_eq(ad4, ad5)
aC:
	m.G0 = a7 + 32
	if di == 0 {
		goto he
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	jW = int32(*(*uint8)(unsafe.Add(a, _consts[441])))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[172]))))
	fs = jW * 12
	dj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[173])))
	CC = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[174])))
	if uint32(CC) <= uint32(dj) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[173]))) = dj + jX
	CD = *(*int32)(unsafe.Add(a, _consts[175]))
	CE = 72
	*(*uint8)(unsafe.Add(a, uint32(CD+int32(uint32(dj)>>4)))) = uint8(CE)
	co = dj
hg:
	CG = 0
	jY = *(*int32)(unsafe.Add(a, _consts[146]))
	dk = jY + co
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = CG
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 4
	jZ = co + 16
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = jZ
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	base.MemoryFill(m, jY+jZ, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+co))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(co)
hh:
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = SA
	if ak != 72 {
		goto hi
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	aea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	j7 = base.I32_trunc_sat_f64_u(aea)
	j8 = 4
	j9 = *(*int32)(unsafe.Add(a, _consts[146]))
	fv = j9 + j7
	CT = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(CT) <= uint32(j8) {
		goto hj
	}
	CU = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if uint32(j8) < uint32(CU) {
		goto hk
	}
hj:
	sl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = sl
A:
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sn
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = SB
	if base.I32_wrap_i64(sn) != 0 {
		goto hl
	}
	so = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = so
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = base.F64_convert_i32_u(j7)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = so
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = SC
	Fn1095(m, b+12728, b+5440, 4)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = SE
hl:
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = SG
bR:
	st = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = st
	su = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = su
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = st
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = su
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = SQ
	CZ = m.G0
	a8 = CZ - 32
	m.G0 = a8
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	if sv != 1 {
		goto hm
	}
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844])))
	aeb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	aec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[843])))
	dl = base.B2i32(SR == 1) & base.F64_eq(aeb, aec)
aD:
	m.G0 = a8 + 32
	if dl == 0 {
		goto hn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 0
ho:
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Tr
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ts = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = Tt
	Fn2110(m, b+12392, b+5232, 101296, 1200816)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sM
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Tu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = Tv
	Fn2110(m, b+12376, b+5216, 101272, 1200888)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sO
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Tw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = Tx
	Fn2110(m, b+12360, b+5200, 88680, 1200960)
	a = m.M
	Df = m.ExcPending
	if Df != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sQ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ty = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = Tz
	Fn2110(m, b+12344, b+5184, 101184, 1201032)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sS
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = TB
	Fn2110(m, b+12328, b+5168, 89512, 1201104)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = sU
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = TD
	Fn2110(m, b+12312, b+5152, 103376, 1201176)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = sW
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = TF
	Fn2110(m, b+12296, b+5136, 74728, 1201248)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = sY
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = TH
	Fn2110(m, b+12280, b+5120, 89424, 1201320)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s0
	s2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = s2
	s3 = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = s3
	s4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = s4
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = cg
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = cg
	Fn1134(m, b+15920, b+5104, b+5088, b+5072)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	TI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(l2)))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = TL
	Fn2110(m, b+12216, b+5056, 88680, 1201392)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = s6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = s5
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = TN
	Fn2110(m, b+12200, b+5040, 101272, 1201464)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = s8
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = s8
	Fn2110(m, b+12184, b+5024, 90312, 1201536)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = s9
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = TO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = 4611686018427387904
	ta = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = ta
	if s9 != ta {
		goto hp
	}
	aeh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if base.F64_lt(aeh, float64(2)) != 0 {
		goto bS
	}
hq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 0
hr:
	te = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = te
	tf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = tf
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = T5
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = T8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = te
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = tf
	Fn420(m, b+15904, l1, b+4944, b+4928, b+4912, b+4896, b+4880)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	DL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if DL != 0 {
		goto hs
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4681936565105065984
	goto bJ
gg:
	if g6 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Ra
	fj = b + 2304
	g7 = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	if g7 != 1 {
		goto ht
	}
	xD = *(*float64)(unsafe.Add(a, uint32(fj)))
	xE = float64(0)
	df = base.F64_gt(xD, xE) | base.F64_lt(xD, xE)
aE:
	if df != 0 {
		goto bJ
	}
	goto ax
ht:
	hD = *(*float64)(unsafe.Add(a, uint32(fj)))
	if g7&-129 == 67 {
		BT = 0
		BU = *(*int32)(unsafe.Add(a, _consts[146]))
		BV = *(*int32)(unsafe.Add(a, uint32(BU+base.I32_trunc_sat_f64_u(hD))))
		df = base.B2i32(BV != BT)
		goto aE
	}
	if g7 == 4 {
		df = base.F64_ne(hD, float64(0))
		goto aE
	}
	df = base.B2i32(base.I32_trunc_sat_f64_u(hD) != 0)
	goto aE
gh:
	BY = Fn2003(m, ju, js)
	a = m.M
	bD = BY
	goto gi
ay:
	ep = qT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aP)) | -2251799813685248
	goto bK
gj:
	if base.F64_ge(aP, float64(0)) == 0 {
		goto hu
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		goto ay
	}
hu:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	jy = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
hv:
	ep = base.I64_extend_i32_u(jy) | -2212217395085312
	goto bK
gk:
	qW = 9221120237041090560
	goto gl
bT:
	BZ = 0
	jw = Fn1981(m, BZ, 4)
	a = m.M
	B0 = *(*int32)(unsafe.Add(a, _consts[146]))
	fl = jw + B0
	qX = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = qX
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.F64_lt(aP, float64(0))
	if uint64(qX) < 4294967296 {
		goto hw
	}
	jx = 2
hx:
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = jx
	jy = jw
	goto hv
hw:
	jx = 1
	goto hx
gm:
	qY = -2243003720663040
	goto gn
az:
	eq = q1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aQ)) | -2251799813685248
	goto bL
gp:
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto hy
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		goto az
	}
hy:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	jD = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
hz:
	eq = base.I64_extend_i32_u(jD) | -2212217395085312
	goto bL
gq:
	q4 = 9221120237041090560
	goto gr
bU:
	B3 = 0
	jB = Fn1981(m, B3, 4)
	a = m.M
	B4 = *(*int32)(unsafe.Add(a, _consts[146]))
	fm = jB + B4
	q5 = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(fm)+8)) = q5
	*(*int32)(unsafe.Add(a, uint32(fm))) = base.F64_lt(aQ, float64(0))
	if uint64(q5) < 4294967296 {
		goto hA
	}
	jC = 2
hB:
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = jC
	jD = jB
	goto hz
hA:
	jC = 1
	goto hB
gs:
	q6 = -2243003720663040
	goto gt
aA:
	er = q7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aR)) | -2251799813685248
	goto bM
gu:
	if base.F64_ge(aR, float64(0)) == 0 {
		goto hC
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		goto aA
	}
hC:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto bV
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto bV
	}
	jI = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
hD:
	er = base.I64_extend_i32_u(jI) | -2212217395085312
	goto bM
gv:
	ra = 9221120237041090560
	goto gw
bV:
	B6 = 0
	jG = Fn1981(m, B6, 4)
	a = m.M
	B7 = *(*int32)(unsafe.Add(a, _consts[146]))
	fn = jG + B7
	rb = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(fn)+8)) = rb
	*(*int32)(unsafe.Add(a, uint32(fn))) = base.F64_lt(aR, float64(0))
	if uint64(rb) < 4294967296 {
		goto hE
	}
	jH = 2
hF:
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = jH
	jI = jG
	goto hD
hE:
	jH = 1
	goto hF
gx:
	rc = -2243003720663040
	goto gy
g0:
	jT = ak & -129
	if jT != 67 {
		goto hG
	}
	rE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = rE
	rF = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = rF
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = Rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = rE
	Fn697(m, b+13384, b+5984, b+5968)
	a = m.M
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RB
hH:
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = RH
	if jT != 67 {
		goto hI
	}
	rI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = rI
	rJ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = rJ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = RJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = rI
	Fn697(m, b+13272, b+5856, b+5840)
	a = m.M
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rK
	rM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = rM
	rN = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = rN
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = RL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = rM
	Fn697(m, b+13160, b+5824, b+5808)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rO
	rQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = rQ
	rR = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = rR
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = RN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = rQ
	Fn697(m, b+13048, b+5792, b+5776)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RP
	goto bQ
g2:
	Ce = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	bN = *(*int64)(unsafe.Add(a, uint32(jM+Ce+40)))
	if bN == 0 {
		rj = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = rj
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = rj
		goto w
	}
	if !(18444492273895866367 < uint64(bN)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = bN
		goto w
	}
	if bN&4398046511104 != 0 {
		Fn1982(m, b+13432, bN)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = int64(uint64(bN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bN))
	goto w
g5:
	Ci = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	bO = *(*int64)(unsafe.Add(a, uint32(jO+Ci+16)))
	if bO == 0 {
		rp = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = rp
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = rp
		goto x
	}
	if !(18444492273895866367 < uint64(bO)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = bO
		goto x
	}
	if bO&4398046511104 != 0 {
		Fn1982(m, b+13320, bO)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = int64(uint64(bO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bO))
	goto x
g8:
	Cm = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	bP = *(*int64)(unsafe.Add(a, uint32(jQ+Cm+24)))
	if bP == 0 {
		rv = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = rv
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = rv
		goto y
	}
	if !(18444492273895866367 < uint64(bP)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = bP
		goto y
	}
	if bP&4398046511104 != 0 {
		Fn1982(m, b+13208, bP)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = int64(uint64(bP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bP))
	goto y
hb:
	Cq = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	bQ = *(*int64)(unsafe.Add(a, uint32(jS+Cq+32)))
	if bQ == 0 {
		rB = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = rB
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = rB
		goto z
	}
	if !(18444492273895866367 < uint64(bQ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = bQ
		goto z
	}
	if bQ&4398046511104 != 0 {
		Fn1982(m, b+13096, bQ)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = int64(uint64(bQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bQ))
	goto z
hG:
	rG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = rG
	rH = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = rH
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = RD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = rG
	Fn1301(m, b+13352, b+6016, b+6000)
	a = m.M
	Ct = m.ExcPending
	if Ct != 0 {
		goto a
	}
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RF
	goto hH
hI:
	rS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = rS
	rT = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = rT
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = RR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = rS
	Fn1301(m, b+13240, b+5952, b+5936)
	a = m.M
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rU
	rW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = rW
	rX = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = rX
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = RT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = rW
	Fn1301(m, b+13128, b+5920, b+5904)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rY
	r0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = r0
	r1 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = r1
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = RV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = r0
	Fn1301(m, b+13016, b+5888, b+5872)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RX
	goto bQ
hd:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	jV = base.I32_wrap_i64(r4)
	if jV&-129 != 67 {
		goto hJ
	}
	if jU&-129 == 67 {
		R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827])))
		*(*int64)(unsafe.Add(a, uint32(a7)+24)) = R1
		R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
		*(*int64)(unsafe.Add(a, uint32(a7)+16)) = R2
		R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
		*(*int64)(unsafe.Add(a, uint32(a7))) = R3
		R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = R4
		CB = Fn2093(m, a7+16, a7)
		a = m.M
		di = CB
		goto aC
	}
hJ:
	if jV != jU {
		di = 0
		goto aC
	}
	ad6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
	ad7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	di = base.B2i32(base.I32_trunc_sat_f64_u(ad6) == base.I32_trunc_sat_f64_u(ad7))
	goto aC
he:
	if ak != 72 {
		goto hK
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	ad8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	j0 = base.I32_trunc_sat_f64_u(ad8)
	j1 = 4
	j2 = *(*int32)(unsafe.Add(a, _consts[146]))
	ft = j2 + j0
	CH = *(*int32)(unsafe.Add(a, uint32(ft)))
	if uint32(CH) <= uint32(j1) {
		goto hL
	}
	CI = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if uint32(j1) < uint32(CI) {
		goto hM
	}
hL:
	r5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = r5
B:
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r7
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = R5
	if base.I32_wrap_i64(r7) != 0 {
		goto hN
	}
	r8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = r8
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = base.F64_convert_i32_u(j0)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = r8
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = R6
	Fn1095(m, b+12952, b+5600, 4)
	a = m.M
	CK = m.ExcPending
	if CK != 0 {
		goto a
	}
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = R8
hN:
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Sa
bW:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if j3 != 72 {
		goto hO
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	ad9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	j4 = base.I32_trunc_sat_f64_u(ad9)
	j5 = 2
	j6 = *(*int32)(unsafe.Add(a, _consts[146]))
	fu = j6 + j4
	CN = *(*int32)(unsafe.Add(a, uint32(fu)))
	if uint32(CN) <= uint32(j5) {
		goto hP
	}
	CO = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if uint32(j5) < uint32(CO) {
		goto hQ
	}
hP:
	sd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = sd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = sd
C:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = sf
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Sj
	if base.I32_wrap_i64(sf) != 0 {
		goto hR
	}
	sg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = sg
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = base.F64_convert_i32_u(j4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = sg
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = Sk
	Fn1095(m, b+12840, b+5520, 2)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Sm
hR:
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = So
bX:
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Sy
	goto hh
hf:
	CF = Fn2003(m, jX, 72)
	a = m.M
	co = CF
	goto hg
hK:
	if ak&-129 != 67 {
		goto hS
	}
	r9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = r9
	sa = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = sa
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = Sc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = r9
	Fn697(m, b+12920, b+5632, b+5616)
	a = m.M
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Se
	goto bW
hM:
	CJ = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	bR = *(*int64)(unsafe.Add(a, uint32(j2+CJ+32)))
	if bR == 0 {
		r6 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = r6
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = r6
		goto B
	}
	if !(18444492273895866367 < uint64(bR)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = bR
		goto B
	}
	if bR&4398046511104 != 0 {
		Fn1982(m, b+12968, bR)
		a = m.M
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = int64(uint64(bR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bR))
	goto B
hS:
	sb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = sb
	sc = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = sc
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = Sg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = sb
	Fn1301(m, b+12888, b+5664, b+5648)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Si
	goto bW
hO:
	if j3&-129 != 67 {
		goto hT
	}
	sh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = sh
	si = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = si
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = Sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = si
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = sh
	Fn697(m, b+12808, b+5552, b+5536)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Ss
	goto bX
hQ:
	CP = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	bS = *(*int64)(unsafe.Add(a, uint32(j6+CP+16)))
	if bS == 0 {
		se = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = se
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = se
		goto C
	}
	if !(18444492273895866367 < uint64(bS)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = bS
		goto C
	}
	if bS&4398046511104 != 0 {
		Fn1982(m, b+12856, bS)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = int64(uint64(bS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bS))
	goto C
hT:
	sj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = sj
	sk = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = sk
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = Su
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = sj
	Fn1301(m, b+12776, b+5584, b+5568)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Sw
	goto bX
hi:
	if ak&-129 != 67 {
		goto hU
	}
	sp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = sp
	sq = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = sq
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = SI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = sp
	Fn697(m, b+12696, b+5472, b+5456)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = SK
	goto bR
hk:
	CV = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bT = *(*int64)(unsafe.Add(a, uint32(j9+CV+32)))
	if bT == 0 {
		sm = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = sm
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = sm
		goto A
	}
	if !(18444492273895866367 < uint64(bT)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = bT
		goto A
	}
	if bT&4398046511104 != 0 {
		Fn1982(m, b+12744, bT)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = int64(uint64(bT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bT))
	goto A
hU:
	sr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = sr
	ss = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = ss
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = SM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = sr
	Fn1301(m, b+12664, b+5504, b+5488)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = SO
	goto bR
hm:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[844])))
	kb = base.I32_wrap_i64(sv)
	if kb&-129 != 67 {
		goto hV
	}
	if ka&-129 == 67 {
		SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
		*(*int64)(unsafe.Add(a, uint32(a8)+24)) = SS
		ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
		*(*int64)(unsafe.Add(a, uint32(a8)+16)) = ST
		SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843])))
		*(*int64)(unsafe.Add(a, uint32(a8))) = SU
		SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844])))
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = SV
		C0 = Fn2093(m, a8+16, a8)
		a = m.M
		dl = C0
		goto aD
	}
hV:
	if kb != ka {
		dl = 0
		goto aD
	}
	aed = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	aee = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[843])))
	dl = base.B2i32(base.I32_trunc_sat_f64_u(aed) == base.I32_trunc_sat_f64_u(aee))
	goto aD
hn:
	if ak != 72 {
		goto hW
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	aef = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	kc = base.I32_trunc_sat_f64_u(aef)
	kd = 4
	ke = *(*int32)(unsafe.Add(a, _consts[146]))
	fw = ke + kc
	C1 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(C1) <= uint32(kd) {
		goto hX
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	if uint32(kd) < uint32(C2) {
		goto hY
	}
hX:
	sw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = sw
D:
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sy
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = SW
	if base.I32_wrap_i64(sy) != 0 {
		goto hZ
	}
	sz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = sz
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = base.F64_convert_i32_u(kc)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = sz
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = SX
	Fn1095(m, b+12600, b+5328, 4)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
	SY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = SZ
hZ:
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = S1
bY:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if kf != 72 {
		goto h0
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	aeg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	kg = base.I32_trunc_sat_f64_u(aeg)
	kh = 3
	ki = *(*int32)(unsafe.Add(a, _consts[146]))
	fx = ki + kg
	C7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if uint32(C7) <= uint32(kh) {
		goto h1
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if uint32(kh) < uint32(C8) {
		goto h2
	}
h1:
	sE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = sE
E:
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = sG
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Ta
	if base.I32_wrap_i64(sG) != 0 {
		goto h3
	}
	sH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = sH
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = base.F64_convert_i32_u(kg)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = sH
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = Tb
	Fn1095(m, b+12488, b+5248, 3)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Td
h3:
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Tf
bZ:
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Tp
	goto ho
hW:
	if ak&-129 != 67 {
		goto h4
	}
	sA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = sA
	sB = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = sB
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = S3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = sA
	Fn697(m, b+12568, b+5360, b+5344)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = S5
	goto bY
hY:
	C3 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(ke+C3+32)))
	if bU == 0 {
		sx = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = sx
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = sx
		goto D
	}
	if !(18444492273895866367 < uint64(bU)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = bU
		goto D
	}
	if bU&4398046511104 != 0 {
		Fn1982(m, b+12616, bU)
		a = m.M
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = int64(uint64(bU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bU))
	goto D
h4:
	sC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = sC
	sD = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = sD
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = S7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = sC
	Fn1301(m, b+12536, b+5392, b+5376)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = S9
	goto bY
h0:
	if kf&-129 != 67 {
		goto h5
	}
	sI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = sI
	sJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = sJ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = Th
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = sJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = sI
	Fn697(m, b+12456, b+5280, b+5264)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Tj
	goto bZ
h2:
	C9 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	bV = *(*int64)(unsafe.Add(a, uint32(ki+C9+24)))
	if bV == 0 {
		sF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = sF
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = sF
		goto E
	}
	if !(18444492273895866367 < uint64(bV)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = bV
		goto E
	}
	if bV&4398046511104 != 0 {
		Fn1982(m, b+12504, bV)
		a = m.M
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = int64(uint64(bV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bV))
	goto E
h5:
	sK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = sK
	sL = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = sL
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = Tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = sK
	Fn1301(m, b+12424, b+5312, b+5296)
	a = m.M
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Tn
	goto bZ
bS:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn316(m, b+15872)
	a = m.M
	Dr = m.ExcPending
	if Dr != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn316(m, b+15856)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Dt = 2
	kj = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(kj<<1)+uint32(_consts[172]))))
	fy = kj * 12
	dm = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[173])))
	Du = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[174])))
	if uint32(Du) <= uint32(dm) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[173]))) = dm + kk
	Dv = *(*int32)(unsafe.Add(a, _consts[175]))
	Dw = 7
	*(*uint8)(unsafe.Add(a, uint32(Dv+int32(uint32(dm)>>4)))) = uint8(Dw)
	dn = dm
h7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(dn)
	Dy = 0
	Dz = *(*int32)(unsafe.Add(a, _consts[146]))
	do = Dz + dn
	*(*uint16)(unsafe.Add(a, uint32(do)+2)) = uint16(Dt)
	*(*uint16)(unsafe.Add(a, uint32(do))) = uint16(Dy)
	*(*int64)(unsafe.Add(a, uint32(do)+4)) = 65536
	kl = dn + 16
	km = 2147483647
	if uint32(kl) < uint32(km) {
		goto h8
	}
	kn = km
h9:
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = kn
	aei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	b6 = i + base.I32_trunc_sat_f64_u(aei)
	aej = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b6)+24)) = aej
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(b6)+16)) = uint8(TT)
	aek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*float64)(unsafe.Add(a, uint32(b6)+32)) = aek
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(b6)+17)) = uint8(TU)
	DA = 2
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(DA)
	ko = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1091])))
	if ko != 0 {
		goto ia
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	DB = 0
	DC = m.G0
	a9 = DC - 32
	m.G0 = a9
	DD = *(*int32)(unsafe.Add(a, _consts[146]))
	cp = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[1092])))
	fz = Fn2071(m, cp, cp)
	a = m.M
	kp = cp << 3
	if kp == DB {
		goto ib
	}
	fA = *(*int32)(unsafe.Add(a, _consts[146]))
	DE = *(*int32)(unsafe.Add(a, uint32(fA+fz)+4))
	base.MemoryCopy(m, fA+DE, fA+104808, kp)
ib:
	if cp < 1 {
		goto ic
	}
	DF = 0
	DG = *(*int32)(unsafe.Add(a, _consts[146]))
	fB = 104808
	fC = DF
	fD = DG
id:
	tb = *(*int64)(unsafe.Add(a, uint32(fD+fB)))
	if tb&-8796093022208 != -1618481116086272 {
		kq = fD
		goto ie
	}
	DH = Fn2080(m, base.I32_wrap_i64(tb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(a9)+16)) = base.F64_convert_i32_u(DH)
	tc = 72
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = tc
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = tc
	TV = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	*(*int64)(unsafe.Add(a, uint32(a9))) = TV
	Fn2077(m, fz, fC, a9)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, _consts[146]))
	kq = DI
ie:
	kr = fC + 1
	if cp != kr {
		fB = fB + 8
		fC = kr
		fD = kq
		goto id
	}
ic:
	m.G0 = a9 + 32
	td = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = td
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = base.F64_convert_i32_u(fz)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = TY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = td
	Fn1003(m, b+12152, b+4976, 1060848, b+4960)
	a = m.M
	DJ = m.ExcPending
	if DJ != 0 {
		goto a
	}
ig:
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = T0
	goto hr
hp:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = TS
	Dp = Fn2105(m, b+5008, b+4992)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	if Dp != 1 {
		goto hq
	}
	goto bS
h6:
	Dx = Fn2003(m, kk, 7)
	a = m.M
	dn = Dx
	goto h7
h8:
	kn = kl
	goto h9
ia:
	*(*uint16)(unsafe.Add(a, uint32(b6)+6)) = uint16(ko)
	goto ig
hs:
	tg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = tg
	th = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = th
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = Ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = th
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = tg
	Fn727(m, b+12120, b+4864, 88544, b+4848, 1201608, 1)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Uc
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = Ug
	Fn727(m, b+12088, b+4832, 89560, b+4816, 1201680, 1)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Ui
	al = l3 + 8
	DP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if DP != 0 {
		goto ih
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	goto b
ih:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Uj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = Um
	Fn727(m, b+12072, b+4800, 89512, b+4784, 1201752, 1)
	a = m.M
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	Un = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Uo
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = Uq
	Fn2110(m, b+12056, b+4768, 88800, 1201824)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Us
	DT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if DT != 0 {
		goto ii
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	goto b
ii:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = Uw
	Fn727(m, b+12040, b+4752, 103376, b+4736, 1201896, 1)
	a = m.M
	DV = m.ExcPending
	if DV != 0 {
		goto a
	}
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Uy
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Uz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = UC
	Fn727(m, b+12024, b+4720, 101296, b+4704, 1201968, 1)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	UD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = UE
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	UF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136]))) = UG
	Fn2110(m, b+12008, b+4688, 85840, 1202040)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = tj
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = tj
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = UI
	Fn317(m, b+11992, l1, b+4672, b+4656)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = UK
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if DZ != 0 {
		goto ij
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	goto b
ij:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = UO
	Fn727(m, b+11976, b+4640, 101272, b+4624, 1202112, 1)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = UQ
	tk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = tk
	tl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = tl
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	UR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = UR
	US = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = US
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = tk
	Fn727(m, b+11960, b+4608, 88680, b+4592, 1202184, 1)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	UT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = UY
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	D3 = 3
	ks = int32(*(*uint8)(unsafe.Add(a, _consts[441])))
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(ks<<1)+uint32(_consts[172]))))
	fE = ks * 12
	dp = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[173])))
	D4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[174])))
	if uint32(D4) <= uint32(dp) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[173]))) = dp + kt
	D5 = *(*int32)(unsafe.Add(a, _consts[175]))
	D6 = 7
	*(*uint8)(unsafe.Add(a, uint32(D5+int32(uint32(dp)>>4)))) = uint8(D6)
	dq = dp
il:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = base.F64_convert_i32_u(dq)
	D8 = 0
	D9 = *(*int32)(unsafe.Add(a, _consts[146]))
	dr = D9 + dq
	*(*uint16)(unsafe.Add(a, uint32(dr)+2)) = uint16(D3)
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(D8)
	*(*int64)(unsafe.Add(a, uint32(dr)+4)) = 65536
	ku = dq + 16
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto im
	}
	kw = kv
in:
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = kw
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = U0
	ael = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	ba = i + base.I32_trunc_sat_f64_u(ael)
	aem = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(ba)+24)) = aem
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(ba)+16)) = uint8(U1)
	aen = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(ba)+32)) = aen
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(ba)+17)) = uint8(U2)
	Ea = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+18)) = uint8(Ea)
	*(*int64)(unsafe.Add(a, uint32(ba)+40)) = 4607182418800017408
	Eb = 3
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(Eb)
	b7 = b + 16200
	b8 = b + 16216
	kx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1159])))
	if kx != 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Ec = 0
	Ed = m.G0
	bb = Ed - 32
	m.G0 = bb
	Ee = *(*int32)(unsafe.Add(a, _consts[146]))
	cq = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[1160])))
	fF = Fn2071(m, cq, cq)
	a = m.M
	ky = cq << 3
	if ky == Ec {
		goto ip
	}
	fG = *(*int32)(unsafe.Add(a, _consts[146]))
	Ef = *(*int32)(unsafe.Add(a, uint32(fG+fF)+4))
	base.MemoryCopy(m, fG+Ef, fG+104840, ky)
ip:
	if cq < 1 {
		goto iq
	}
	Eg = 0
	Eh = *(*int32)(unsafe.Add(a, _consts[146]))
	fH = 104840
	fI = Eg
	fJ = Eh
ir:
	tm = *(*int64)(unsafe.Add(a, uint32(fJ+fH)))
	if tm&-8796093022208 != -1618481116086272 {
		kz = fJ
		goto is
	}
	Ei = Fn2080(m, base.I32_wrap_i64(tm))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bb)+16)) = base.F64_convert_i32_u(Ei)
	tn = 72
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = tn
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = tn
	U3 = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(bb))) = U3
	Fn2077(m, fF, fI, bb)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, _consts[146]))
	kz = Ej
is:
	kA = fI + 1
	if cq != kA {
		fH = fH + 8
		fI = kA
		fJ = kz
		goto ir
	}
iq:
	m.G0 = bb + 32
	to = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = to
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = base.F64_convert_i32_u(fF)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = U6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = to
	Fn1003(m, b+11896, b+4576, 1060920, b+4560)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
it:
	El = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if El != 0 {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	goto b
ik:
	D7 = Fn2003(m, kt, 7)
	a = m.M
	dq = D7
	goto il
im:
	kw = ku
	goto in
io:
	*(*uint16)(unsafe.Add(a, uint32(ba)+6)) = uint16(kx)
	goto it
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = Va
	Fn727(m, b+11880, b+4544, 101184, b+4528, 1202256, 1)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	Eo = 0
	kB = *(*int32)(unsafe.Add(a, _consts[243]))
	kC = kB + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = kC
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Vc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Eo
	Ep = *(*int32)(unsafe.Add(a, _consts[270]))
	if kB < Ep {
		kG = kC
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Eq = 0
	kD = *(*int32)(unsafe.Add(a, _consts[243]))
	fK = *(*int32)(unsafe.Add(a, _consts[270]))
	if kD <= fK {
		kE = fK
		goto iv
	}
	fL = fK
iw:
	if fL != 0 {
		goto ix
	}
	cr = 8
iy:
	if cr < kD {
		fL = cr
		goto iw
	}
	*(*int32)(unsafe.Add(a, _consts[270])) = cr
	kE = cr
iv:
	Er = 0
	Es = *(*int32)(unsafe.Add(a, _consts[271]))
	kF = Fn470(m, Es, kE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[271])) = kF
	if kF != 0 {
		goto iz
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Eu = *(*int32)(unsafe.Add(a, _consts[271]))
	kH = Eu + kG*164 + -164
	kI = b + 9172
	if kI == 0 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(kH)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	dw = b8
	dx = b7
	dy = al
	dz = v
	dA = q
	es = p
	dB = o
	dC = k
	dD = i
	eE = l
	dE = j
	k2 = 0
	goto a0
iz:
	Et = *(*int32)(unsafe.Add(a, _consts[243]))
	kG = Et
	goto b0
ix:
	cr = fL << 1
	goto iy
iA:
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	EC = Fn2003(m, kK, 7)
	a = m.M
	dt = EC
	goto f2
f3:
	kN = kL
	goto f4
f5:
	*(*uint16)(unsafe.Add(a, uint32(bc)+6)) = uint16(kO)
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173]))) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175]))) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176]))) = VC
	Fn727(m, b+16112, b+7680, 101184, b+7664, 1152000, 1)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	ET = 0
	kS = *(*int32)(unsafe.Add(a, _consts[243]))
	kT = kS + 1
	*(*int32)(unsafe.Add(a, _consts[243])) = kT
	EU = *(*int32)(unsafe.Add(a, _consts[270]))
	if kS < EU {
		kX = kT
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	EV = 0
	kU = *(*int32)(unsafe.Add(a, _consts[243]))
	fS = *(*int32)(unsafe.Add(a, _consts[270]))
	if kU <= fS {
		kV = fS
		goto iB
	}
	fT = fS
iC:
	if fT != 0 {
		goto iD
	}
	ct = 8
iE:
	if ct < kU {
		fT = ct
		goto iC
	}
	*(*int32)(unsafe.Add(a, _consts[270])) = ct
	kV = ct
iB:
	EW = 0
	EX = *(*int32)(unsafe.Add(a, _consts[271]))
	kW = Fn470(m, EX, kV*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[271])) = kW
	if kW != 0 {
		goto iF
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	EZ = *(*int32)(unsafe.Add(a, _consts[271]))
	kY = EZ + kX*164 + -164
	kZ = b + 9172
	if kZ == 0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(kY)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(kY))) = kZ
	z = dv
	x = b9
	A = ca
	D = q
	B = p
	E = o
	y = k
	w = i
	C = l
	F = j
	l9 = 0
	goto aZ
iF:
	EY = *(*int32)(unsafe.Add(a, _consts[243]))
	kX = EY
	goto b1
iD:
	ct = fT << 1
	goto iE
iG:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fb = *(*int32)(unsafe.Add(a, _consts[271]))
	k8 = Fb + k7*164 + -164
	k9 = b + 9172
	if k9 == 0 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(k8)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	H = dw
	I = dx
	J = dy
	K = dz
	L = dA
	Q = es
	N = dB
	O = dC
	G = dD
	R = eE
	P = dE
	la = 0
	goto a1
dt:
	Fa = *(*int32)(unsafe.Add(a, _consts[243]))
	k7 = Fa
	goto be
dr:
	cu = fW << 1
	goto ds
iH:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fx = 0
	Fy = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = Fy + -1
	Wp = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Wp
	Wq = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Wq
	t0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = t0
	t1 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = t1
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = Ws
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = t1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = t0
	Fn727(m, b+11336, b+4512, 73776, b+4496, 1203120, 1)
	a = m.M
	Fz = m.ExcPending
	if Fz != 0 {
		goto a
	}
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Wu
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185]))) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186]))) = Ww
	Fn2110(m, b+11304, b+4480, 100776, 1203192)
	a = m.M
	FA = m.ExcPending
	if FA != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = g9
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Wx
	if 1 < uint64(g9+-1) {
		goto iI
	}
	xG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	xH = float64(0)
	if base.F64_gt(xG, xH)|base.F64_lt(xG, xH) == 1 {
		goto b2
	}
	cx = b + 15784
aF:
	t2 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = t3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = t3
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189]))) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190]))) = WF
	Fn2110(m, b+11272, b+4432, 101312, 1203336)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = t5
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194]))) = t5
	Fn268(m, b+11256, l1, b+4416)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = t7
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197]))) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198]))) = WH
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1200]))) = WJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1201]))) = t7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1202]))) = t6
	Fn280(m, b+11240, l1, b+4400, b+4384, b+4368)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t9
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1205]))) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1206]))) = WL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1207]))) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1208]))) = t8
	Fn727(m, b+11224, b+4352, 89712, b+4336, 1203408, 1)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = WN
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1211]))) = WO
	WP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1212]))) = WP
	Fn2110(m, b+15888, b+4320, 101184, 1203480)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214]))) = WR
	Fn2110(m, b+11208, b+4304, 88688, 1203552)
	a = m.M
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ua
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = WS
	if base.I32_wrap_i64(ua) != 1 {
		goto iJ
	}
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1217]))) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218]))) = WU
iK:
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = WX
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 1
	aey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_add(aey, float64(-1))
	if base.I32_wrap_i64(ub) != 0 {
		goto iL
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Fn2001(m, 42, 72808)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	goto b
dl:
	lb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	lc = base.I32_wrap_i64(tI)
	if lc&-129 != 67 {
		goto iM
	}
	if lb&-129 == 67 {
		V6 = *(*int64)(unsafe.Add(a, uint32(cv)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+24)) = V6
		V7 = *(*int64)(unsafe.Add(a, uint32(cv)))
		*(*int64)(unsafe.Add(a, uint32(be)+16)) = V7
		V8 = *(*int64)(unsafe.Add(a, uint32(cb)))
		*(*int64)(unsafe.Add(a, uint32(be))) = V8
		V9 = *(*int64)(unsafe.Add(a, uint32(cb)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = V9
		Fg = Fn2093(m, be+16, be)
		a = m.M
		dF = Fg
		goto T
	}
iM:
	if lc != lb {
		dF = 0
		goto T
	}
	aeu = *(*float64)(unsafe.Add(a, uint32(cv)))
	aev = *(*float64)(unsafe.Add(a, uint32(cb)))
	dF = base.B2i32(base.I32_trunc_sat_f64_u(aeu) == base.I32_trunc_sat_f64_u(aev))
	goto T
dm:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = We
	Fn1308(m, b+11752, b+3952)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Wg
	goto dn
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	ld = 72
	le = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le<<1)+uint32(_consts[172]))))
	fX = le * 12
	dG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[173])))
	Fn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[174])))
	if uint32(Fn) <= uint32(dG) {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[173]))) = dG + lf
	Fo = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Fo+int32(uint32(dG)>>4)))) = uint8(ld)
	cw = dG
iO:
	dH = G + cw
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = 2
	tN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1221]))) = tN
	tO = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1222]))) = tO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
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
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = tO
	lg = b + 3904
	aS = *(*float64)(unsafe.Add(a, uint32(lg)))
	tP = *(*int64)(unsafe.Add(a, uint32(lg)+8))
	tQ = tP + -1
	if 3 < uint64(tQ) {
		goto aG
	}
	switch base.I32_wrap_i64(tQ) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto iP
	}
	tR = base.I64_reinterpret_f64(aS)
	if 18444492273895866367 < uint64(tR) {
		goto iQ
	}
	tS = tR
iR:
	et = tS
b3:
	Fs = 0
	Ft = *(*int32)(unsafe.Add(a, _consts[146]))
	lk = Ft + cw
	*(*int32)(unsafe.Add(a, uint32(lk))) = 1
	if et == 0 {
		goto iS
	}
	tU = et
iT:
	*(*int64)(unsafe.Add(a, uint32(lk+Fs)+16)) = tU
	*(*int32)(unsafe.Add(a, uint32(dH))) = 1
	tV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1223]))) = tV
	tW = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1224]))) = tW
	tX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225]))) = tX
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1227]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1228]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1229]))) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230]))) = base.F64_convert_i32_u(cw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = tV
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = Wm
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = tX
	Fn240(m, b+11720, b+3888, b+3872, b+3856, b+3840)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = tZ
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1235]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1236]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1237]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1238]))) = as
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = tZ
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = as
	Fn751(m, b+11640, b+3824, b+3808, b+3792, b+3776)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1239])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1240])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = Wo
	Fn1999(m, b+3760)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	goto b
do:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = Wl
	Fl = Fn2105(m, b+3936, b+3920)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	if Fl != -1 {
		goto S
	}
	goto bd
iN:
	Fp = Fn2003(m, lf, ld)
	a = m.M
	cw = Fp
	goto iO
aG:
	et = tP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aS)) | -2251799813685248
	goto b3
iP:
	if base.F64_ge(aS, float64(0)) == 0 {
		goto iU
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		goto aG
	}
iU:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto b4
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto b4
	}
	lj = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
iV:
	et = base.I64_extend_i32_u(lj) | -2212217395085312
	goto b3
iQ:
	tS = 9221120237041090560
	goto iR
b4:
	Fq = 0
	lh = Fn1981(m, Fq, 4)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[146]))
	fY = lh + Fr
	tT = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = tT
	*(*int32)(unsafe.Add(a, uint32(fY))) = base.F64_lt(aS, float64(0))
	if uint64(tT) < 4294967296 {
		goto iW
	}
	li = 2
iX:
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = li
	lj = lh
	goto iV
iW:
	li = 1
	goto iX
iS:
	tU = -2243003720663040
	goto iT
b2:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1241]))) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1242]))) = WB
	Fn2110(m, b+11288, b+4448, 100760, 1203264)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto a
	}
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = WD
	cx = b + 16128
	goto aF
iI:
	ll = b + 15784
	if g9 == 0 {
		cx = ll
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246]))) = Wz
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245])))
	if ha != 1 {
		goto iY
	}
	xI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246])))
	xJ = float64(0)
	dI = base.F64_gt(xI, xJ) | base.F64_lt(xI, xJ)
aH:
	if dI == 0 {
		cx = ll
		goto aF
	}
	goto b2
iY:
	hE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246])))
	if ha&-129 == 67 {
		FB = 0
		FC = *(*int32)(unsafe.Add(a, _consts[146]))
		FD = *(*int32)(unsafe.Add(a, uint32(FC+base.I32_trunc_sat_f64_u(hE))))
		dI = base.B2i32(FD != FB)
		goto aH
	}
	if ha == 4 {
		dI = base.F64_ne(hE, float64(0))
		goto aH
	}
	dI = base.B2i32(base.I32_trunc_sat_f64_u(hE) != 0)
	goto aH
iJ:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1247]))) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1248]))) = WW
	Fn749(m, b+11192, b+4288)
	a = m.M
	FL = m.ExcPending
	if FL != 0 {
		goto a
	}
	goto iK
iL:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1249]))) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1250]))) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1251]))) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1252]))) = W1
	Fn727(m, b+15768, b+4272, 88688, b+4256, 1203624, 1)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	W2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1253]))) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1254]))) = W3
	Fn2110(m, b+11176, b+4240, 89816, 1203696)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = uc
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = W4
	if base.I32_wrap_i64(uc) != 72 {
		goto iZ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	lm = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	ln = 72
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(lm<<1)+uint32(_consts[172]))))
	fZ = lm * 12
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[173])))
	FP = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[174])))
	if uint32(FP) <= uint32(dJ) {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[173]))) = dJ + lo
	FQ = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(FQ+int32(uint32(dJ)>>4)))) = uint8(ln)
	cy = dJ
i1:
	dK = G + cy
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = cy + 16
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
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
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257]))) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258]))) = W6
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258])))
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257])))
	ue = ud + -1
	if 3 < uint64(ue) {
		goto aI
	}
	switch base.I32_wrap_i64(ue) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto i2
	}
	uf = base.I64_reinterpret_f64(aT)
	if 18444492273895866367 < uint64(uf) {
		goto i3
	}
	ug = uf
i4:
	eu = ug
b5:
	FU = 0
	FV = *(*int32)(unsafe.Add(a, _consts[146]))
	ls = FV + cy
	*(*int32)(unsafe.Add(a, uint32(ls))) = 1
	if eu == 0 {
		goto i5
	}
	ui = eu
i6:
	*(*int64)(unsafe.Add(a, uint32(ls+FU)+16)) = ui
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	uj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1259]))) = uj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260]))) = base.F64_convert_i32_u(cy)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1261]))) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1262]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1263]))) = W9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1264]))) = uj
	Fn669(m, b+11160, b+4144, b+4128)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto a
	}
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Xb
i7:
	FZ = *(*int32)(unsafe.Add(a, _consts[243]))
	lF = FZ
	goto bc
iZ:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ul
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267]))) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268]))) = ul
	Fn2110(m, b+15736, b+4224, 108584, 1266840)
	a = m.M
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = un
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270]))) = un
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1271]))) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1272]))) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1273]))) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1274]))) = Xf
	Fn1300(m, b+11128, b+4208, b+4192, b+4176)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Xh
	goto i7
i0:
	FR = Fn2003(m, lo, ln)
	a = m.M
	cy = FR
	goto i1
aI:
	eu = ud<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aT)) | -2251799813685248
	goto b5
i2:
	if base.F64_ge(aT, float64(0)) == 0 {
		goto i8
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) != 0 {
		goto aI
	}
i8:
	if base.F64_ge(aT, float64(2.251799813685248e+15)) == 0 {
		goto b6
	}
	if base.F64_lt(aT, float64(2.251804108652544e+15)) == 0 {
		goto b6
	}
	lr = base.I32_trunc_sat_f64_u(base.F64_add(aT, float64(-2.251799813685248e+15)))
i9:
	eu = base.I64_extend_i32_u(lr) | -2212217395085312
	goto b5
i3:
	ug = 9221120237041090560
	goto i4
b6:
	FS = 0
	lp = Fn1981(m, FS, 4)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, _consts[146]))
	f0 = lp + FT
	uh = base.I64_trunc_sat_f64_u(base.F64_abs(aT))
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = uh
	*(*int32)(unsafe.Add(a, uint32(f0))) = base.F64_lt(aT, float64(0))
	if uint64(uh) < 4294967296 {
		goto ja
	}
	lq = 2
jb:
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = lq
	lr = lp
	goto i9
ja:
	lq = 1
	goto jb
i5:
	ui = -2243003720663040
	goto i6
dg:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Xq
	Fn749(m, b+11544, b+3712)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	goto dh
di:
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Xw
	Fn727(m, b+11528, b+3696, 88688, b+3680, 1202760, 1)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Xy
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = XA
	Fn2110(m, b+11512, b+3664, 88688, 1202832)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1279])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uq
	hd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1281]))) = hd
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1282]))) = ur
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = up
	cz = b + 3648
	cc = b + 3632
	F8 = m.G0
	bf = F8 - 32
	m.G0 = bf
	us = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	if us != hd {
		goto jc
	}
	XB = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	aeA = *(*float64)(unsafe.Add(a, uint32(cz)))
	aeB = *(*float64)(unsafe.Add(a, uint32(cc)))
	dL = base.B2i32(XB == 1) & base.F64_eq(aeA, aeB)
aJ:
	m.G0 = bf + 32
	if dL == 0 {
		goto b7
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = XH
	Fn2110(m, b+11480, b+3616, 73776, 1202904)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uu
	he = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1285]))) = he
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286]))) = uv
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = uu
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ut
	cA = b + 3600
	cd = b + 3584
	Gb = m.G0
	bg = Gb - 32
	m.G0 = bg
	uw = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	if uw != he {
		goto jd
	}
	XI = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	aeE = *(*float64)(unsafe.Add(a, uint32(cA)))
	aeF = *(*float64)(unsafe.Add(a, uint32(cd)))
	dM = base.B2i32(XI == 1) & base.F64_eq(aeE, aeF)
aK:
	m.G0 = bg + 32
	if dM == 0 {
		goto b7
	}
	ux = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1287]))) = ux
	uy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1288]))) = uy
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = XO
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ux
	Fn727(m, b+11448, b+3568, 73776, b+3552, 1202976, 1)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1289])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1290])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = XQ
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	XR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = XS
	Fn2110(m, b+11416, b+3536, 89456, 1203048)
	a = m.M
	Ge = m.ExcPending
	if Ge != 0 {
		goto a
	}
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1291])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1292])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = XU
	Gf = *(*int32)(unsafe.Add(a, uint32(H)))
	if Gf != 72 {
		goto je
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	ly = 72
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(lx<<1)+uint32(_consts[172]))))
	f1 = lx * 12
	dN = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[173])))
	Gg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[174])))
	if uint32(Gg) <= uint32(dN) {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[173]))) = dN + lz
	Gh = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Gh+int32(uint32(dN)>>4)))) = uint8(ly)
	cB = dN
jg:
	dO = G + cB
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = cB + 16
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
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
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = XW
	lA = b + 3456
	aU = *(*float64)(unsafe.Add(a, uint32(lA)))
	uz = *(*int64)(unsafe.Add(a, uint32(lA)+8))
	uA = uz + -1
	if 3 < uint64(uA) {
		goto aL
	}
	switch base.I32_wrap_i64(uA) {
	default:
	case 1, 2:
		goto aL
	case 3:
		goto jh
	}
	uB = base.I64_reinterpret_f64(aU)
	if 18444492273895866367 < uint64(uB) {
		goto ji
	}
	uC = uB
jj:
	ev = uC
b8:
	Gl = 0
	Gm = *(*int32)(unsafe.Add(a, _consts[146]))
	lE = Gm + cB
	*(*int32)(unsafe.Add(a, uint32(lE))) = 1
	if ev == 0 {
		goto jk
	}
	uE = ev
jl:
	*(*int64)(unsafe.Add(a, uint32(lE+Gl)+16)) = uE
	*(*int32)(unsafe.Add(a, uint32(dO))) = 1
	uF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1293]))) = uF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294]))) = base.F64_convert_i32_u(cB)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = XZ
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = uF
	Fn669(m, b+11400, b+3440, b+3424)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1295])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = X1
jm:
	Gq = 0
	Gr = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = Gr + -2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 3
	U = H
	V = I
	W = J
	X = K
	Y = L
	ab = Q
	T = N
	Z = O
	S = G
	ac = R
	aa = P
	goto R
jc:
	lt = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	lu = base.I32_wrap_i64(us)
	if lu&-129 != 67 {
		goto jn
	}
	if lt&-129 == 67 {
		XC = *(*int64)(unsafe.Add(a, uint32(cz)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+24)) = XC
		XD = *(*int64)(unsafe.Add(a, uint32(cz)))
		*(*int64)(unsafe.Add(a, uint32(bf)+16)) = XD
		XE = *(*int64)(unsafe.Add(a, uint32(cc)))
		*(*int64)(unsafe.Add(a, uint32(bf))) = XE
		XF = *(*int64)(unsafe.Add(a, uint32(cc)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = XF
		F9 = Fn2093(m, bf+16, bf)
		a = m.M
		dL = F9
		goto aJ
	}
jn:
	if lu != lt {
		dL = 0
		goto aJ
	}
	aeC = *(*float64)(unsafe.Add(a, uint32(cz)))
	aeD = *(*float64)(unsafe.Add(a, uint32(cc)))
	dL = base.B2i32(base.I32_trunc_sat_f64_u(aeC) == base.I32_trunc_sat_f64_u(aeD))
	goto aJ
b7:
	Gs = *(*int32)(unsafe.Add(a, _consts[243]))
	lF = Gs + -1
	goto bc
jd:
	lv = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	lw = base.I32_wrap_i64(uw)
	if lw&-129 != 67 {
		goto jo
	}
	if lv&-129 == 67 {
		XJ = *(*int64)(unsafe.Add(a, uint32(cA)+8))
		*(*int64)(unsafe.Add(a, uint32(bg)+24)) = XJ
		XK = *(*int64)(unsafe.Add(a, uint32(cA)))
		*(*int64)(unsafe.Add(a, uint32(bg)+16)) = XK
		XL = *(*int64)(unsafe.Add(a, uint32(cd)))
		*(*int64)(unsafe.Add(a, uint32(bg))) = XL
		XM = *(*int64)(unsafe.Add(a, uint32(cd)+8))
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = XM
		Gc = Fn2093(m, bg+16, bg)
		a = m.M
		dM = Gc
		goto aK
	}
jo:
	if lw != lv {
		dM = 0
		goto aK
	}
	aeG = *(*float64)(unsafe.Add(a, uint32(cA)))
	aeH = *(*float64)(unsafe.Add(a, uint32(cd)))
	dM = base.B2i32(base.I32_trunc_sat_f64_u(aeG) == base.I32_trunc_sat_f64_u(aeH))
	goto aK
je:
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = uH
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = uH
	Fn2110(m, b+11368, b+3520, 108584, 1266768)
	a = m.M
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = hf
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hg
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = X4
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = X5
	Fn1300(m, b+11352, b+3504, b+3488, b+3472)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto a
	}
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = X7
	goto jm
jf:
	Gi = Fn2003(m, lz, ly)
	a = m.M
	cB = Gi
	goto jg
aL:
	ev = uz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aU)) | -2251799813685248
	goto b8
jh:
	if base.F64_ge(aU, float64(0)) == 0 {
		goto jp
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) != 0 {
		goto aL
	}
jp:
	if base.F64_ge(aU, float64(2.251799813685248e+15)) == 0 {
		goto b9
	}
	if base.F64_lt(aU, float64(2.251804108652544e+15)) == 0 {
		goto b9
	}
	lD = base.I32_trunc_sat_f64_u(base.F64_add(aU, float64(-2.251799813685248e+15)))
jq:
	ev = base.I64_extend_i32_u(lD) | -2212217395085312
	goto b8
ji:
	uC = 9221120237041090560
	goto jj
b9:
	Gj = 0
	lB = Fn1981(m, Gj, 4)
	a = m.M
	Gk = *(*int32)(unsafe.Add(a, _consts[146]))
	f2 = lB + Gk
	uD = base.I64_trunc_sat_f64_u(base.F64_abs(aU))
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = uD
	*(*int32)(unsafe.Add(a, uint32(f2))) = base.F64_lt(aU, float64(0))
	if uint64(uD) < 4294967296 {
		goto jr
	}
	lC = 2
js:
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = lC
	lD = lB
	goto jq
jr:
	lC = 1
	goto js
jk:
	uE = -2243003720663040
	goto jl
df:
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
	X8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Yb
	Fn727(m, b+11112, b+3408, 89512, b+3392, 1203768, 1)
	a = m.M
	Gv = m.ExcPending
	if Gv != 0 {
		goto a
	}
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Yc
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Yd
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
	Ye = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Ye
	Yf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Yh
	Fn727(m, b+11096, b+3376, 103376, b+3360, 1203840, 1)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Yi
	Yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Yj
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
	Yk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Yk
	Yl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Ym
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Yn
	Fn727(m, b+11080, b+3344, 101184, b+3328, 1203912, 1)
	a = m.M
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Yp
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
	Yq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Yq
	Yr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Ys
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Yt
	Fn727(m, b+11064, b+3312, 101296, b+3296, 1203984, 1)
	a = m.M
	Gy = m.ExcPending
	if Gy != 0 {
		goto a
	}
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Yv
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
	Yw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Yy
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Yz
	Fn727(m, b+11048, b+3280, 101272, b+3264, 1204056, 1)
	a = m.M
	Gz = m.ExcPending
	if Gz != 0 {
		goto a
	}
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = YA
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = YB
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
	YC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = YC
	YD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = YE
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = YF
	Fn727(m, b+11032, b+3248, 88680, b+3232, 1204128, 1)
	a = m.M
	GA = m.ExcPending
	if GA != 0 {
		goto a
	}
	YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = YG
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = YH
	GB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if GB != 1 {
		goto jt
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
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = YI
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = YJ
	Fn1999(m, b+2384)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	goto b
jt:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if GD == 3 {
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
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = YK
	YL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = YL
	YM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = YO
	YP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = YP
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
	GE = 3
	lG = int32(*(*uint8)(unsafe.Add(a, _consts[441])))
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(lG<<1)+uint32(_consts[172]))))
	f3 = lG * 12
	dP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[173])))
	GF = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[174])))
	if uint32(GF) <= uint32(dP) {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[173]))) = dP + lH
	GG = *(*int32)(unsafe.Add(a, _consts[175]))
	GH = 7
	*(*uint8)(unsafe.Add(a, uint32(GG+int32(uint32(dP)>>4)))) = uint8(GH)
	dQ = dP
jv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314]))) = base.F64_convert_i32_u(dQ)
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[146]))
	dR = GK + dQ
	*(*uint16)(unsafe.Add(a, uint32(dR)+2)) = uint16(GE)
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(GJ)
	*(*int64)(unsafe.Add(a, uint32(dR)+4)) = 65536
	lI = dQ + 16
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto jw
	}
	lK = lJ
jx:
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = lK
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = YQ
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = YR
	aeI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bh = S + base.I32_trunc_sat_f64_u(aeI)
	aeJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(bh)+24)) = aeJ
	YS = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+16)) = uint8(YS)
	aeK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(bh)+32)) = aeK
	YT = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+17)) = uint8(YT)
	GL = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+18)) = uint8(GL)
	*(*int64)(unsafe.Add(a, uint32(bh)+40)) = 0
	GM = 3
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(GM)
	lL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1315])))
	if lL != 0 {
		goto jy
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
	GN = 0
	GO = m.G0
	bi = GO - 32
	m.G0 = bi
	GP = *(*int32)(unsafe.Add(a, _consts[146]))
	cC = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[1316])))
	f4 = Fn2071(m, cC, cC)
	a = m.M
	lM = cC << 3
	if lM == GN {
		goto jz
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[146]))
	GQ = *(*int32)(unsafe.Add(a, uint32(f5+f4)+4))
	base.MemoryCopy(m, f5+GQ, f5+105104, lM)
jz:
	if cC < 1 {
		goto jA
	}
	GR = 0
	GS = *(*int32)(unsafe.Add(a, _consts[146]))
	f6 = 105104
	f7 = GR
	f8 = GS
jB:
	uI = *(*int64)(unsafe.Add(a, uint32(f8+f6)))
	if uI&-8796093022208 != -1618481116086272 {
		lN = f8
		goto jC
	}
	GT = Fn2080(m, base.I32_wrap_i64(uI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bi)+16)) = base.F64_convert_i32_u(GT)
	uJ = 72
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = uJ
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = uJ
	YU = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(bi))) = YU
	Fn2077(m, f4, f7, bi)
	a = m.M
	GU = *(*int32)(unsafe.Add(a, _consts[146]))
	lN = GU
jC:
	lO = f7 + 1
	if cC != lO {
		f6 = f6 + 8
		f7 = lO
		f8 = lN
		goto jB
	}
jA:
	m.G0 = bi + 32
	uK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1317]))) = uK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318]))) = base.F64_convert_i32_u(f4)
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
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = YW
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = YX
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = uK
	Fn1003(m, b+10984, b+3216, 1061208, b+3200)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
jD:
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = YY
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = YZ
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
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Y1
	Fn2110(m, b+10968, b+3184, 89752, 1212336)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = uM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = uM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = uL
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
	GX = 3
	lP = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(lP<<1)+uint32(_consts[172]))))
	f9 = lP * 12
	dS = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[173])))
	GY = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[174])))
	if uint32(GY) <= uint32(dS) {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[173]))) = dS + lQ
	GZ = *(*int32)(unsafe.Add(a, _consts[175]))
	G1 = 72
	*(*uint8)(unsafe.Add(a, uint32(GZ+int32(uint32(dS)>>4)))) = uint8(G1)
	bE = dS
jF:
	lR = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[146]))
	dT = G3 + bE
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = lR
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = GX
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bE + 16
	*(*int32)(unsafe.Add(a, uint32(dT))) = lR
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
	lS = 0
	lT = *(*int32)(unsafe.Add(a, _consts[146]))
	ga = lT + T
	G4 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(G4) <= uint32(lS) {
		goto jG
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(lS) < uint32(G5) {
		goto jH
	}
jG:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = uN
F:
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uP
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Y2
	if base.I32_wrap_i64(uP) != 0 {
		goto jI
	}
	uQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1323]))) = uQ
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
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324]))) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = uQ
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Y3
	Fn1095(m, b+10936, b+3168, 0)
	a = m.M
	G7 = m.ExcPending
	if G7 != 0 {
		goto a
	}
	Y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Y5
jI:
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = uS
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
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = uS
	G8 = 0
	Fn2077(m, bE, G8, b+3152)
	a = m.M
	uT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1327]))) = uT
	uU = 4681884338302746624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1328]))) = uU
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
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uU
	Fn2077(m, bE, 1, b+3136)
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
	aeL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	lU = base.I32_trunc_sat_f64_u(aeL)
	lV = 2
	lW = *(*int32)(unsafe.Add(a, _consts[146]))
	gb = lW + lU
	G9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if uint32(G9) <= uint32(lV) {
		goto jJ
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	if uint32(lV) < uint32(Ha) {
		goto jK
	}
jJ:
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = uV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = uV
G:
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = uX
	Y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Y6
	if base.I32_wrap_i64(uX) != 0 {
		goto jL
	}
	uY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1331]))) = uY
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
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1332]))) = base.F64_convert_i32_u(lU)
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = uY
	Y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1332])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Y7
	Fn1095(m, b+10872, b+3120, 2)
	a = m.M
	Hc = m.ExcPending
	if Hc != 0 {
		goto a
	}
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1333])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Y9
jL:
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = u0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = u0
	Fn2077(m, bE, 2, b+3104)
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
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = base.F64_convert_i32_u(bE)
	Za = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Zb
	Fn2110(m, b+15752, b+3088, 85840, 1212408)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	Zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Zd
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
	Ze = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Zf
	Fn2110(m, b+15720, b+3072, 101272, 1212480)
	a = m.M
	He = m.ExcPending
	if He != 0 {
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
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Zj
	Fn297(m, b+15704, b, b+3056, b+3040)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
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
	Zk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Zl
	Fn2110(m, b+15688, b+3024, 72848, 1212552)
	a = m.M
	Hg = m.ExcPending
	if Hg != 0 {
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
	Zm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Zn
	Fn2110(m, b+15672, b+3008, 99960, 1212624)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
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
	Zo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = Zp
	Fn2110(m, b+15656, b+2992, 88680, 1212696)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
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
	Zq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Zr
	Fn2110(m, b+15640, b+2976, 101312, 1212768)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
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
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Zt
	Fn321(m, b+10840, b+2960)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = u2
	u3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = u3
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = u4
	u5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1339]))) = u5
	u6 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340]))) = u6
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
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Zv
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = u3
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Zz
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = u6
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ZA
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ZC
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ZE
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ZM
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ZN
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ZP
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = u2
	Fn50(m, b+10824, l1, b+2944, b+2928, b+2912, b+2896, b+2880, b+2864, b+2848, b+2832, b+2816, b+2800, b+2784, b+2768, b+2752, b+2736)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u8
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
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = u8
	Fn48(m, b+10776, l1, b+2720)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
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
	ZQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ZR
	Fn2110(m, b+10760, b+2704, 87952, 1212840)
	a = m.M
	Hn = m.ExcPending
	if Hn != 0 {
		goto a
	}
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ZT
	Ho = *(*int32)(unsafe.Add(a, uint32(X)))
	if Ho != 72 {
		goto jM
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
	lX = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	lY = 72
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(lX<<1)+uint32(_consts[172]))))
	gc = lX * 12
	dU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[173])))
	Hp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[174])))
	if uint32(Hp) <= uint32(dU) {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[173]))) = dU + lZ
	Hq = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(Hq+int32(uint32(dU)>>4)))) = uint8(lY)
	cD = dU
jO:
	dV = S + cD
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = cD + 16
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = 2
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
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ZV
	l4 = b + 2624
	aV = *(*float64)(unsafe.Add(a, uint32(l4)))
	u9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	va = u9 + -1
	if 3 < uint64(va) {
		goto aM
	}
	switch base.I32_wrap_i64(va) {
	default:
	case 1, 2:
		goto aM
	case 3:
		goto jP
	}
	vb = base.I64_reinterpret_f64(aV)
	if 18444492273895866367 < uint64(vb) {
		goto jQ
	}
	vc = vb
jR:
	ew = vc
ca:
	Hu = 0
	Hv = *(*int32)(unsafe.Add(a, _consts[146]))
	l8 = Hv + cD
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	if ew == 0 {
		goto jS
	}
	ve = ew
jT:
	*(*int64)(unsafe.Add(a, uint32(l8+Hu)+16)) = ve
	*(*int32)(unsafe.Add(a, uint32(dV))) = 1
	vf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = vf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = base.F64_convert_i32_u(cD)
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
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ZW
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ZY
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = vf
	Fn669(m, b+10744, b+2608, b+2592)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ZZ
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Z0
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
ju:
	GI = Fn2003(m, lH, 7)
	a = m.M
	dQ = GI
	goto jv
jw:
	lK = lI
	goto jx
jy:
	*(*uint16)(unsafe.Add(a, uint32(bh)+6)) = uint16(lL)
	goto jD
jE:
	G2 = Fn2003(m, lQ, 72)
	a = m.M
	bE = G2
	goto jF
jH:
	G6 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(lT+G6+0)))
	if bW == 0 {
		uO = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = uO
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = uO
		goto F
	}
	if !(18444492273895866367 < uint64(bW)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = bW
		goto F
	}
	if bW&4398046511104 != 0 {
		Fn1982(m, b+10952, bW)
		a = m.M
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = int64(uint64(bW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bW))
	goto F
jK:
	Hb = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	bX = *(*int64)(unsafe.Add(a, uint32(lW+Hb+16)))
	if bX == 0 {
		uW = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = uW
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = uW
		goto G
	}
	if !(18444492273895866367 < uint64(bX)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = bX
		goto G
	}
	if bX&4398046511104 != 0 {
		Fn1982(m, b+10888, bX)
		a = m.M
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = int64(uint64(bX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bX))
	goto G
jM:
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = vh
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
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = vh
	Fn2110(m, b+15592, b+2688, 108584, 1267056)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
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
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Z3
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Z6
	Fn1300(m, b+10712, b+2672, b+2656, b+2640)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Z8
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
jN:
	Hr = Fn2003(m, lZ, lY)
	a = m.M
	cD = Hr
	goto jO
aM:
	ew = u9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aV)) | -2251799813685248
	goto ca
jP:
	if base.F64_ge(aV, float64(0)) == 0 {
		goto jU
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) != 0 {
		goto aM
	}
jU:
	if base.F64_ge(aV, float64(2.251799813685248e+15)) == 0 {
		goto cb
	}
	if base.F64_lt(aV, float64(2.251804108652544e+15)) == 0 {
		goto cb
	}
	l7 = base.I32_trunc_sat_f64_u(base.F64_add(aV, float64(-2.251799813685248e+15)))
jV:
	ew = base.I64_extend_i32_u(l7) | -2212217395085312
	goto ca
jQ:
	vc = 9221120237041090560
	goto jR
cb:
	Hs = 0
	l5 = Fn1981(m, Hs, 4)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, _consts[146]))
	gd = l5 + Ht
	vd = base.I64_trunc_sat_f64_u(base.F64_abs(aV))
	*(*int64)(unsafe.Add(a, uint32(gd)+8)) = vd
	*(*int32)(unsafe.Add(a, uint32(gd))) = base.F64_lt(aV, float64(0))
	if uint64(vd) < 4294967296 {
		goto jW
	}
	l6 = 2
jX:
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = l6
	l7 = l5
	goto jV
jW:
	l6 = 1
	goto jX
jS:
	ve = -2243003720663040
	goto jT
cc:
	Jh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Jh != 0 {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	Fn2001(m, 42, 72808)
	a = m.M
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	goto b
c6:
	HY = 0
	HZ = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = HZ + -1
	aaJ = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aaJ
	vG = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = vG
	gg = base.I32_wrap_i64(vG)
	if gg != 33 {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aaK = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351]))) = aaK
	H0 = 0
	aaL = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352]))) = aaL
	H1 = m.G0
	ai = H1 - 48
	m.G0 = ai
	ml = *(*int32)(unsafe.Add(a, _consts[146]))
	aeS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352])))
	gh = ml + base.I32_trunc_sat_f64_u(aeS)
	H2 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if H2 == H0 {
		goto j0
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	if H3 != 0 {
		goto j1
	}
j0:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = vH
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = vH
H:
	vJ = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = vJ
	aaM = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = aaM
	mm = base.I32_wrap_i64(vJ)
	if mm == 33 {
		goto j2
	}
	if mm != 6 {
		goto j3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = 4665131079630323712
cd:
	m.G0 = ai + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355]))) = aaP
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356]))) = aaQ
	mn = 7664
	mo = 6
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355])))
	if vK&-129 == 67 {
		goto j4
	}
	cF = 0
I:
	hF = base.F64_convert_i32_s(cF)
j5:
	*(*int64)(unsafe.Add(a, uint32(z))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hF
	if base.F64_eq(hF, float64(0)) != 0 {
		goto aN
	}
	vL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357]))) = vL
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358]))) = vM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360]))) = vM
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361]))) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362]))) = aaS
	Ic = m.G0
	bk = Ic - 32
	m.G0 = bk
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
	if vN != 1 {
		goto j6
	}
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362])))
	aeV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
	aeW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361])))
	dZ = base.B2i32(aaT == 1) & base.F64_eq(aeV, aeW)
aO:
	m.G0 = bk + 32
	if dZ != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	vO = int64(*(*uint8)(unsafe.Add(a, uint32(y)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1363]))) = vO
	aeZ = *(*float64)(unsafe.Add(a, uint32(y)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364]))) = aeZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365]))) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366]))) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367]))) = aa0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368]))) = vO
	Ie = m.G0
	bl = Ie - 32
	m.G0 = bl
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365])))
	if vP != 1 {
		goto j7
	}
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
	ae0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366])))
	ae1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	d0 = base.B2i32(aa1 == 1) & base.F64_eq(ae0, ae1)
aP:
	m.G0 = bl + 32
	if d0 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369]))) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370]))) = aa7
	Fn2110(m, b+14072, b+7552, 31320, 1199088)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1371])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1372])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aa9
	mt = *(*int32)(unsafe.Add(a, uint32(x)))
	if mt != 33 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1373]))) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374]))) = abb
	Ih = 0
	Ii = m.G0
	aj = Ii - 48
	m.G0 = aj
	mu = *(*int32)(unsafe.Add(a, _consts[146]))
	ae4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374])))
	gl = mu + base.I32_trunc_sat_f64_u(ae4)
	Ij = *(*int32)(unsafe.Add(a, uint32(gl)))
	if Ij == Ih {
		goto j9
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	if Ik != 0 {
		goto ka
	}
j9:
	vQ = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = vQ
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = vQ
J:
	vS = *(*int64)(unsafe.Add(a, uint32(aj)+40))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = vS
	abc = *(*int64)(unsafe.Add(a, uint32(aj)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = abc
	mv = base.I32_wrap_i64(vS)
	if mv == 33 {
		goto kb
	}
	if mv != 6 {
		goto kc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = 4665131079630323712
cf:
	m.G0 = aj + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377]))) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378]))) = abg
	mw = 7648
	mx = 8
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377])))
	if vT&-129 == 67 {
		goto kd
	}
	cG = 0
K:
	hG = base.F64_convert_i32_s(cG)
ke:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hG
	if base.F64_ne(hG, float64(0)) != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379]))) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380]))) = abm
	Fn2110(m, b+14040, b+7504, 344, 1199160)
	a = m.M
	Ip = m.ExcPending
	if Ip != 0 {
		goto a
	}
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383]))) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384]))) = vV
	my = 104736
	mz = 32
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383])))
	if vW&-129 == 67 {
		goto kf
	}
	d1 = 0
aQ:
	if d1 == 0 {
		goto aN
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385]))) = abn
	abo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386]))) = abo
	Fn2110(m, b+14024, b+7472, 101248, 1199232)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390]))) = vY
	abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391]))) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392]))) = abq
	Iu = m.G0
	bm = Iu - 32
	m.G0 = bm
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389])))
	if vZ != 1 {
		goto kg
	}
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392])))
	ae8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
	ae9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391])))
	d2 = base.B2i32(abr == 1) & base.F64_eq(ae8, ae9)
aR:
	m.G0 = bm + 32
	if d2 == 0 {
		goto kh
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Iw != 0 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	Fn2001(m, 42, 72808)
	a = m.M
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	goto b
c8:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	md = base.I32_wrap_i64(vo)
	if md&-129 != 67 {
		goto kj
	}
	if mc&-129 == 67 {
		aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
		*(*int64)(unsafe.Add(a, uint32(bj)+24)) = aaq
		aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
		*(*int64)(unsafe.Add(a, uint32(bj)+16)) = aar
		aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
		*(*int64)(unsafe.Add(a, uint32(bj))) = aas
		aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = aat
		HH = Fn2093(m, bj+16, bj)
		a = m.M
		dW = HH
		goto Q
	}
kj:
	if md != mc {
		dW = 0
		goto Q
	}
	aeO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	aeP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	dW = base.B2i32(base.I32_trunc_sat_f64_u(aeO) == base.I32_trunc_sat_f64_u(aeP))
	goto Q
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1393]))) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1394]))) = aay
	Fn1308(m, b+14360, b+6576)
	a = m.M
	HL = m.ExcPending
	if HL != 0 {
		goto a
	}
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aaA
	goto da
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	me = 72
	mf = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(mf<<1)+uint32(_consts[172]))))
	ge = mf * 12
	dX = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[173])))
	HO = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[174])))
	if uint32(HO) <= uint32(dX) {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[173]))) = dX + mg
	HP = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(HP+int32(uint32(dX)>>4)))) = uint8(me)
	cE = dX
kl:
	dY = w + cE
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = cE + 16
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	*(*int64)(unsafe.Add(a, uint32(dY)+8)) = 2
	vt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = vt
	vu = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = vu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400]))) = vu
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400])))
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399])))
	vw = vv + -1
	if 3 < uint64(vw) {
		goto aS
	}
	switch base.I32_wrap_i64(vw) {
	default:
	case 1, 2:
		goto aS
	case 3:
		goto km
	}
	vx = base.I64_reinterpret_f64(aW)
	if 18444492273895866367 < uint64(vx) {
		goto kn
	}
	vy = vx
ko:
	ex = vy
cg:
	HT = 0
	HU = *(*int32)(unsafe.Add(a, _consts[146]))
	mk = HU + cE
	*(*int32)(unsafe.Add(a, uint32(mk))) = 1
	if ex == 0 {
		goto kp
	}
	vA = ex
kq:
	*(*int64)(unsafe.Add(a, uint32(mk+HT)+16)) = vA
	*(*int32)(unsafe.Add(a, uint32(dY))) = 1
	vB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401]))) = vB
	vC = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402]))) = vC
	vD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403]))) = vD
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1404]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1407]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408]))) = base.F64_convert_i32_u(cE)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1409]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1410]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413]))) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414]))) = vB
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1415]))) = aaG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416]))) = vD
	Fn240(m, b+14328, b+6512, b+6496, b+6480, b+6464)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vF
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1423]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1424]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1425]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1426]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1427]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1428]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1429]))) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430]))) = vE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1431]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1432]))) = at
	Fn751(m, b+14248, b+6448, b+6432, b+6416, b+6400)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aaH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1433])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1434]))) = aaH
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1436]))) = aaI
	Fn1999(m, b+6384)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437]))) = aaC
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438]))) = aaD
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439]))) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440]))) = aaF
	HM = Fn2105(m, b+6560, b+6544)
	a = m.M
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	if HM != -1 {
		goto ba
	}
	goto bb
kk:
	HQ = Fn2003(m, mg, me)
	a = m.M
	cE = HQ
	goto kl
aS:
	ex = vv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aW)) | -2251799813685248
	goto cg
km:
	if base.F64_ge(aW, float64(0)) == 0 {
		goto kr
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) != 0 {
		goto aS
	}
kr:
	if base.F64_ge(aW, float64(2.251799813685248e+15)) == 0 {
		goto ch
	}
	if base.F64_lt(aW, float64(2.251804108652544e+15)) == 0 {
		goto ch
	}
	mj = base.I32_trunc_sat_f64_u(base.F64_add(aW, float64(-2.251799813685248e+15)))
ks:
	ex = base.I64_extend_i32_u(mj) | -2212217395085312
	goto cg
kn:
	vy = 9221120237041090560
	goto ko
ch:
	HR = 0
	mh = Fn1981(m, HR, 4)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, _consts[146]))
	gf = mh + HS
	vz = base.I64_trunc_sat_f64_u(base.F64_abs(aW))
	*(*int64)(unsafe.Add(a, uint32(gf)+8)) = vz
	*(*int32)(unsafe.Add(a, uint32(gf))) = base.F64_lt(aW, float64(0))
	if uint64(vz) < 4294967296 {
		goto kt
	}
	mi = 2
ku:
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = mi
	mj = mh
	goto ks
kt:
	mi = 1
	goto ku
kp:
	vA = -2243003720663040
	goto kq
jZ:
	hF = base.F64_convert_i32_u(base.B2i32(2 < uint32(gg&-5)) & base.B2i32(gg&-129 != 67))
	goto j5
j1:
	H4 = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	bY = *(*int64)(unsafe.Add(a, uint32(ml+H4)))
	if bY == 0 {
		vI = 0
		*(*int64)(unsafe.Add(a, uint32(ai)+40)) = vI
		*(*int64)(unsafe.Add(a, uint32(ai)+32)) = vI
		goto H
	}
	if !(18444492273895866367 < uint64(bY)) {
		*(*int64)(unsafe.Add(a, uint32(ai)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ai)+32)) = bY
		goto H
	}
	if bY&4398046511104 != 0 {
		Fn1982(m, ai+32, bY)
		a = m.M
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = int64(uint64(bY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ai)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bY))
	goto H
j3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = 4665148671816368128
	goto cd
j2:
	aaN = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ai))) = aaN
	aaO = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = aaO
	Fn1045(m, ai+32, ai)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = 195
	aeT = *(*float64)(unsafe.Add(a, uint32(ai)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aeT))
	goto cd
j4:
	aeU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356])))
	gi = base.I32_trunc_sat_f64_u(aeU)
	if mn == gi {
		cF = 1
		goto I
	}
	H5 = 0
	gj = *(*int32)(unsafe.Add(a, _consts[146]))
	gk = gj + gi
	H6 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if H6 != mo {
		goto kv
	}
	if vK == 195 {
		goto kw
	}
	H7 = Fn2091(m, mn, gi, mo)
	a = m.M
	cF = H7
	goto I
kv:
	cF = H5
	goto I
kw:
	H8 = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	H9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[351])))
	Ia = *(*int32)(unsafe.Add(a, uint32(gk+6)))
	Ib = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[352])))
	cF = base.B2i32(H8 == H9) & base.B2i32(Ia == Ib)
	goto I
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1441]))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1442]))) = abZ
	Fn2110(m, b+13880, b+7184, 101184, 1199376)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1443])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1444])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1445]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1446]))) = hj
	Fn2110(m, b+13864, b+7168, 88688, 1199448)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1447])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = wk
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ab0
	if base.I32_wrap_i64(wk) != 1 {
		goto kx
	}
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1449]))) = ab1
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450]))) = ab2
ky:
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ab5
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ab6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	afc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_add(afc, float64(-1))
	IT = *(*int32)(unsafe.Add(a, uint32(x)))
	if IT != 0 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	Fn2001(m, 42, 72808)
	a = m.M
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	goto b
j6:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1362])))
	mq = base.I32_wrap_i64(vN)
	if mq&-129 != 67 {
		goto kA
	}
	if mp&-129 == 67 {
		aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
		*(*int64)(unsafe.Add(a, uint32(bk)+24)) = aaU
		aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
		*(*int64)(unsafe.Add(a, uint32(bk)+16)) = aaV
		aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361])))
		*(*int64)(unsafe.Add(a, uint32(bk))) = aaW
		aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362])))
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = aaX
		Id = Fn2093(m, bk+16, bk)
		a = m.M
		dZ = Id
		goto aO
	}
kA:
	if mq != mp {
		dZ = 0
		goto aO
	}
	aeX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
	aeY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361])))
	dZ = base.B2i32(base.I32_trunc_sat_f64_u(aeX) == base.I32_trunc_sat_f64_u(aeY))
	goto aO
j7:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
	ms = base.I32_wrap_i64(vP)
	if ms&-129 != 67 {
		goto kB
	}
	if mr&-129 == 67 {
		aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365])))
		*(*int64)(unsafe.Add(a, uint32(bl)+24)) = aa2
		aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366])))
		*(*int64)(unsafe.Add(a, uint32(bl)+16)) = aa3
		aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
		*(*int64)(unsafe.Add(a, uint32(bl))) = aa4
		aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = aa5
		If = Fn2093(m, bl+16, bl)
		a = m.M
		d0 = If
		goto aP
	}
kB:
	if ms != mr {
		d0 = 0
		goto aP
	}
	ae2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366])))
	ae3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	d0 = base.B2i32(base.I32_trunc_sat_f64_u(ae2) == base.I32_trunc_sat_f64_u(ae3))
	goto aP
j8:
	if mt == 6 {
		goto kC
	}
	xL = float64(0)
kD:
	hG = xL
	goto ke
ka:
	Il = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	bZ = *(*int64)(unsafe.Add(a, uint32(mu+Il)))
	if bZ == 0 {
		vR = 0
		*(*int64)(unsafe.Add(a, uint32(aj)+40)) = vR
		*(*int64)(unsafe.Add(a, uint32(aj)+32)) = vR
		goto J
	}
	if !(18444492273895866367 < uint64(bZ)) {
		*(*int64)(unsafe.Add(a, uint32(aj)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(aj)+32)) = bZ
		goto J
	}
	if bZ&4398046511104 != 0 {
		Fn1982(m, aj+32, bZ)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = int64(uint64(bZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aj)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bZ))
	goto J
kc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = 4665148671816368128
	goto cf
kb:
	abd = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(aj))) = abd
	abe = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = abe
	Fn1045(m, aj+32, aj)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = 195
	ae5 = *(*float64)(unsafe.Add(a, uint32(aj)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ae5))
	goto cf
kd:
	ae6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378])))
	gm = base.I32_trunc_sat_f64_u(ae6)
	if mw == gm {
		cG = 1
		goto K
	}
	Im = 0
	gn = *(*int32)(unsafe.Add(a, _consts[146]))
	gp = gn + gm
	In = *(*int32)(unsafe.Add(a, uint32(gp)))
	if In != mx {
		goto kE
	}
	if vT == 195 {
		goto kF
	}
	Io = Fn2091(m, mw, gm, mx)
	a = m.M
	cG = Io
	goto K
kE:
	cG = Im
	goto K
kF:
	abh = *(*int64)(unsafe.Add(a, uint32(gp+4)))
	abi = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[460])))
	abj = *(*int64)(unsafe.Add(a, uint32(gp+4)))
	abk = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[460])))
	cG = base.B2i32(abh == abi) & base.B2i32(abj == abk)
	goto K
kC:
	xL = float64(1)
	goto kD
kf:
	ae7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384])))
	gq = base.I32_trunc_sat_f64_u(ae7)
	if my == gq {
		d1 = 1
		goto aQ
	}
	Iq = 0
	mA = *(*int32)(unsafe.Add(a, _consts[146]))
	mB = mA + gq
	Ir = *(*int32)(unsafe.Add(a, uint32(mB)))
	if Ir != mz {
		gu = Iq
		goto aT
	}
	if vW == 195 {
		goto kG
	}
	Is = Fn2091(m, my, gq, mz)
	a = m.M
	d1 = Is
	goto aQ
aT:
	d1 = gu
	goto aQ
kG:
	gr = mB + 4
	gs = mA + 104740
	gt = 31
kH:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	mE = base.B2i32(mC == mD)
	if mC != mD {
		gu = mE
		goto aT
	}
	mF = 1
	if gt != 0 {
		gr = gr + mF
		gs = gs + mF
		gt = gt + -1
		goto kH
	}
	gu = mE
	goto aT
kg:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1392])))
	mH = base.I32_wrap_i64(vZ)
	if mH&-129 != 67 {
		goto kI
	}
	if mG&-129 == 67 {
		abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389])))
		*(*int64)(unsafe.Add(a, uint32(bm)+24)) = abs
		abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
		*(*int64)(unsafe.Add(a, uint32(bm)+16)) = abt
		abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391])))
		*(*int64)(unsafe.Add(a, uint32(bm))) = abu
		abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392])))
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = abv
		Iv = Fn2093(m, bm+16, bm)
		a = m.M
		d2 = Iv
		goto aR
	}
kI:
	if mH != mG {
		d2 = 0
		goto aR
	}
	afa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390])))
	afb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391])))
	d2 = base.B2i32(base.I32_trunc_sat_f64_u(afa) == base.I32_trunc_sat_f64_u(afb))
	goto aR
aU:
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = abV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1451]))) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1452]))) = abX
	Fn1999(m, b+7200)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	goto b
kh:
	if base.I32_wrap_i64(B) != 72 {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	mI = 72
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(d3<<1)+uint32(_consts[172]))))
	gv = d3 * 12
	d4 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[173])))
	Iz = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[174])))
	if uint32(Iz) <= uint32(d4) {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[173]))) = d4 + mJ
	IA = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(IA+int32(uint32(d4)>>4)))) = uint8(mI)
	d5 = d4
kL:
	gw = w + d5
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = d5 + 16
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	*(*int64)(unsafe.Add(a, uint32(gw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	mK = 72
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(d3<<1)+uint32(_consts[172]))))
	gx = d3 * 12
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[173])))
	IC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[174])))
	if uint32(IC) <= uint32(d6) {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[173]))) = d6 + mL
	ID = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*uint8)(unsafe.Add(a, uint32(ID+int32(uint32(d6)>>4)))) = uint8(mK)
	ce = d6
kN:
	d7 = w + ce
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = ce + 16
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	abC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453]))) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454]))) = abD
	aX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454])))
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453])))
	v1 = v0 + -1
	if 3 < uint64(v1) {
		goto aV
	}
	switch base.I32_wrap_i64(v1) {
	default:
	case 1, 2:
		goto aV
	case 3:
		goto kO
	}
	v2 = base.I64_reinterpret_f64(aX)
	if 18444492273895866367 < uint64(v2) {
		goto kP
	}
	v3 = v2
kQ:
	ey = v3
ci:
	IH = 0
	II = *(*int32)(unsafe.Add(a, _consts[146]))
	mP = II + ce
	*(*int32)(unsafe.Add(a, uint32(mP))) = 1
	if ey == 0 {
		goto kR
	}
	v5 = ey
kS:
	*(*int64)(unsafe.Add(a, uint32(mP+IH)+16)) = v5
	v6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1455]))) = v6
	v7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456]))) = v7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458]))) = v7
	aY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458])))
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457])))
	v9 = v8 + -1
	if 3 < uint64(v9) {
		goto aW
	}
	switch base.I32_wrap_i64(v9) {
	default:
	case 1, 2:
		goto aW
	case 3:
		goto kT
	}
	wa = base.I64_reinterpret_f64(aY)
	if 18444492273895866367 < uint64(wa) {
		goto kU
	}
	wb = wa
kV:
	ez = wb
cj:
	IL = *(*int32)(unsafe.Add(a, _consts[146]))
	mT = IL + ce
	*(*int32)(unsafe.Add(a, uint32(mT))) = 2
	if ez == 0 {
		goto kW
	}
	wd = ez
kX:
	*(*int64)(unsafe.Add(a, uint32(mT+8)+16)) = wd
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	we = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1459]))) = we
	wf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1460]))) = wf
	eA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1461]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1462]))) = eA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463]))) = base.F64_convert_i32_u(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464]))) = base.F64_convert_i32_u(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1465]))) = abE
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1466]))) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1467]))) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1468]))) = abH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1469]))) = wf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1470]))) = we
	abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471]))) = abI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1473]))) = eA
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1474]))) = abJ
	Fn590(m, b+13976, b+7280, b+7264, b+7248, b+7232, b+7216)
	a = m.M
	IM = m.ExcPending
	if IM != 0 {
		goto a
	}
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abL
	goto aU
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1477]))) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1478]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480]))) = abz
	Fn727(m, b+14008, b+7424, 101184, b+7408, 1199304, 1)
	a = m.M
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1482])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abB
	goto aU
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1483]))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1484]))) = abN
	Fn2110(m, b+15872, b+7392, 108624, 1266552)
	a = m.M
	IN = m.ExcPending
	if IN != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = wh
	wi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485]))) = wi
	wj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486]))) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487]))) = wg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488]))) = wh
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489]))) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490]))) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1491]))) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1492]))) = abR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493]))) = wj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1494]))) = wi
	Fn1307(m, b+13912, b+7376, b+7360, b+7344, b+7328)
	a = m.M
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1495])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = abT
	goto aU
kK:
	IB = Fn2003(m, mJ, mI)
	a = m.M
	d5 = IB
	goto kL
kM:
	IE = Fn2003(m, mL, mK)
	a = m.M
	ce = IE
	goto kN
aV:
	ey = v0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aX)) | -2251799813685248
	goto ci
kO:
	if base.F64_ge(aX, float64(0)) == 0 {
		goto kY
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) != 0 {
		goto aV
	}
kY:
	if base.F64_ge(aX, float64(2.251799813685248e+15)) == 0 {
		goto ck
	}
	if base.F64_lt(aX, float64(2.251804108652544e+15)) == 0 {
		goto ck
	}
	mO = base.I32_trunc_sat_f64_u(base.F64_add(aX, float64(-2.251799813685248e+15)))
kZ:
	ey = base.I64_extend_i32_u(mO) | -2212217395085312
	goto ci
kP:
	v3 = 9221120237041090560
	goto kQ
ck:
	IF = 0
	mM = Fn1981(m, IF, 4)
	a = m.M
	IG = *(*int32)(unsafe.Add(a, _consts[146]))
	gy = mM + IG
	v4 = base.I64_trunc_sat_f64_u(base.F64_abs(aX))
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = v4
	*(*int32)(unsafe.Add(a, uint32(gy))) = base.F64_lt(aX, float64(0))
	if uint64(v4) < 4294967296 {
		goto k0
	}
	mN = 2
k1:
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = mN
	mO = mM
	goto kZ
k0:
	mN = 1
	goto k1
kR:
	v5 = -2243003720663040
	goto kS
aW:
	ez = v8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aY)) | -2251799813685248
	goto cj
kT:
	if base.F64_ge(aY, float64(0)) == 0 {
		goto k2
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) != 0 {
		goto aW
	}
k2:
	if base.F64_ge(aY, float64(2.251799813685248e+15)) == 0 {
		goto cl
	}
	if base.F64_lt(aY, float64(2.251804108652544e+15)) == 0 {
		goto cl
	}
	mS = base.I32_trunc_sat_f64_u(base.F64_add(aY, float64(-2.251799813685248e+15)))
k3:
	ez = base.I64_extend_i32_u(mS) | -2212217395085312
	goto cj
kU:
	wb = 9221120237041090560
	goto kV
cl:
	IJ = 0
	mQ = Fn1981(m, IJ, 4)
	a = m.M
	IK = *(*int32)(unsafe.Add(a, _consts[146]))
	gz = mQ + IK
	wc = base.I64_trunc_sat_f64_u(base.F64_abs(aY))
	*(*int64)(unsafe.Add(a, uint32(gz)+8)) = wc
	*(*int32)(unsafe.Add(a, uint32(gz))) = base.F64_lt(aY, float64(0))
	if uint64(wc) < 4294967296 {
		goto k4
	}
	mR = 2
k5:
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = mR
	mS = mQ
	goto k3
k4:
	mR = 1
	goto k5
kW:
	wd = -2243003720663040
	goto kX
kx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	ab3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1497]))) = ab3
	ab4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1498]))) = ab4
	Fn749(m, b+13848, b+7152)
	a = m.M
	IS = m.ExcPending
	if IS != 0 {
		goto a
	}
	goto ky
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499]))) = ab7
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1500]))) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1501]))) = ab9
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502]))) = aca
	Fn727(m, b+13832, b+7136, 88688, b+7120, 1199520, 1)
	a = m.M
	IV = m.ExcPending
	if IV != 0 {
		goto a
	}
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = acb
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = acc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1505]))) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506]))) = ace
	Fn2110(m, b+13816, b+7104, 101312, 1199592)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1507])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1508])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = wm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510]))) = wm
	Fn268(m, b+16400, l1, b+7088)
	a = m.M
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	acf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = acf
	acg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = acg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	ach = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511]))) = ach
	aci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512]))) = aci
	Fn2110(m, b+13800, b+7072, 89512, 1199664)
	a = m.M
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1513])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1514])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = wn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1515]))) = acj
	ack = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1516]))) = ack
	Fn2110(m, b+13784, b+7056, 100776, 1199736)
	a = m.M
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hk
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = acl
	if 1 < uint64(hk+-1) {
		goto k6
	}
	xM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	xN = float64(0)
	if base.F64_gt(xM, xN)|base.F64_lt(xM, xN) == 1 {
		goto cm
	}
	cH = b + 16064
aX:
	hm = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = act
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522]))) = hn
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524]))) = acv
	Fn280(m, b+13752, l1, b+7008, b+6992, b+6976)
	a = m.M
	I4 = m.ExcPending
	if I4 != 0 {
		goto a
	}
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1525])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1526])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = acx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[184]))
	mV = Fn1981(m, I5, 6)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, _consts[146]))
	mW = mV + I7
	*(*int32)(unsafe.Add(a, uint32(mW)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mW))) = I6 + 299
	wp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = wp
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1527]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1528]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530]))) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(mV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531]))) = wp
	acy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532]))) = acy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1533]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1534]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1535]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1536]))) = bz
	acz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1537]))) = acz
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1538]))) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1539]))) = acB
	acC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1540]))) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1541]))) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542]))) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1543]))) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544]))) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(l2)))
	acI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1545]))) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1546]))) = acK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1547]))) = acI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1548]))) = acH
	Fn270(m, b+13704, b+6960, l1, b+6944, b+6928, b+6912, b+6896, b+6880, b+6864, b+6848, b+6832)
	a = m.M
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	goto cc
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	aco = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1549]))) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1550]))) = acp
	Fn2110(m, b+13768, b+7024, 100760, 1199808)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1551])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = acr
	cH = b + 16192
	goto aX
k6:
	mU = b + 16064
	if hk == 0 {
		cH = mU
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553]))) = acm
	acn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554]))) = acn
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553])))
	if hl != 1 {
		goto k7
	}
	xO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554])))
	xP = float64(0)
	d8 = base.F64_gt(xO, xP) | base.F64_lt(xO, xP)
aY:
	if d8 == 0 {
		cH = mU
		goto aX
	}
	goto cm
k7:
	hH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554])))
	if hl&-129 == 67 {
		I0 = 0
		I1 = *(*int32)(unsafe.Add(a, _consts[146]))
		I2 = *(*int32)(unsafe.Add(a, uint32(I1+base.I32_trunc_sat_f64_u(hH))))
		d8 = base.B2i32(I2 != I0)
		goto aY
	}
	if hl == 4 {
		d8 = base.F64_ne(hH, float64(0))
		goto aY
	}
	d8 = base.B2i32(base.I32_trunc_sat_f64_u(hH) != 0)
	goto aY
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = acR
	Fn749(m, b+14152, b+6336)
	a = m.M
	Jb = m.ExcPending
	if Jb != 0 {
		goto a
	}
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1557]))) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1558]))) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1559]))) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1560]))) = acX
	Fn727(m, b+14136, b+6320, 88688, b+6304, 1199016, 1)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	Jf = 0
	Jg = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = Jg + -1
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = acZ
	goto cc
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = F
	ac0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563]))) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564]))) = ac1
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1565]))) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1566]))) = ac3
	Fn727(m, b+13688, b+6288, 101184, b+6272, 1200744, 1)
	a = m.M
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ac5
	av = f
	aw = g
	ax = h
	ay = n
	az = z
	aA = x
	aB = A
	aC = D
	aF = B
	aD = E
	aE = y
	an = w
	aG = C
	au = F
	goto q
cR:
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = wI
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
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = wH
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = wI
	Fn2110(m, b+10616, b+2576, 108624, 1267128)
	a = m.M
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1569])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1570])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = wK
	wL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571]))) = wL
	wM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572]))) = wM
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
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = wK
	ade = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ade
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = adh
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = wL
	Fn1307(m, b+10600, b+2560, b+2544, b+2528, b+2512)
	a = m.M
	JA = m.ExcPending
	if JA != 0 {
		goto a
	}
	goto g
cS:
	Jn = Fn2003(m, mY, mX)
	a = m.M
	eb = Jn
	goto cT
cU:
	Jq = Fn2003(m, m0, mZ)
	a = m.M
	cf = Jq
	goto cV
O:
	eB = wr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aZ)) | -2251799813685248
	goto a8
cW:
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto k8
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) != 0 {
		goto O
	}
k8:
	if base.F64_ge(aZ, float64(2.251799813685248e+15)) == 0 {
		goto cn
	}
	if base.F64_lt(aZ, float64(2.251804108652544e+15)) == 0 {
		goto cn
	}
	m4 = base.I32_trunc_sat_f64_u(base.F64_add(aZ, float64(-2.251799813685248e+15)))
k9:
	eB = base.I64_extend_i32_u(m4) | -2212217395085312
	goto a8
cX:
	wu = 9221120237041090560
	goto cY
cn:
	Jr = 0
	m2 = Fn1981(m, Jr, 4)
	a = m.M
	Js = *(*int32)(unsafe.Add(a, _consts[146]))
	gD = m2 + Js
	wv = base.I64_trunc_sat_f64_u(base.F64_abs(aZ))
	*(*int64)(unsafe.Add(a, uint32(gD)+8)) = wv
	*(*int32)(unsafe.Add(a, uint32(gD))) = base.F64_lt(aZ, float64(0))
	if uint64(wv) < 4294967296 {
		goto la
	}
	m3 = 2
lb:
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = m3
	m4 = m2
	goto k9
la:
	m3 = 1
	goto lb
cZ:
	ww = -2243003720663040
	goto c0
P:
	eC = wz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a0)) | -2251799813685248
	goto a9
c1:
	if base.F64_ge(a0, float64(0)) == 0 {
		goto lc
	}
	if base.F64_lt(a0, float64(4.294967296e+09)) != 0 {
		goto P
	}
lc:
	if base.F64_ge(a0, float64(2.251799813685248e+15)) == 0 {
		goto co
	}
	if base.F64_lt(a0, float64(2.251804108652544e+15)) == 0 {
		goto co
	}
	m9 = base.I32_trunc_sat_f64_u(base.F64_add(a0, float64(-2.251799813685248e+15)))
ld:
	eC = base.I64_extend_i32_u(m9) | -2212217395085312
	goto a9
c2:
	wC = 9221120237041090560
	goto c3
co:
	Jv = 0
	m7 = Fn1981(m, Jv, 4)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, _consts[146]))
	gE = m7 + Jw
	wD = base.I64_trunc_sat_f64_u(base.F64_abs(a0))
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = wD
	*(*int32)(unsafe.Add(a, uint32(gE))) = base.F64_lt(a0, float64(0))
	if uint64(wD) < 4294967296 {
		goto le
	}
	m8 = 2
lf:
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = m8
	m9 = m7
	goto ld
le:
	m8 = 1
	goto lf
c4:
	wE = -2243003720663040
	goto c5
cP:
	nb = int32(adi)
	m.G0 = b
	nc = *(*int32)(unsafe.Add(a, uint32(nb+4)))
	gF = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = b + 9172
	ne = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	if ne == 0 {
		goto cp
	}
	if nd == 0 {
		goto cp
	}
	JC = *(*int32)(unsafe.Add(a, uint32(gF)))
	if JC == nd {
		goto lg
	}
	gG = 0
lh:
	if gG != 0 {
		JD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		afe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		JE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		JF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		JG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		adj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		JH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		JI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		JJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		JK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		JL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		JM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		JN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		JO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		hI = gG
		f = JN
		g = JO
		h = JM
		n = JL
		c = JK
		d = JJ
		e = JI
		s = JH
		t = adj
		u = JG
		ad = JF
		ae = JE
		af = afe
		bA = JD
		cI = nc
		goto cq
	}
	Fn23(m, gF, nc)
	a = m.M
	JP = m.ExcPending
	if JP != 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	base.Wasm_trap_unreachable()
	for {
	}
lg:
	gG = ne
	goto lh
}
