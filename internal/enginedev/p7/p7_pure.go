package p7

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p6"
	"unsafe"
)

func Fn29(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C1, b, C2, C3, C4, C5, C6, aO, H, C7, C8, C9, Da, Db, Dc, Dd int32
	var De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt int32
	var Du, a7, Dv, Dw, Dx, a8, a9, Dy, fd, Dz, DA, DB, DC, fe, DD, DE int32
	var DF, ff, fg, fh, DG, DH, fi, DI, DJ, DK, DL, DM, DN, DO, DP, DQ int32
	var DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6 int32
	var D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, fj, fk, fl, Eh, Ei, Ej int32
	var fm, Ek, El, Em, En, Eo, Ep, fn, Eq, Er, Es, Et, Eu, Ev, Ew, Ex int32
	var fo, fp, fq, Ey, Ez, ba, bb, EA, EB, EC, ED, EE, fr, EF, EG, EH int32
	var EI, EJ, EK, EL, EM, fs, ft, fu, EN, EO, bc, bd, EP, EQ, ER, fv int32
	var ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, fw, aP, E5 int32
	var E6, E7, E8, fx, fy, fz, E9, fA, fB, fC, fD, fE, Fa, Fb, Fc, fF int32
	var Fd, Fe, Ff, Fg, fG, Fh, fH, Fi, Fj, Fk, Fl, Fm, Fn, Fo, fI, fJ int32
	var fK, fL, fM, Fp, Fq, Fr, Fs, Ft, fN, fO, fP, Fu, Fv, Fw, fQ, fR int32
	var Fx, fS, fT, fU, Fy, fV, fW, fX, fY, fZ, Fz, FA, FB, f0, FC, FD int32
	var FE, FF, f1, FG, f2, FH, FI, f3, FJ, FK, FL, FM, FN, FO, FP, FQ int32
	var FR, f4, f5, f6, FS, FT, be, bf, FU, FV, bg, bh, FW, FX, FY, FZ int32
	var f7, f8, f9, F0, F1, bi, bj, F2, F3, F4, F5, F6, F7, F8, F9, Ga int32
	var Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, ga, aQ, Gj, Gk, Gl, Gm, gb, gc int32
	var gd, Gn, ge, gf, gg, gh, gi, Go, Gp, Gq, gj, Gr, Gs, Gt, Gu, gk int32
	var Gv, gl, Gw, Gx, Gy, Gz, GA, GB, GC, gm, gn, gp, gq, gr, GD, GE int32
	var GF, GG, GH, gs, gt, gu, GI, GJ, GK, gv, gw, GL, gx, gy, gz, GM int32
	var gA, gB, gC, gD, gE, GN, GO, GP, gF, GQ, GR, GS, GT, gG, GU, gH int32
	var GV, GW, gI, GX, GY, GZ, G1, G2, G3, G4, G5, G6, gJ, gK, gL, G7 int32
	var G8, bk, bl, G9, Ha, bm, bn, Hb, Hc, Hd, He, Hf, gM, gN, gO, Hg int32
	var Hh, Hi, gP, gQ, Hj, gR, gS, gT, Hk, gU, gV, gW, gX, gY, Hl, Hm int32
	var bo, bp, Hn, gZ, Ho, Hp, Hq, Hr, g0, Hs, Ht, Hu, Hv, Hw, Hx, Hy int32
	var Hz, HA, HB, HC, HD, HE, HF, g1, HG, HH, HI, HJ, HK, HL, HM, g2 int32
	var HN, HO, HP, g3, g4, g5, HQ, g6, HR, HS, HT, HU, g7, g8, g9, HV int32
	var HW, HX, HY, HZ, ha, hb, H0, hc, hd, he, H1, hf, hg, hh, hi, hj int32
	var H2, H3, hk, H4, H5, H6, H7, hl, H8, hm, H9, Ia, bq, br, Ib, hn int32
	var Ic, Id, Ie, If, Ig, Ih, ho, hp, hq, Ii, Ij, Ik, bs, bt, Il, Im int32
	var In, Io, bu, bv, Ip, Iq, Ir, Is, It, bw, bx, Iu, Iv, Iw, Ix, hr int32
	var hs, ht, hu, Iy, Iz, IA, IB, hv, g, IC, ID, IE, IF, IG, IH, hw int32
	var hx, hy, II, IJ, IK, IL, IM, IN, IO, hz, hA, hB, IP, IQ, IR, IS int32
	var IT, IU, IV, IW, IX, IY, IZ, I0, I1, I2, hC, hD, I3, hE, hF, hG int32
	var I4, hH, hI, I5, hJ, hK, I6, by, I7, I8, I9, Ja, Jb, bz, bA, Jc int32
	var Jd, Je, hL, Jf, hM, hN, Jg, Jh, hO, Ji, Jj, Jk, Jl, hP, hQ, hR int32
	var Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, hS, hT, hU, Jw, Jx, Jy int32
	var Jz, JA, JB, JC, hV, JD, JE, JF, JG, JH, JI, JJ, JK, bB, JL, JM int32
	var hW, bC, hX, JN, bD, JO, JP, JQ, bE, bF, bG, hY, hZ, JR, JS, h0 int32
	var JT, JU, h1, h2, h3, h4, JV, JW, JX, JY, JZ, J0, h5, h6, h7, J1 int32
	var J2, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh int32
	var Ki, h8, h9, Kj, Kk, Kl, ia, ib, ic, Km, id, Kn, Ko, Kp, ie, ig int32
	var ih, Kq, aK, Kr, ii, ij, ik, il, Ks, Kt, Ku, Kv, im, in, io, Kw int32
	var Kx, Ky, Kz, ip, iq, ir, is, KA, KB, KC, it, iu, iv, KD, KE, KF int32
	var iw, KG, KH, ix, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, iy int32
	var KT, KU, KV, KW, KX, KY, KZ, iz, K0, K1, K2, iA, iB, iC, K3, iD int32
	var K4, iE, K5, K6, bH, bI, bJ, iF, K7, K8, K9, La, iG, Lb, Lc, Ld int32
	var iH, iI, iJ, Le, Lf, iK, Lg, Lh, Li, bK, bL, bM, Lj, bN, bO, bP int32
	var Lk, Ll, Lm, iL, iM, iN, Ln, Lo, Lp, bQ, bR, bS, Lq, bT, Lr, Ls int32
	var Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI int32
	var LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY int32
	var LZ, L0, L2, L3, L5, L6, L7, L8, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh int32
	var Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx int32
	var My, Mz, MA, MB, e, MC, MD, ME, MF, MG, MH, MI, MJ, iO, iP, iQ int32
	var MK, iR, iS, iT, ML, iU, iV, iW, MM, MN, bU, bV, bW, MO, MP, MQ int32
	var MR, MS, MT, MU, MV, iX, iY, iZ, MW, i0, i1, i2, MX, MY, MZ, M0 int32
	var M1, bX, M2, M3, M4, M5, i3, M6, bY, M7, M8, M9, Na, bZ, b0, b1 int32
	var Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, i4, u, Nn, No int32
	var Np, Nq, Nr, Ns, Nt, b2, i5, Nu, b3, Nv, Nw, Nx, Ny, Nz, NA, NB int32
	var i6, NC, ND, i7, NE, i8, NF, NG, NH, NI, i9, NJ, NK, ja, NL, jb int32
	var NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, jc, jd, je, b4, aR int32
	var NX, NY, NZ, I, aS, jf, N0, jg, N1, b5, jh, ji, N2, jj, N3, N4 int32
	var N5, N6, N7, jk, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj int32
	var b6, b7, Ok, Ol, Om, On, Oo, B, d, Op, Oq, Or, Os, Ot, Ou, Ov int32
	var Ow, Ox, Oy, aT, C, Oz, OA, OB, jl, OC, OD, OE, OF, OG, jm, OH int32
	var OI, OJ, OK, OL, jn, OM, ON, OO, OP, OQ, aU, OR, jo, OS, OT, OU int32
	var OV, b8, OW, OX, OY, OZ, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9 int32
	var Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, aV, Pi, jp, Pj, Pk, Pl, Pm, Pn int32
	var Po, jq, Pp, jr, Pq, Pr, Ps, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB int32
	var PC, PD, PE, PF, PG, PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR int32
	var PS, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, P7 int32
	var P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn int32
	var Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, b9, Qy, Qz, QA, QB, aL int32
	var x, QC, QD, QE, js, QF, QG, jt, QH, QI, QJ, ju, QK, QL, QM, jv int32
	var QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, jw, jx, jy int32
	var Q0, Q1, Q2, Q3, Q4, Q5, Q6, ca, cb, Q7, Q8, Q9, Ra, Rb, Rc, Rd int32
	var Re, Rf, Rg, Rh, Ri, Rj, jz, jA, jB, Rk, Rl, cc, cd, Rm, Rn, Ro int32
	var jC, Rp, Rq, Rr, Rs, ce, cf, Rt, Ru, Rv, Rw, Rx, Ry, Rz, RA, jD int32
	var jE, jF, RB, RC, RD, RE, jG, jH, jI, RF, RG, RH, RI, cg, ch, RJ int32
	var RK, RL, ci, cj, ck int32
	var c, RM, RN, RO, RP, RQ, RR, RS, RT, cl, RU, jJ, RV, RW, jK, jL int64
	var RX, RY, jM, jN, RZ, R0, jO, jP, R1, R2, jQ, jR, R3, R4, jS, jT int64
	var R5, R6, jU, jV, R7, R8, jW, jX, R9, Sa, jY, jZ, Sb, Sc, j0, j1 int64
	var Sd, Se, j2, j3, Sf, Sg, j4, j5, Sh, Si, j6, j7, Sj, Sk, j8, j9 int64
	var Sl, Sm, ka, kb, Sn, So, kc, kd, Sp, Sq, ke, kf, Sr, Ss, kg, kh int64
	var St, Su, ki, kj, Sv, Sw, kk, kl, Sx, Sy, km, kn, Sz, SA, ko, SB int64
	var SC, kp, SD, kq, kr, SE, SF, SG, SH, SI, SJ, ks, kt, SK, SL, SM int64
	var SN, SO, SP, ku, kv, cm, cn, SQ, SR, SS, ST, kw, kx, ky, kz, SU int64
	var SV, kA, kB, kC, kD, SW, SX, kE, kF, SY, SZ, kG, S0, S1, S2, kH int64
	var S3, S4, S5, S6, S7, kI, S8, S9, Ta, Tb, Tc, Td, Te, aW, kJ, Tf int64
	var Tg, Th, Ti, Tj, Tk, Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, kK, kL, Tt int64
	var Tu, Tv, Tw, kM, kN, Tx, Ty, Tz, TA, kO, kP, kQ, kR, TB, TC, kS int64
	var TD, TE, TF, TG, TH, TI, TJ, TK, kT, kU, TL, TM, kV, kW, kX, kY int64
	var TN, TO, TP, TQ, kZ, k0, TR, TS, TT, TU, TV, TW, TX, TY, TZ, T0 int64
	var T1, T2, k1, k2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, k3, Ud int64
	var Ue, Uf, Ug, Uh, Ui, k4, k5, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur int64
	var Us, Ut, Uu, Uv, Uw, k6, k7, Ux, Uy, k8, Uz, UA, UB, k9, UC, UD int64
	var UE, la, lb, UF, UG, UH, UI, lc, UJ, ld, le, UK, UL, lf, lg, lh int64
	var li, UM, UN, UO, UP, co, UQ, UR, US, lj, lk, UT, UU, UV, UW, ll int64
	var UX, UY, UZ, U0, lm, ln, lo, lp, U1, U2, lq, lr, U3, U4, ls, U5 int64
	var U6, U7, lt, U8, U9, Va, Vb, Vc, lu, lv, Vd, Ve, Vf, Vg, Vh, Vi int64
	var Vj, Vk, lw, lx, ly, lz, Vl, Vm, Vn, Vo, cp, Vp, Vq, Vr, lA, lB int64
	var Vs, Vt, Vu, Vv, lC, Vw, Vx, Vy, Vz, lD, lE, lF, lG, VA, VB, lH int64
	var lI, VC, VD, lJ, VE, VF, VG, lK, VH, VI, VJ, VK, VL, lL, lM, VM int64
	var VN, VO, VP, lN, VQ, VR, VS, VT, cq, VU, VV, VW, lO, lP, VX, VY int64
	var VZ, V0, V1, V2, lQ, lR, lS, lT, V3, V4, V5, V6, lU, lV, lW, lX int64
	var V7, V8, V9, Wa, lY, lZ, Wb, Wc, l7, l8, Wd, We, l9, Wf, Wg, Wh int64
	var Wi, ma, mb, mc, md, Wj, Wk, Wl, Wm, me, mf, cr, Wn, Wo, Wp, mg int64
	var Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, mh, Wz, mi, WA, WB, WC, WD int64
	var WE, WF, mj, mk, WG, WH, ml, mm, WI, WJ, cs, WK, WL, WM, WN, WO int64
	var mn, mo, mp, mq, WP, WQ, mr, ms, WR, WS, WT, WU, WV, WW, WX, WY int64
	var WZ, W0, W1, W2, W3, W4, mt, W5, W6, W7, mu, mv, W8, W9, Xa, Xb int64
	var Xc, Xd, Xe, Xf, Xg, Xh, Xi, mw, mx, Xj, Xk, ct, cu, my, mz, Xl int64
	var Xm, mA, Xn, Xo, Xp, mB, Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, mC int64
	var Xz, mD, XA, XB, XC, XD, XE, XF, mE, mF, XG, XH, mG, mH, XI, XJ int64
	var cv, XK, XL, XM, XN, XO, XP, XQ, mI, mJ, XR, XS, mK, mL, XT, XU int64
	var XV, XW, XX, XY, XZ, X0, X1, X2, X3, X4, X5, X6, mM, X7, X8, X9 int64
	var mN, mO, Ya, Yb, Yc, Yd, mP, mQ, Ye, Yf, Yg, Yh, mR, mS, mT, mU int64
	var cw, Yi, Yj, Yk, Yl, Ym, mV, Yn, Yo, Yp, Yq, Yr, mW, mX, Ys, Yt int64
	var Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, YF, YG, YH, YI, YJ int64
	var YK, YL, YM, YN, YO, mY, mZ, YP, YQ, YR, YS, YT, YU, YV, YW, YX int64
	var YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, m0, m1, Y6, Y7, Y8, Y9, Za, Zb int64
	var m2, m3, m4, m5, Zc, Zd, Ze, Zf, m6, m7, m8, m9, Zg, Zh, na, nb int64
	var nc, nd, ne, nf, Zi, Zj, Zk, Zl, Zm, Zn, ng, nh, Zo, Zp, Zq, Zr int64
	var ni, nj, nk, nl, nm, nn, Zs, Zt, no, Zu, Zv, Zw, Zx, cx, cy, np int64
	var nq, Zy, Zz, nr, ns, cz, ZA, ZB, ZC, nt, ZD, ZE, ZF, ZG, ZH, ZI int64
	var ZJ, ZK, ZL, nu, ZM, nv, ZN, ZO, ZP, ZQ, ZR, ZS, nw, nx, ZT, ZU int64
	var ny, nz, ZV, ZW, cA, ZX, ZY, ZZ, Z0, Z1, cB, cC, nA, nB, nC, nD int64
	var Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, aaf, nE, aag int64
	var aah, aai, nF, nG, aaj, aak, aal, aam, aan, aao, aap, aaq, aar, aas, aat, nH int64
	var nI, aau, aav, cD, cE, nJ, nK, aaw, aax, nL, aay, aaz, aaA, nM, aaB, aaC int64
	var aaD, aaE, aaF, aaG, aaH, aaI, aaJ, nN, aaK, nO, aaL, aaM, aaN, aaO, aaP, aaQ int64
	var nP, nQ, aaR, aaS, nR, nS, aaT, aaU, cF, aaV, aaW, aaX, aaY, aaZ, cG, cH int64
	var nT, nU, nV, nW, aa0, aa1, aa2, aa3, aa4, aa5, aa6, aa7, aa8, aa9, aba, abb int64
	var abc, abd, nX, abe, abf, abg, nY, nZ, abh, abi, n0, n1, abj, abk, abl, abm int64
	var n2, n3, n4, n5, cI, abn, abo, abp, abq, abr, n6, abs, abt, abu, abv, abw int64
	var n7, n8, abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI, abJ, abK int64
	var abL, abM, abN, abO, abP, abQ, abR, abS, abT, n9, oa, abU, abV, abW, abX, abY int64
	var abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc, acd, ace int64
	var acf, acg, ach, aci, ob, acj, oc, ack, acl, acm, acn, aco, acp, od, oe, acq int64
	var acr, acs, act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, of, og, acE int64
	var acF, oh, oi, acG, acH, acI, acJ, oj, ok, ol, om, acK, acL, acM, acN, acO int64
	var acP, cJ, cK, on, oo, op, oq, acQ, acR, or, os, ot, ou, ov, ow, cL int64
	var acS, acT, acU, acV, acW, ox, oy, oz, oA, oB, oC, oD, oE, cM, acX, acY int64
	var acZ, ac0, ac1, oF, oG, oH, oI, oJ, oK, cN, cO, ac2, ac3, oL, oM, oN int64
	var oO, ac4, ac5, oP, oQ, oR, oS, oT, oU, cP, ac6, ac7, ac8, ac9, ada, oV int64
	var oW, oX, oY, cQ, cR, adb, adc, add, ade, oZ, o0, adf, adg, o1, adh, adi int64
	var adj, o2, adk, adl, adm, o3, o4, adn, ado, adp, adq, adr, ads, cS, adt, adu int64
	var adv, adw, adx, o5, ady, o6, o7, adz, adA, o8, adB, adC, adD, o9, adE, adF int64
	var adG, adH, adI, adJ, adK, adL, adM, pa, pb, adN, adO, adP, adQ, adR, adS, pc int64
	var adT, pd, adU, adV, adW, adX, adY, adZ, pe, pf, ad0, ad1, ad2, ad3, cT, ad4 int64
	var ad5, ad6, ad7, ad8, pg, ph, pi, pj, ad9, aea, pk, pl, aeb, aec, aed, aee int64
	var aef, aeg, aeh, aei, aej, aek, ael, aem, aen, aeo, pm, aep, aeq, aer, pn, po int64
	var pp, pq, aes, aet, aeu, aev, aew, aex, pr, ps, aey, aez, aeA, aeB, pt, pu int64
	var pv, pw, aeC, aeD, px, py, aeE, aeF, pz, aeG, aeH, aeI, pA, aeJ, aeK, aeL int64
	var aeM, aeN, aeO, aeP, pB, pC, aeQ, aeR, aeS, aeT, aeU, aeV, pD, pE, aeW, aeX int64
	var aeY, aeZ, pF, pG, ae0, ae1, ae2, ae3, ae4, ae5, ae6, ae7, cU, cV, pH, pI int64
	var ae8, ae9, pJ, pK, afa, afb, afc, afd, afe, aff, afg, afh, afi, afj, afk, afl int64
	var afm, afn, afo, afp, afq, cW, cX, pL, pM, pN, pO, afr, afs, pP, pQ, pR int64
	var aft, afu, pS, pT, afv, afw, afx, afy, afz, afA, afB, afC, afD, afE, afF, afG int64
	var afH, afI, afJ, pU, pV, pW, pX, afK, afL, afM, afN, pY, pZ, p0, p1, p2 int64
	var p3, afO, afP, p4, afQ, afR, afS, p5, afT, afU, afV, afW, afX, p6, p7, afY int64
	var afZ, af0, af1, p8, p9, af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, qa int64
	var qb, agc, agd, age, agf, agg, agh, agi, agj, qc, qd, qe, qf, agk, agl, agm int64
	var agn, ago, agp, agq, agr, qg, qh, qi, qj, ags, agt, agu, agv, qk, agw, ql int64
	var agx, qm, qn, agy, agz, agA, agB, agC, agD, qo, agE, agF, agG, agH, agI, agJ int64
	var agK, agL, agM, qp, qq, agN, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX int64
	var agY, agZ, ag0, ag1, ag2, qr, qs, qt, qu, ag3, ag4, ag5, ag6, qv, qw, qx int64
	var qy, qz, qA, aX, ag7, ag8, ag9, aha, ahb, ahc, cY, ahd, ahe, ahf, qB, qC int64
	var ahg, ahh, qD, ahi, ahj, ahk, qE, ahl, ahm, ahn, aho, ahp, cZ, qF, ahq, ahr int64
	var qG, qH, ahs, aht, ahu, ahv, qI, ahw, ahx, ahy, ahz, ahA, ahB, qJ, qK, ahC int64
	var ahD, qL, qM, ahE, ahF, qN, ahG, ahH, ahI, qO, ahJ, ahK, ahL, ahM, ahN, ahO int64
	var ahP, qP, qQ, ahQ, ahR, ahS, ahT, ahU, ahV, ahW, ahX, ahY, ahZ, qR, qS, ah0 int64
	var ah1, ah2, ah3, qT, qU, qV, qW, ah4, ah5, qX, qY, c0, ah6, ah7, ah8, ah9 int64
	var aia, qZ, q0, c1, aib, aic, aid, aie, aif, c2, aig, aih, aii, c3, aij, aik int64
	var ail, aim, ain, q1, aio, aip, aiq, air, q2, q3, ais, ait, aiu, aiv, q4, aY int64
	var aiw, q5, aix, aiy, aiz, aiA, aiB, q6, aiC, aiD, aiE, q7, q8, aiF, aiG, aiH int64
	var aiI, q9, ra, aiJ, aiK, c4, aiL, aiM, aiN, rb, rc, aiO, aiP, rd, aiQ, aiR int64
	var aiS, re, aiT, aiU, aiV, aiW, aiX, c5, rf, aiY, aiZ, rg, rh, ai0, ai1, ai2 int64
	var ai3, ai4, ai5, c6, ai6, ai7, ai8, ai9, aja, ajb, ajc, ajd, aje, ajf, ajg, ajh int64
	var aji, ajj, ajk, ajl, ajm, ajn, ajo, ri, rj, ajp, ajq, ajr, ajs, ajt, aju, rk int64
	var rl, aZ, a0, ajv, ajw, ajx, ajy, rm, rn, ro, rp, c7, ajz, ajA, ajB, rq int64
	var rr, ajC, ajD, rs, ajE, ajF, ajG, rt, ajH, ajI, ajJ, ru, rv, ajK, ajL, rw int64
	var rx, ajM, ajN, ry, ajO, ajP, ajQ, rz, ajR, ajS, ajT, rA, rB, ajU, ajV, ajW int64
	var ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, aj5, aj6, aj7, aj8, aj9, c8, aka, akb int64
	var akc, akd, ake, akf, akg, rC, akh, aki, akj, rD, rE, akk, akl, rF, akm, akn int64
	var ako, rG, akp, akq, akr, rH, rI, aks, akt, aku, akv, akw, akx, aky, akz, akA int64
	var akB, rJ, rK, rL, rM, akC, akD, akE, akF, akG, akH, rN, rO, akI, akJ, akK int64
	var akL, c9, da, akM, akN, akO, akP, rP, rQ, rR, rS, db, akQ, akR, akS, akT int64
	var akU, rT, rU, rV, rW, rX, rY, dc, akV, akW, akX, akY, akZ, rZ, r0, r1 int64
	var r2, dd, de, ak0, ak1, r3, r4, r5, r6, ak2, ak3, r7, r8, r9, sa, sb int64
	var sc, df, ak4, ak5, ak6, ak7, ak8, sd, se, ak9, ala, dg, dh, alb, alc, ald int64
	var ale, sf, sg, alf, alg, sh, alh, ali, alj, si, alk, all, alm, sj, sk, sl int64
	var sm, aln, alo, sn, alp, alq, alr, als, alt, so, sp, alu, alv, alw, alx, di int64
	var dj, aly, alz, alA, alB, sq, sr, dk, dl, alC, alD, ss, st, su, sv, alE int64
	var alF, sw, sx, alG, alH, sy, alI, alJ, alK, sz, alL, alM, alN, sA, sB, sC int64
	var alO, alP, alQ, alR, alS, sD, sE, alT, alU, alV, alW, sF, sG, alX, alY, alZ int64
	var al0, sH, sI, al1, al2, sJ, al3, al4, al5, sK, al6, al7, al8, al9, ama, amb int64
	var amc, sL, sM, amd, ame, amf, amg, amh, ami, sN, sO, amj, amk, sP, aml, sQ int64
	var sR, amm, amn, amo, amp, amq, amr, sS, sT, ams, amt, sU, sV, j, amu, amv int64
	var k, sW, sX, amw, amx, l, sY, sZ, amy, amz, n, s0, s1, amA, amB, amC int64
	var amD, s2, s3, s4, s5, amE, amF, amG, amH, amI, amJ, amK, amL, amM, amN, amO int64
	var amP, amQ, amR, amS, amT, amU, amV, amW, amX, s6, s7, amY, amZ, s8, s9, ta int64
	var tb, am0, am1, dm, dn, tc, td, am2, am3, am4, am5, te, tf, tg, th, am6 int64
	var am7, ti, tj, tk, tl, am8, am9, ana, anb, anc, and, ane, anf, ang, anh, ani int64
	var anj, ank, anl, anm, ann, ano, anp, anq, anr, tm, a1, ans, ant, anu, anv, anw int64
	var anx, anz, anA, anB, tn, to, anC, anD, tp, anE, tq, tr, ts, anF, anG, tt int64
	var anH, anI, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, anS, anT, tu, tv, anU int64
	var anV, anW, anX, anY, anZ, an0, an1, an2, an3, an4, an5, an6, an7, an8, tw, tx int64
	var an9, aoa, ty, tz, tA, aob, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol int64
	var aom, tB, aon, aoo, aop, aoq, aor, tC, aos, aot, aou, aov, aow, tD, tE, tF int64
	var aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH, aoI, tG, tH, aoJ, aoK int64
	var aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, o, tI, tJ, aoT, aoU, p, tK, tL int64
	var aoV, aoW, q, tM, tN, aoX, aoY, r, tO, tP, aoZ, ao0, ao1, ao2, ao3, tQ int64
	var tR, tS, tT, s, tU, tV, ao4, ao5, tW, ao6, tX, tY, ao7, ao8, ao9, apa int64
	var apb, apc, tZ, apd, ape, apf, apg, t0, t1, aph, api, t2, t3, apj, apk, do int64
	var dp, t4, apl, apm, apn, dq, dr, t5, t6, t7, apo, app, t8, t9, apq, apr int64
	var ua, aps, apt, ub, uc, apu, ds, apv, apw, apx, apy, apz, apA, apB, apC, ud int64
	var ue, apD, apE, uf, v, ug, apF, apG, apH, uh, apI, apJ, apK, apL, apM, ui int64
	var uj, apN, apO, apP, apQ, apR, apS, apT, apU, uk, ul, apV, apW, um, w, un int64
	var apX, apY, apZ, uo, ap0, ap1, ap2, ap3, ap4, up, uq, ap5, ap6, ur, ap7, ap8 int64
	var ap9, aqa, aqb, aqc, aqd, us, ut, aqe, aqf, uu, uv, aqg, aqh, aqi, aqj, uw int64
	var ux, uy, uz, aqk, aql, uA, uB, aqm, aqn, uC, aqo, aqp, dt, uD, du, aqq int64
	var aqr, uE, uF, uG, uH, uI, uJ, a2, uK, z, uL, aqs, aqt, aqu, aqv, aqw int64
	var uM, uN, a3, uO, aqx, aqy, uP, uQ, aqz, aqA, uR, uS, uT, uU, aqB, aqC int64
	var aqD, aqE, aqF, aqG, aqH, aqI, uV, uW, dv, dw, aqJ, aqK, aqL, aqM, aqN, aqO int64
	var uX, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aqW, aqX, aqY, aqZ, aq0, aq1, uY, uZ int64
	var aq2, aq3, aq4, aq5, aq6, aq7, u0, aq8, aq9, ara, arb, u1, arc, u2, u3, ard int64
	var are, u4, u5, arf, arg, arh, ari, u6, u7, arj, ark, arl, arm, u8, arn, aro int64
	var arp, u9, arq, arr, ars, va, vb, dx, dy, vc, art, aru, arv, arw, arx, ary int64
	var arz, vd, arA, arB, ve, vf, vg, dz, dA, vh, arC, arD, arE, arF, arG, arH int64
	var arI, vi, arJ, arK, vj, vk, vl, dB, dC, vm, arL, arM, arN, arO, arP, arQ int64
	var arR, vn, arS, arT, vo, vp, arU, arV, vq, arW, arX, vr, arY, arZ, ar0, ar1 int64
	var ar2, vs, vt, ar3, ar4, vu, vv, ar5, vw, ar6, ar7, ar8, vx, vy, dD, dE int64
	var vz, vA, ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, dF, asj, ask, asl int64
	var asm, asn, dG, dH, dI, dJ, vB, vC, aso, asp, vD, vE, asq, asr, vF, vG int64
	var vH, vI, ass, ast, vJ, vK, asu, asv, asw, asx, asy, asz, vL, vM, asA, asB int64
	var asC, asD, asE, asF, asG, asH, asI, asJ, dK, dL, vN, vO, asK, asL, asM, asN int64
	var asO, asP, asQ, asR, dM, asS, asT, asU, vP, vQ, asV, asW, vR, vS, asX, asY int64
	var vT, asZ, as0, as1, as2, as3, vU, vV, as4, as5, vW, vX, as6, as7, as8, vY int64
	var as9, ata, atb, atc, atd, ate, atf, atg, ath, ati, atj, atk, atl, atm, atn, dN int64
	var dO, ato, atp, atq, atr, ats, att, atu, atv, vZ, v0, atw, atx, aty, atz, atA int64
	var atB, v1, v2, atC, atD, atE, atF, atG, atH, dP, dQ, dR, dS, v3, v4, atI int64
	var atJ, atK, atL, atM, atN, v5, v6, v7, atO, atP, v8, v9, wa, wb, atQ, atR int64
	var atS, atT, atU, atV, wc, wd, dT, dU, we, atW, atX, atY, atZ, at0, at1, at2 int64
	var at3, at4, at5, at6, at7, at8, at9, aua, wf, aub, auc, wg, aud, aue, wh, wi int64
	var wj, wk, wl, auf, aug, auh, aui, auj, wm, wn, wo, wp, wq, auk, aul, aum int64
	var aun, auo, wr, ws, wt, aup, auq, aur, aus, aut, auu, auv, auw, aux, dV, auy int64
	var auz, auA, wu, wv, ww, auB, auC, auD, auE, auF, dW, dX, dY, dZ, wx, wy int64
	var auG, auH, auI, auJ, auK, auL, auM, auN, auO, auP, auQ, auR, auS, auT, auU, auV int64
	var auW, auX, auY, auZ, d0, au0, au1, au2, au3, au4, au5, au6, au7, au8, au9, ava int64
	var avb, avc, avd, ave, avf, avg, avh, avi, avj, avk, wz, wA, avl, avm, wB, avn int64
	var avo, avp, avq, avr, wC, avs, avt, avu, avv, avw, avx, avy, d1, d2, wD, wE int64
	var avz, avA, wF, wG, wH, wI, avB, avC, wJ, wK, wL, wM, wN, wO, wP, wQ int64
	var avD, avE, wR, wS, avF, avG, avH, avI, avJ, avK, wT, wU, wV, wW, avL, avM int64
	var wX, wY, wZ, w0, avN, avO, w1, w2, w3, w4, avP, avQ, w5, avR, avS, avT int64
	var avU, avV, avW, avX, avY, avZ, av0, av1, av2, av3, av4, av5, av6, av7, w6, w7 int64
	var w8, w9, av8, av9, xa, xb, xc, xd, awa, awb, xe, xf, awc, awd, awe, awf int64
	var d3, d4, xg, xh, xi, xj, awg, awh, xk, xl, awi, awj, awk, awl, awm, awn int64
	var awo, awp, awq, awr, aws, awt, awu, awv, xm, xn, xo, xp, aww, awx, awy, awz int64
	var awA, awB, awC, awD, awE, awF, awG, awH, xq, awI, awJ, xr, xs, awK, awL, xt int64
	var xu, awM, awN, xv, xw, awO, awP, xx, xy, awQ, awR, xz, awS, awT, d5, awU int64
	var awV, awW, xA, awX, awY, awZ, aw0, aw1, xB, xC, aw2, aw3, xD, aw4, aw5, aw6 int64
	var xE, aw7, aw8, aw9, axa, axb, axc, axd, xF, xG, xH, xI, axe, axf, axg, axh int64
	var xJ, xK, axi, axj, axk, axl, xL, xM, axm, axn, axo, axp, axq, axr, axs, axt int64
	var xN, xO, axu, axv, axw, axx, axy, axz, axA, axB, xP, axC, axD, axE, axF, axG int64
	var axH, axI, axJ, xQ, xR, axK, axL, axM, axN, axO, axP, axQ, axR, axS, axT, axU int64
	var axV, axW, axX, axY, axZ, ax0, ax1, ax2, ax3, xS, xT, ax4, ax5, xU, ax6, ax7 int64
	var ax8, xV, ax9, aya, ayb, ayc, ayd, xW, xX, aye, ayf, ayg, ayh, ayi, ayj, xY int64
	var xZ, ayk, ayl, aym, ayn, ayo, ayp, ayq, ayr, ays, ayt, ayu, ayv, ayw, ayx, ayy int64
	var ayz, ayA, ayB, ayC, ayD, ayE, ayF, ayG, ayH, x0, x1, ayI, ayJ, ayK, ayL, x2 int64
	var x3, ayM, ayN, ayO, ayP, x4, x5, a4, x6, ayQ, ayR, ayS, ayT, ayU, ayV, ayW int64
	var ayX, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, d6, ay5, ay6, ay7, x7, x8, ay8, ay9 int64
	var x9, aza, azb, azc, ya, azd, aze, azf, azg, azh, azi, azj, azk, azl, azm, azn int64
	var yb, yc, azo, azp, azq, azr, azs, azt, yd, ye, azu, azv, azw, azx int64
	var aM, azy, azz, yf, yg, J, yh, d7, yi, azA, yj, yk, yl, ym, yn, yo float64
	var K, yp, d8, yq, azB, azC, yr, ys, yt, L, yu, d9, yv, azD, azE, yw float64
	var yx, yy, N, yz, ea, yA, azF, yB, yC, azG, yD, yE, yF, yG, yH, eb float64
	var azH, azI, O, yI, ec, yJ, P, yK, ed, yL, azJ, azK, yM, yN, ee, yO float64
	var yP, ef, yQ, azL, azM, Q, yR, eg, yS, R, yT, eh, yU, yV, azN, S float64
	var yW, ei, yX, T, yY, ej, yZ, azO, azP, y0, y1, ek, y2, y3, y4, y5 float64
	var azQ, azR, y6, y7, y8, y9, za, h, zb, U, zc, el, zd, azS, azT, V float64
	var ze, em, zf, azU, zg, zh, zi, zj, en, azV, azW, W, zk, eo, zl, X float64
	var zm, ep, zn, azX, azY, zo, zp, eq, zq, zr, er, zs, azZ, az0, Y, zt float64
	var es, zu, Z, zv, et, zw, zx, az1, aa, zy, eu, zz, ab, zA, ev, zB float64
	var az2, az3, zC, zD, ew, zE, zF, zG, zH, az4, az5, zI, zJ, zK, zL, zM float64
	var i, zN, ac, zO, ex, zP, az6, az7, ad, zQ, ey, zR, zS, az8, ae, zT float64
	var ez, zU, af, zV, eA, zW, az9, aAa, zX, aAb, zY, zZ, z0, aAc, z1, z2 float64
	var z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, ag, Ad, eB, Ae, Af, Ag float64
	var Ah, ah, Ai, eC, Aj, Ak, aAd, ai, Al, eD, Am, aj, An, eE, Ao, aAe float64
	var aAf, Ap, Aq, Ar, As, aAg, aAh, aAi, ak, At, eF, Au, aAj, aAk, aAl, al float64
	var Av, eG, Aw, A, aAm, aAn, am, Ax, eH, Ay, an, Az, eI, AA, aAo, AB float64
	var AC, ao, AD, eJ, AE, aAp, D, AF, eK, AG, aAq, E, AH, eL, AI, aAr float64
	var AJ, AK, aAs, AL, aAt, aAu, AM, aAv, AN, AO, ap, AP, eM, AQ, AR, AS float64
	var aq, AT, eN, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, eO, A5 float64
	var A6, A7, aAw, eP, aAx, A8, aAy, aAz, A9, Ba, aAA, Bb, Bc, Bd, Be, Bf float64
	var Bg, ar, Bh, eQ, Bi, Bj, Bk, Bl, Bm, Bn, as, Bo, eR, Bp, aAB, at float64
	var Bq, eS, Br, aAC, au, Bs, eT, Bt, av, Bu, eU, Bv, Bw, Bx, aw, By float64
	var eV, Bz, ax, BA, eW, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL float64
	var BM, BN, BO, ay, BP, eX, BQ, BR, aAD, aAE, BS, BT, az, BU, eY, BV float64
	var aAF, aAG, aAH, aA, BW, eZ, BX, aAI, aAJ, BY, e0, t, aAK, aAL, BZ, B0 float64
	var aAM, aAN, aB, B1, e1, B2, aC, B3, e2, B4, aD, B5, e3, B6, aAO, aAP float64
	var aE, B7, e4, B8, aF, B9, e5, Ca, Cb, Cc, e6, Cd, aAQ, aAR, aAS, aAT float64
	var aAU, Ce, Cf, aAV, aN, aAW, Cg, Ch, e7, Ci, aAX, Cj, Ck, aAY, Cl, Cm float64
	var aAZ, a5, Cn, Co, F, Cp, y, aA0, aA1, aA2, Cq, Cr, f, aA3, aA4, aA5 float64
	var aA6, aA7, aA8, aA9, aBa, aBb, aBc, Cs, Ct, Cu, Cv, Cw, Cx, aBd, aBe, Cy float64
	var Cz, CA, aBf, a6, CB, aBg, CC, CD, aBh, aBi, aBj, CE, CF, aBk, CG, CH float64
	var aBl, aBm, aBn, CI, CJ, G, CK, aG, CL, e8, CM, aBo, CN, CO, aH, CP float64
	var e9, CQ, aBp, CR, aBq, fa, CS, CT, CU, aI, CV, fb, CW, CX, CY, aJ float64
	var CZ, fc, C0, aBr, aBs float64
	_, _ = C7, C8
	C1 = m.G0
	b = C1 - 26608
	m.G0 = b
	if 33030144 <= uint32(b+24528) {
		goto aq
	}
	C2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C2-(b+24528)) < 131073 {
		goto aq
	}
	Fn1427(m, b+24528)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
aq:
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
	RM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = RN
	Fn3806(m, b+24496, b+19152, 150192, 1533896)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RR
	Fn1283(m, b+26592, l1, b+19136)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	RS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = RT
	Fn3806(m, b+26592, b+19120, 86328, 1533968)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cl
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = RU
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if cl != 1 {
		goto b2
	}
	if base.F64_eq(aM, float64(16)) != 0 {
		goto c
	}
	if base.F64_eq(aM, float64(15)) != 0 {
		goto c
	}
	if base.F64_eq(aM, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(aM, float64(11)) != 0 {
		goto x
	}
c:
	azs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = azs
	azt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = azt
	Fn1107(m, b+26592, l1, b+32)
	a = m.M
	RK = m.ExcPending
	if RK != 0 {
		goto a
	}
	RL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if RL == 0 {
		goto b3
	}
	yd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = yd
	ye = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = yd
	azu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = azu
	azv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = azv
	ci = b + 16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if cj < 6 {
		goto ar
	}
	if cj&2147483519 == 67 {
		goto ar
	}
	aBs = *(*float64)(unsafe.Add(a, uint32(ci)))
	if base.B2i32(cj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aBs) != 0) != 0 {
		ck = ci
		goto b4
	}
ar:
	ck = b
b4:
	azw = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = azw
	azx = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = azx
b:
	m.G0 = b + 26608
	return
a:
	return
x:
	jJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jJ
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = RW
	jK = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = jJ
	C9 = Fn3804(m, b+19104, b+19088)
	a = m.M
	if C9 != 0 {
		goto c
	}
	jL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = jL
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = RY
	jM = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = jL
	Da = Fn3804(m, b+19072, b+19056)
	a = m.M
	if Da != 0 {
		goto c
	}
	jN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = jN
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = R0
	jO = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = jN
	Db = Fn3804(m, b+19040, b+19024)
	a = m.M
	if Db != 0 {
		goto c
	}
	jP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jP
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = R2
	jQ = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = jP
	Dc = Fn3804(m, b+19008, b+18992)
	a = m.M
	if Dc != 0 {
		goto c
	}
	jR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jR
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = R4
	jS = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = jR
	Dd = Fn3804(m, b+18976, b+18960)
	a = m.M
	if Dd != 0 {
		goto c
	}
	jT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = jT
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = R6
	jU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = jT
	De = Fn3804(m, b+18944, b+18928)
	a = m.M
	if De != 0 {
		goto b5
	}
	jV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = jV
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = R8
	jW = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = jV
	Df = Fn3804(m, b+18864, b+18848)
	a = m.M
	if Df != 0 {
		goto b6
	}
	jX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = jX
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Sa
	jY = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = jX
	Dg = Fn3804(m, b+18048, b+18032)
	a = m.M
	if Dg != 0 {
		goto b7
	}
	jZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = jZ
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Sc
	j0 = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = jZ
	Dh = Fn3804(m, b+17344, b+17328)
	a = m.M
	if Dh != 0 {
		goto b8
	}
	j1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = j1
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Se
	j2 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = j1
	Di = Fn3804(m, b+16560, b+16544)
	a = m.M
	if Di != 0 {
		goto b9
	}
	j3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = j3
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Sg
	j4 = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = j3
	Dj = Fn3804(m, b+12304, b+12288)
	a = m.M
	if Dj != 0 {
		goto ca
	}
	j5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = j5
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Si
	j6 = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = j5
	Dk = Fn3804(m, b+10704, b+10688)
	a = m.M
	if Dk != 0 {
		goto cb
	}
	j7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = j7
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Sk
	j8 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = j7
	Dl = Fn3804(m, b+8960, b+8944)
	a = m.M
	if Dl != 0 {
		goto cc
	}
	j9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = j9
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Sm
	ka = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = j9
	Dm = Fn3804(m, b+5856, b+5840)
	a = m.M
	if Dm != 0 {
		goto cd
	}
	kb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = kb
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = So
	kc = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = kb
	Dn = Fn3804(m, b+5600, b+5584)
	a = m.M
	if Dn != 0 {
		goto ce
	}
	kd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = kd
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Sq
	ke = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = kd
	Do = Fn3804(m, b+5472, b+5456)
	a = m.M
	if Do != 0 {
		goto cf
	}
	kf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = kf
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Ss
	kg = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kf
	Dp = Fn3804(m, b+2144, b+2128)
	a = m.M
	if Dp != 0 {
		goto as
	}
	kh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = kh
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Su
	ki = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kh
	Dq = Fn3804(m, b+2112, b+2096)
	a = m.M
	if Dq != 0 {
		goto as
	}
	kj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = kj
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Sw
	kk = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kj
	Dr = Fn3804(m, b+800, b+784)
	a = m.M
	if Dr != 0 {
		goto cg
	}
	kl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = kl
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Sy
	km = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kl
	Ds = Fn3804(m, b+480, b+464)
	a = m.M
	if Ds != 0 {
		goto ch
	}
	kn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = kn
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = SA
	ko = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kn
	Dt = Fn3804(m, b+416, b+400)
	a = m.M
	if Dt != 0 {
		goto ci
	}
	SB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = SC
	Fn3806(m, b+26592, b+256, 86328, 1572056)
	a = m.M
	Du = m.ExcPending
	if Du != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = kp
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = SD
	a7 = base.I32_wrap_i64(kp)
	if a7 < 6 {
		goto y
	}
	azy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if base.B2i32(a7 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(azy) == 0) != 0 {
		goto y
	}
	if a7|128 == 195 {
		goto y
	}
	kq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = kq
	kr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = kr
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SF
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kr
	Fn1765(m, b+26592, b+240, b+224)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = SH
cj:
	sN = 4686670512418455552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = sN
	sO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sO
	amj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = amj
	amk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = amk
	Fn1710(m, b+26592, b+208, b+192)
	a = m.M
	Lq = m.ExcPending
	if Lq != 0 {
		goto a
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sP
	aml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aml
	bT = base.I32_wrap_i64(sP)
	if bT < 6 {
		goto z
	}
	aAJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.B2i32(bT == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aAJ) == 0) != 0 {
		goto z
	}
	if bT|128 == 195 {
		goto z
	}
	sQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sQ
	sR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = sR
	amm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = amm
	amn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = amn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sR
	Fn1765(m, b+26592, b+176, b+160)
	a = m.M
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
	amo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = amo
	amp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = amp
ck:
	sS = 4686671611930083328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = sS
	sT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = sT
	ams = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ams
	amt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = amt
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sT
	Fn1710(m, b+26592, b+144, b+128)
	a = m.M
	Ls = m.ExcPending
	if Ls != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sV
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	Fn1509(m, b+19216, b+112, b+96, b+80, b+64)
	a = m.M
	Lt = m.ExcPending
	if Lt != 0 {
		goto a
	}
	amu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = amu
	amv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = amv
	Fn3692(m, b+48)
	a = m.M
	Lu = m.ExcPending
	if Lu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	aO = base.I32_trunc_sat_f64_u(aM)
	H = base.I32_wrap_i64(cl)
	C7 = base.B2i32(H != 1)
	if H != 1 {
		goto cl
	}
	if aO == 16 {
		goto c
	}
cl:
	if H != 1 {
		goto cm
	}
	if aO == 15 {
		goto c
	}
cm:
	C8 = base.B2i32(H != 1)
	if H != 1 {
		goto cn
	}
	if aO == 0 {
		goto c
	}
cn:
	if H != 1 {
		goto x
	}
	if aO == 11 {
		goto c
	}
	goto x
co:
	Fn3694(m, 42, 85048)
	a = m.M
	RJ = m.ExcPending
	if RJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	azm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = azm
	azn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = azn
	Fn1107(m, b+26592, l1, b+18096)
	a = m.M
	RH = m.ExcPending
	if RH != 0 {
		goto a
	}
	RI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if RI == 0 {
		goto cp
	}
	yb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = yb
	yc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = yb
	azo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = azo
	azp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = azp
	cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	if cg < 6 {
		goto at
	}
	if cg&2147483519 == 67 {
		goto at
	}
	aBr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if base.B2i32(cg != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aBr) != 0) != 0 {
		ch = b + 18080
		goto cq
	}
at:
	ch = b + 18064
cq:
	azq = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = azq
	azr = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = azr
	goto b
B:
	x2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = x2
	x3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = x2
	ayM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = ayM
	ayN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = ayN
	Rt = Fn3804(m, b+18320, b+18304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	fa = base.F64_convert_i32_s(Rt)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fa
	CS = float64(0)
	if base.F64_gt(fa, CS)|base.F64_lt(fa, CS) != 0 {
		goto cr
	}
	ayO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = ayO
	ayP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = ayP
	Fn3806(m, b+26592, b+18288, 149152, 1542536)
	a = m.M
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = x5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = x5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = x4
	Fn3806(m, b+26592, b+18272, 155504, 1542608)
	a = m.M
	Rv = m.ExcPending
	if Rv != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a4
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = x6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = x6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	if 1 < uint64(a4+-1) {
		goto cs
	}
	CT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	CU = float64(0)
	if base.F64_gt(CT, CU)|base.F64_lt(CT, CU) == 1 {
		goto au
	}
C:
	ay3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ay3
	ay4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ay4
cr:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d6
	ay5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ay5
	if 1 < uint64(d6+-1) {
		goto ct
	}
	CX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	CY = float64(0)
	if base.F64_gt(CX, CY)|base.F64_lt(CX, CY) != 1 {
		goto D
	}
av:
	azk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = azk
	azl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = azl
	goto A
p:
	ayG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayG
	ayH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ayH
	Rs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Rs == 0 {
		goto cu
	}
	x0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = x0
	x1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = x0
	ayI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ayI
	ayJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = ayJ
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	if ce < 6 {
		goto aw
	}
	if ce&2147483519 == 67 {
		goto aw
	}
	aBq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if base.B2i32(ce != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aBq) != 0) != 0 {
		cf = b + 17376
		goto cv
	}
aw:
	cf = b + 17360
cv:
	ayK = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ayK
	ayL = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ayL
	goto b
E:
	ayi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = ayi
	ayj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = ayj
	Fn3806(m, b+26592, b+17536, 159616, 1545056)
	a = m.M
	Ro = m.ExcPending
	if Ro != 0 {
		goto a
	}
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xZ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = xY
	*(*int64)(unsafe.Add(a, uint32(l4))) = xZ
	ayk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = ayk
	ayl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = ayl
	aym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = aym
	ayn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = ayn
	jC = Fn3804(m, b+17520, b+17504)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if jC != 0 {
		goto cw
	}
	CR = float64(1)
cx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CR
	if jC != 0 {
		goto cy
	}
	ayo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ayo
	ayp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = ayp
	Fn28(m, b+26592, b+17488)
	a = m.M
	Rp = m.ExcPending
	if Rp != 0 {
		goto a
	}
	ayq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ayq
	ayr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ayr
cy:
	ays = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = ays
	ayt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = ayt
	Fn1107(m, b+26592, l1, b+17472)
	a = m.M
	Rq = m.ExcPending
	if Rq != 0 {
		goto a
	}
	ayu = *(*int64)(unsafe.Add(a, uint32(l5)))
	ayv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ayw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = ayw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = ayv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ayu
	ayx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = ayx
	ayy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ayz = *(*int64)(unsafe.Add(a, uint32(l4)))
	ayA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ayA
	ayB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = ayB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = ayz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = ayy
	ayC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = ayC
	ayD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = ayD
	Fn245(m, b+26592, l1, b+17456, b+17440, b+17424, b+17408, b+17392)
	a = m.M
	Rr = m.ExcPending
	if Rr != 0 {
		goto a
	}
	ayE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ayE
	ayF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ayF
	goto p
cz:
	Fn3694(m, 42, 85048)
	a = m.M
	Rn = m.ExcPending
	if Rn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn3694(m, 42, 85048)
	a = m.M
	Rm = m.ExcPending
	if Rm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = ax2
	ax3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = ax3
	Fn1107(m, b+26592, l1, b+16944)
	a = m.M
	Rg = m.ExcPending
	if Rg != 0 {
		goto a
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Rh == 0 {
		goto cz
	}
	xS = 4684354666052452352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = xS
	xT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = xT
	ax4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ax4
	ax5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ax5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = xS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = xT
	Fn1777(m, b+26592, b+16928, b+16912, 1568779969)
	a = m.M
	Ri = m.ExcPending
	if Ri != 0 {
		goto a
	}
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xU
	ax6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ax6
	if xU == 1 {
		jz = b + 24336
		goto cB
	}
	ax7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ax7
	ax8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ax8
	Fn1523(m, b+26576, b+16896)
	a = m.M
	Rj = m.ExcPending
	if Rj != 0 {
		goto a
	}
	jz = b + 26576
cB:
	aH = *(*float64)(unsafe.Add(a, uint32(jz)))
	if base.F64_lt(base.F64_abs(aH), float64(9.223372036854776e+18)) == 0 {
		goto cC
	}
	jB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
cD:
	xV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = xV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = base.F64_convert_i32_s(jB & -33554433)
	ax9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = ax9
	aya = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = aya
	ayb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = ayb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = xV
	Fn1559(m, b+26592, b+16880, 148856, b+16864, 1549160, 1)
	a = m.M
	Rk = m.ExcPending
	if Rk != 0 {
		goto a
	}
	ayc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayc
	ayd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ayd
	Rl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Rl == 0 {
		goto cE
	}
	xW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = xW
	xX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = xX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = xX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = xW
	aye = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = aye
	ayf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = ayf
	cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	if cc < 6 {
		goto ax
	}
	if cc&2147483519 == 67 {
		goto ax
	}
	aBp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	if base.B2i32(cc != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aBp) != 0) != 0 {
		cd = b + 16848
		goto cF
	}
ax:
	cd = b + 16832
cF:
	ayg = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ayg
	ayh = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ayh
	goto b
ay:
	Fn752(m, b+26592, l1)
	a = m.M
	Q8 = m.ExcPending
	if Q8 != 0 {
		goto a
	}
	axy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = axy
	axz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = axz
	axA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = axA
	axB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = axB
	Fn755(m, b+23312, l1, b+17120)
	a = m.M
	Q9 = m.ExcPending
	if Q9 != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	if 1 < uint64(xP+-1) {
		goto cG
	}
	CN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	CO = float64(0)
	if base.F64_gt(CN, CO)|base.F64_lt(CN, CO) == 1 {
		goto az
	}
aA:
	axI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = axI
	axJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = axJ
	xQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = xQ
	xR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = xR
	axK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = axK
	axL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = axL
	axM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = axM
	axN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = axN
	axO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = axO
	axP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = axP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = xR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = xQ
	Fn31(m, b+26592, l1, b+17072, b+17056, b+17040, b+17024, b+17008)
	a = m.M
	Rc = m.ExcPending
	if Rc != 0 {
		goto a
	}
	axQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = axQ
	axR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = axR
	Rd = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Rd == 0 {
		goto cA
	}
	axS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = axS
	axT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = axT
	axU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = axU
	axV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = axV
	Fn1559(m, b+26592, b+16992, 147208, b+16976, 1549088, 1)
	a = m.M
	Re = m.ExcPending
	if Re != 0 {
		goto a
	}
	axW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = axW
	axX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = axX
	axY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = axY
	axZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = axZ
	Fn28(m, b+26592, b+16960)
	a = m.M
	Rf = m.ExcPending
	if Rf != 0 {
		goto a
	}
	ax0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ax0
	ax1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ax1
	goto q
m:
	aw0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = aw0
	aw1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = aw1
	Fn1107(m, b+26592, l1, b+12848)
	a = m.M
	QW = m.ExcPending
	if QW != 0 {
		goto a
	}
	QX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if QX == 0 {
		goto cH
	}
	xB = 4684354666052452352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = xB
	xC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = xC
	aw2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = aw2
	aw3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = aw3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = xB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = xC
	Fn1777(m, b+26592, b+12832, b+12816, 1568779969)
	a = m.M
	QY = m.ExcPending
	if QY != 0 {
		goto a
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = xD
	aw4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aw4
	if xD == 1 {
		jw = b + 24208
		goto cI
	}
	aw5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = aw5
	aw6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = aw6
	Fn1523(m, b+26576, b+12800)
	a = m.M
	QZ = m.ExcPending
	if QZ != 0 {
		goto a
	}
	jw = b + 26576
cI:
	aG = *(*float64)(unsafe.Add(a, uint32(jw)))
	if base.F64_lt(base.F64_abs(aG), float64(9.223372036854776e+18)) == 0 {
		goto cJ
	}
	jy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
cK:
	xE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = xE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = base.F64_convert_i32_s(jy & -33554433)
	aw7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = aw7
	aw8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aw8
	aw9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aw9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = xE
	Fn1559(m, b+26592, b+12784, 148856, b+12768, 1553480, 1)
	a = m.M
	Q0 = m.ExcPending
	if Q0 != 0 {
		goto a
	}
	axa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = axa
	axb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = axb
	axc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = axc
	axd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = axd
	Fn3806(m, b+26592, b+12752, 86568, 1553552)
	a = m.M
	Q1 = m.ExcPending
	if Q1 != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xG
	xH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = xH
	xI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = xI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = xI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = xH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xF
	axe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = axe
	axf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = axf
	Q2 = Fn3804(m, b+12736, b+12720)
	a = m.M
	if Q2 == 0 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
cM:
	axi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = axi
	axj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = axj
	axk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = axk
	axl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = axl
	Fn3806(m, b+26592, b+12688, 150192, 1553696)
	a = m.M
	Q4 = m.ExcPending
	if Q4 != 0 {
		goto a
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xM
	axm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = axm
	axn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = axn
	axo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = axo
	axp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = axp
	axq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = axq
	axr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = axr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = xM
	axs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = axs
	axt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = axt
	Fn245(m, b+26592, l1, b+12672, b+12656, b+12640, b+12624, b+12608)
	a = m.M
	Q5 = m.ExcPending
	if Q5 != 0 {
		goto a
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q6 == 0 {
		goto cN
	}
	xN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = xN
	xO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = xO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = xO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = xN
	axu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = axu
	axv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = axv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	if ca < 6 {
		goto aB
	}
	if ca&2147483519 == 67 {
		goto aB
	}
	aBo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	if base.B2i32(ca != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aBo) != 0) != 0 {
		cb = b + 12592
		goto cO
	}
aB:
	cb = b + 12576
cO:
	axw = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = axw
	axx = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = axx
	goto b
aC:
	Fn752(m, b+24352, l1)
	a = m.M
	Ol = m.ExcPending
	if Ol != 0 {
		goto a
	}
	aq6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = aq6
	aq7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = aq7
	Fn755(m, b+23072, l1, b+16368)
	a = m.M
	Om = m.ExcPending
	if Om != 0 {
		goto a
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	if 1 < uint64(u0+-1) {
		goto cP
	}
	Cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	Cr = float64(0)
	if base.F64_gt(Cq, Cr)|base.F64_lt(Cq, Cr) == 1 {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	B = *(*int32)(unsafe.Add(a, _consts[317]))
	d = B + l1
	u1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	aA3 = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aA3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = u1
	arc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = arc
	Fn3806(m, b+26592, b+16320, 91560, 1549592)
	a = m.M
	Op = m.ExcPending
	if Op != 0 {
		goto a
	}
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = u2
	Fn751(m, b+24368, b+16304)
	a = m.M
	Oq = m.ExcPending
	if Oq != 0 {
		goto a
	}
	ard = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = ard
	are = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = are
	Fn3806(m, b+26592, b+16288, 180120, 1549664)
	a = m.M
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u5
	arf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = arf
	arg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = arg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = u4
	Fn233(m, b+26592, l1, b+16272, b+16256)
	a = m.M
	Os = m.ExcPending
	if Os != 0 {
		goto a
	}
	arh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = arh
	ari = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = ari
	Fn3806(m, b+26592, b+16240, 85088, 1549736)
	a = m.M
	Ot = m.ExcPending
	if Ot != 0 {
		goto a
	}
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = u6
	arj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = arj
	ark = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = ark
	Fn30(m, b+26592, b+16224)
	a = m.M
	Ou = m.ExcPending
	if Ou != 0 {
		goto a
	}
	arl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = arl
	arm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = arm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	aA4 = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = aA4
	u8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = u8
	arn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = arn
	aro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = aro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = u8
	arp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = arp
	Ov = Fn3804(m, b+16208, b+16192)
	a = m.M
	if Ov != 0 {
		goto cQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	aA5 = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = aA5
	u9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = u9
	arq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = arq
	arr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = arr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = u9
	ars = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = ars
	Ow = Fn3804(m, b+16096, b+16080)
	a = m.M
	if Ow == 0 {
		goto cR
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = va
	Fn3806(m, b+26592, b+16064, 214688, 1549880)
	a = m.M
	Ox = m.ExcPending
	if Ox != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dy
	vc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[346]))))
	aA6 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aA6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = vc
	art = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = art
	aru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = aru
	arv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = arv
	arw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = arw
	arx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = arx
	Fn2469(m, b+26592, b+16048, b+16032, b+16016, b+16000)
	a = m.M
	Oy = m.ExcPending
	if Oy != 0 {
		goto a
	}
	ary = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ary
	arz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = arz
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	wB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1216)))
	aBl = *(*float64)(unsafe.Add(a, uint32(d)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aBl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wB
	avn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = avn
	avo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = avo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = wB
	avp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = avp
	avq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = avq
	avr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = avr
	Fn2466(m, b+26592, b+14016, b+14000, b+13984)
	a = m.M
	PY = m.ExcPending
	if PY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	wC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1232)))
	aBm = *(*float64)(unsafe.Add(a, uint32(d)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aBm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wC
	avs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = avs
	avt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = avt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = wC
	avu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = avu
	avv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = avv
	avw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = avw
	Fn2466(m, b+26592, b+13968, b+13952, b+13936)
	a = m.M
	PZ = m.ExcPending
	if PZ != 0 {
		goto a
	}
	avx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = avx
	avy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = avy
	Fn3806(m, b+26592, b+13920, 146088, 1551968)
	a = m.M
	P0 = m.ExcPending
	if P0 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d2
	wD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = wD
	wE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = wE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = wD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = wE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = d1
	P1 = Fn3804(m, b+13904, b+13888)
	a = m.M
	if P1 != 0 {
		goto r
	}
cS:
	avz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = avz
	avA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = avA
	Fn3806(m, b+26592, b+13872, 86328, 1552040)
	a = m.M
	P2 = m.ExcPending
	if P2 != 0 {
		goto a
	}
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wG
	wH = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = wH
	wI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = wI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = wH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = wI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = wF
	P3 = Fn3804(m, b+13856, b+13840)
	a = m.M
	if P3 != 0 {
		goto cT
	}
	avB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = avB
	avC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = avC
	Fn3806(m, b+26592, b+13824, 86328, 1552112)
	a = m.M
	P4 = m.ExcPending
	if P4 != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wK
	wL = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = wL
	wM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = wM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = wK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = wJ
	P5 = Fn3804(m, b+13808, b+13792)
	a = m.M
	if P5 == 0 {
		goto cU
	}
cT:
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = wO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = wN
	Fn3806(m, b+26592, b+13776, 162680, 1552184)
	a = m.M
	P6 = m.ExcPending
	if P6 != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wP
	avD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = avD
	avE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = avE
	Fn3806(m, b+26592, b+13760, 147208, 1552256)
	a = m.M
	P7 = m.ExcPending
	if P7 != 0 {
		goto a
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = wS
	avF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = avF
	avG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = avG
	avH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = avH
	avI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = avI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = wR
	Fn2464(m, b+26592, b+13744, b+13728, b+13712)
	a = m.M
	P8 = m.ExcPending
	if P8 != 0 {
		goto a
	}
F:
	av2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = av2
	av3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = av3
	av4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = av4
	av5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = av5
	Qj = Fn3804(m, b+13552, b+13536)
	a = m.M
	if Qj != 0 {
		goto r
	}
	av6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = av6
	av7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = av7
	Fn3806(m, b+26592, b+13520, 149136, 1552760)
	a = m.M
	Qk = m.ExcPending
	if Qk != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = w7
	w8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = w8
	w9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = w7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = w6
	Ql = Fn3804(m, b+13504, b+13488)
	a = m.M
	if Ql == 0 {
		goto cV
	}
cW:
	av8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = av8
	av9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = av9
	Fn3806(m, b+26592, b+13472, 5712, 1552832)
	a = m.M
	Qm = m.ExcPending
	if Qm != 0 {
		goto a
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xb
	xc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = xc
	xd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = xc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = xa
	Qn = Fn3804(m, b+13456, b+13440)
	a = m.M
	if Qn != 0 {
		goto r
	}
	awa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = awa
	awb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = awb
	Fn3806(m, b+26592, b+13424, 5712, 1552904)
	a = m.M
	Qo = m.ExcPending
	if Qo != 0 {
		goto a
	}
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = xe
	awc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = awc
	awd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = awd
	Qp = Fn3804(m, b+13408, b+13392)
	a = m.M
	if Qp != 0 {
		goto r
	}
	awe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = awe
	awf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = awf
	Fn3806(m, b+26592, b+13376, 5712, 1552976)
	a = m.M
	Qq = m.ExcPending
	if Qq != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = d3
	Fn3806(m, b+26592, b+13360, 149136, 1552760)
	a = m.M
	Qr = m.ExcPending
	if Qr != 0 {
		goto a
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xh
	xi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = xi
	xj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = xh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = xg
	Qs = Fn3804(m, b+13344, b+13328)
	a = m.M
	if Qs != 0 {
		goto cW
	}
cV:
	awg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = awg
	awh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = awh
	Fn3806(m, b+26592, b+13312, 149136, 1553048)
	a = m.M
	Qt = m.ExcPending
	if Qt != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xk
	awi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = awi
	awj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = awj
	Fn3806(m, b+26592, b+13296, 5712, 1553120)
	a = m.M
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	awk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = awk
	awl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = awl
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Qv == 0 {
		goto cX
	}
	awm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = awm
	awn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = awn
	awo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = awo
	awp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = awp
	Fn1559(m, b+26592, b+13280, 5712, b+13264, 1553192, 1)
	a = m.M
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	awq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = awq
	awr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = awr
	aws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = aws
	awt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = awt
	Fn3806(m, b+26592, b+13248, 149136, 1553264)
	a = m.M
	Qx = m.ExcPending
	if Qx != 0 {
		goto a
	}
	awu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = awu
	awv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = awv
	b9 = b + 24480
cY:
	xm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = xm
	xn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = xm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = xo
	Qy = Fn3804(m, b+13168, b+13152)
	a = m.M
	if Qy == 0 {
		goto cS
	}
r:
	Qz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Qz == 0 {
		goto cZ
	}
	aww = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = aww
	awx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = awx
	awy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = awy
	awz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = awz
	Fn1559(m, b+26592, b+13136, 147208, b+13120, 1553336, 1)
	a = m.M
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	awA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = awA
	awB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = awB
	awC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = awC
	awD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = awD
	awE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = awE
	awF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = awF
	awG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = awG
	awH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = awH
	Fn55(m, b+26592, l1, b+13104, b+13088, b+13072)
	a = m.M
	QB = m.ExcPending
	if QB != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aL|128 != 195 {
		goto f
	}
	aBn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	x = B + base.I32_trunc_sat_f64_u(aBn)
	QC = *(*int32)(unsafe.Add(a, uint32(x)))
	switch QC + -3 {
	case 0:
		goto c0
	default:
	case 2:
		goto c1
	case 3:
		goto c2
	case 5:
		goto c3
	}
f:
	G = float64(0)
s:
	xA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = G
	awX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = awX
	CK = float64(0)
	if base.F64_gt(G, CK)|base.F64_lt(G, CK) != 1 {
		goto m
	}
	awY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = awY
	awZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = awZ
	Fn28(m, b+26592, b+12864)
	a = m.M
	QV = m.ExcPending
	if QV != 0 {
		goto a
	}
	goto m
c4:
	Fn3694(m, 42, 85048)
	a = m.M
	Ok = m.ExcPending
	if Ok != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = aq0
	aq1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = aq1
	Fn1107(m, b+26592, l1, b+10752)
	a = m.M
	Oi = m.ExcPending
	if Oi != 0 {
		goto a
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Oj == 0 {
		goto c5
	}
	uY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = uY
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = uY
	aq2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = aq2
	aq3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = aq3
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	if b6 < 6 {
		goto aF
	}
	if b6&2147483519 == 67 {
		goto aF
	}
	aA2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	if base.B2i32(b6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA2) != 0) != 0 {
		b7 = b + 10736
		goto c6
	}
aF:
	b7 = b + 10720
c6:
	aq4 = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq4
	aq5 = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq5
	goto b
o:
	ao1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if ao1&4294967167 == 67 {
		goto aG
	}
	ao2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = ao2
	ao3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = ao3
	Fn3806(m, b+26592, b+12176, 147208, 1553912)
	a = m.M
	Nj = m.ExcPending
	if Nj != 0 {
		goto a
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tR
	tS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = tS
	tT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = tR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = tQ
	Nk = Fn3804(m, b+12160, b+12144)
	a = m.M
	if Nk == 0 {
		goto aG
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = s
	tU = 4686556987842887680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = tU
	tV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = s
	Fn1509(m, b+22400, b+12128, b+12112, b+12096, b+12080)
	a = m.M
	Nl = m.ExcPending
	if Nl != 0 {
		goto a
	}
	ao4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = ao4
	ao5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ao5
	Fn3692(m, b+12064)
	a = m.M
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = r
	tO = 4686653744866131968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = tO
	tP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = tO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = r
	Fn1509(m, b+21936, b+9824, b+9808, b+9792, b+9776)
	a = m.M
	Nh = m.ExcPending
	if Nh != 0 {
		goto a
	}
	aoZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = aoZ
	ao0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = ao0
	Fn3692(m, b+9760)
	a = m.M
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = q
	tM = 4686657593156829184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = tM
	tN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = q
	Fn1509(m, b+21840, b+9904, b+9888, b+9872, b+9856)
	a = m.M
	Nf = m.ExcPending
	if Nf != 0 {
		goto a
	}
	aoX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = aoX
	aoY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = aoY
	Fn3692(m, b+9840)
	a = m.M
	Ng = m.ExcPending
	if Ng != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = p
	tK = 4686653744866131968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = tK
	tL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = tL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = tL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = p
	Fn1509(m, b+21264, b+7968, b+7952, b+7936, b+7920)
	a = m.M
	Nd = m.ExcPending
	if Nd != 0 {
		goto a
	}
	aoV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = aoV
	aoW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = aoW
	Fn3692(m, b+7904)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = o
	tI = 4686529225174286336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = tI
	tJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = o
	Fn1509(m, b+21168, b+8048, b+8032, b+8016, b+8000)
	a = m.M
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	aoT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = aoT
	aoU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = aoU
	Fn3692(m, b+7984)
	a = m.M
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	an5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = an5
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = an6
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = an7
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = an8
	Fn3806(m, b+26592, b+2496, 216080, 1569824)
	a = m.M
	MX = m.ExcPending
	if MX != 0 {
		goto a
	}
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tw
	MY = Fn3786(m, b+2480, 206512, 7)
	a = m.M
	if MY != 0 {
		goto l
	}
	an9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aoa
	Fn3806(m, b+26592, b+2464, 216080, 1569896)
	a = m.M
	MZ = m.ExcPending
	if MZ != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ty
	M0 = Fn3786(m, b+2448, 216096, 9)
	a = m.M
	if M0 != 0 {
		goto l
	}
	tA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(tA+-1) {
		goto c7
	}
	Cb = *(*float64)(unsafe.Add(a, uint32(l6)))
	Cc = float64(0)
	if base.F64_gt(Cb, Cc)|base.F64_lt(Cb, Cc) == 1 {
		goto aI
	}
l:
	aof = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aof
	aog = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aog
	aoh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aoh
	aoi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aoi
	Fn26(m, b+26592, l1, b+2272, b+2256)
	a = m.M
	M3 = m.ExcPending
	if M3 != 0 {
		goto a
	}
	aoj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aoj
	aok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aok
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3600)))
	aAU = *(*float64)(unsafe.Add(a, uint32(e)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aAU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.I64_extend_i32_u(bY) & 255
	if 1 < uint32((bY+-1)&255) {
		goto c9
	}
	Ce = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Cf = float64(0)
	if base.F64_gt(Ce, Cf)|base.F64_lt(Ce, Cf) == 1 {
		goto aJ
	}
K:
	Na = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Na == 0 {
		goto da
	}
	aoL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aoL
	aoM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aoM
	aoN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aoN
	aoO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aoO
	bZ = b + 2176
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if b0 < 6 {
		goto aK
	}
	if b0&2147483519 == 67 {
		goto aK
	}
	aAV = *(*float64)(unsafe.Add(a, uint32(bZ)))
	if base.B2i32(b0 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAV) != 0) != 0 {
		b1 = bZ
		goto db
	}
aK:
	b1 = b + 2160
db:
	aoP = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoP
	aoQ = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aoQ
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	anY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[578]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = anY
	aAP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[579])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aAP
	anZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if anZ == 1 {
		iX = b + 24368
		goto dc
	}
	an0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = an0
	an1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = an1
	Fn1523(m, b+26592, b+2528)
	a = m.M
	MV = m.ExcPending
	if MV != 0 {
		goto a
	}
	iX = b + 26592
dc:
	aE = *(*float64)(unsafe.Add(a, uint32(iX)))
	if base.F64_lt(base.F64_abs(aE), float64(9.223372036854776e+18)) == 0 {
		goto dd
	}
	iZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
de:
	an2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if an2 == 1 {
		i0 = b + 24432
		goto df
	}
	an3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = an3
	an4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = an4
	Fn1523(m, b+26576, b+2512)
	a = m.M
	MW = m.ExcPending
	if MW != 0 {
		goto a
	}
	i0 = b + 26576
df:
	aF = *(*float64)(unsafe.Add(a, uint32(i0)))
	if base.F64_lt(base.F64_abs(aF), float64(9.223372036854776e+18)) == 0 {
		goto dg
	}
	i2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
dh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_s(i2 & iZ)
	goto aH
di:
	Fn3694(m, 42, 85048)
	a = m.M
	MU = m.ExcPending
	if MU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn3694(m, 42, 85048)
	a = m.M
	MT = m.ExcPending
	if MT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn3694(m, 42, 85048)
	a = m.M
	MS = m.ExcPending
	if MS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn3694(m, 42, 85048)
	a = m.M
	MR = m.ExcPending
	if MR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	Fn3694(m, 42, 85048)
	a = m.M
	MQ = m.ExcPending
	if MQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn3694(m, 42, 85048)
	a = m.M
	MP = m.ExcPending
	if MP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn3694(m, 42, 85048)
	a = m.M
	MO = m.ExcPending
	if MO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	amY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = amY
	amZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = amZ
	Fn3806(m, b+26592, b+3024, 211744, 1569104)
	a = m.M
	Mo = m.ExcPending
	if Mo != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s9
	ta = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = ta
	tb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ta
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = s8
	Mp = Fn3804(m, b+3008, b+2992)
	a = m.M
	if Mp != 0 {
		goto dp
	}
	am0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = am0
	am1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = am1
	Fn3806(m, b+26592, b+2928, 211744, 1569176)
	a = m.M
	Mq = m.ExcPending
	if Mq != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dn
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(l4))) = dn
	*(*int64)(unsafe.Add(a, uint32(l6))) = dn
	tc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = tc
	td = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = td
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = tc
	am2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = am2
	am3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = am3
	BY = float64(1)
	Mr = Fn3804(m, b+2912, b+2896)
	a = m.M
	if Mr != 0 {
		e0 = BY
		goto aL
	}
dq:
	am4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = am5
	Fn3806(m, b+26592, b+2880, 147936, 1569248)
	a = m.M
	Ms = m.ExcPending
	if Ms != 0 {
		goto a
	}
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tf
	tg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = tg
	th = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = th
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = th
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = te
	Mt = Fn3804(m, b+2864, b+2848)
	a = m.M
	if Mt != 0 {
		goto dr
	}
	e0 = float64(0)
aL:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l6))) = e0
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if Mw == 0 {
		goto dl
	}
	ana = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = anc
	and = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = and
	Fn1559(m, b+26592, b+2784, 211728, b+2768, 1569392, 1)
	a = m.M
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	ane = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ane
	anf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = anf
	ang = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = anh
	Fn3806(m, b+26592, b+2752, 149136, 1569464)
	a = m.M
	My = m.ExcPending
	if My != 0 {
		goto a
	}
	ani = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = anj
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Mz == 0 {
		goto dk
	}
	ank = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = anl
	anm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = anm
	ann = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ann
	Fn1559(m, b+26592, b+2736, 211744, b+2720, 1569536, 1)
	a = m.M
	MA = m.ExcPending
	if MA != 0 {
		goto a
	}
	ano = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ano
	anp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = anp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	anq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = anr
	MB = *(*int32)(unsafe.Add(a, _consts[317]))
	e = MB + l1
	tm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[586]))))
	aAK = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[587])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aAK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = tm
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = tm
	ans = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ans
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a1
	Fn2475(m, b+26592, b+2704, b+2688)
	a = m.M
	MC = m.ExcPending
	if MC != 0 {
		goto a
	}
	ant = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ant
	anu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = anu
	MD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if MD == 0 {
		goto dj
	}
	anv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = anv
	anw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = anw
	anx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = anx
	anz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = anz
	Fn1559(m, b+26592, b+2672, 216208, b+2656, 1569608, 1)
	a = m.M
	ME = m.ExcPending
	if ME != 0 {
		goto a
	}
	anA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = anB
	MF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if MF == 0 {
		goto di
	}
	tn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = tn
	to = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = to
	anC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = anC
	anD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = anD
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = to
	Fn1559(m, b+26592, b+2640, 149136, b+2624, 1569680, 1)
	a = m.M
	MG = m.ExcPending
	if MG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	tp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[592]))))
	aAL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[593])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aAL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = tp
	anE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = anE
	Fn3806(m, b+26592, b+2608, 91560, 1569752)
	a = m.M
	MH = m.ExcPending
	if MH != 0 {
		goto a
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tq
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(ts+-1) {
		goto ds
	}
	BZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	B0 = float64(0)
	if base.F64_gt(BZ, B0)|base.F64_lt(BZ, B0) == 1 {
		goto aM
	}
	goto L
M:
	amC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = amC
	amD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = amD
	Fn3806(m, b+26592, b+3168, 216248, 1568816)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s3
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = s2
	*(*int64)(unsafe.Add(a, uint32(l4))) = s3
	s4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = s4
	s5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = s4
	amE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = amE
	amF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = amF
	Mh = Fn3804(m, b+3152, b+3136)
	a = m.M
	if Mh != 0 {
		goto dt
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Mi == 0 {
		goto do
	}
	amG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = amG
	amH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = amH
	amI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = amI
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = amJ
	Fn1559(m, b+26592, b+3088, 149136, b+3072, 1568888, 1)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto a
	}
	amK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = amK
	amL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = amL
du:
	amS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = amS
	amT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = amT
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if Mm == 0 {
		goto dm
	}
	amU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = amU
	amV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = amW
	amX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = amX
	Fn1559(m, b+26592, b+3056, 216248, b+3040, 1569032, 1)
	a = m.M
	Mn = m.ExcPending
	if Mn != 0 {
		goto a
	}
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s6
	goto j
dv:
	Fn3694(m, 42, 85048)
	a = m.M
	Mf = m.ExcPending
	if Mf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	Fn3694(m, 42, 85048)
	a = m.M
	Me = m.ExcPending
	if Me != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn3694(m, 42, 85048)
	a = m.M
	Md = m.ExcPending
	if Md != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	Fn3694(m, 42, 85048)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn3694(m, 42, 85048)
	a = m.M
	Mb = m.ExcPending
	if Mb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn3694(m, 42, 85048)
	a = m.M
	Ma = m.ExcPending
	if Ma != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn3694(m, 42, 85048)
	a = m.M
	L8 = m.ExcPending
	if L8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	Fn3694(m, 42, 85048)
	a = m.M
	L7 = m.ExcPending
	if L7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	Fn3694(m, 42, 85048)
	a = m.M
	L6 = m.ExcPending
	if L6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn3694(m, 42, 85048)
	a = m.M
	L5 = m.ExcPending
	if L5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	Fn3694(m, 42, 85048)
	a = m.M
	L3 = m.ExcPending
	if L3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	Fn3694(m, 42, 85048)
	a = m.M
	L2 = m.ExcPending
	if L2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn3694(m, 42, 85048)
	a = m.M
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	Fn3694(m, 42, 85048)
	a = m.M
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn3694(m, 42, 85048)
	a = m.M
	LY = m.ExcPending
	if LY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn3694(m, 42, 85048)
	a = m.M
	LX = m.ExcPending
	if LX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn3694(m, 42, 85048)
	a = m.M
	LW = m.ExcPending
	if LW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn3694(m, 42, 85048)
	a = m.M
	LV = m.ExcPending
	if LV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn3694(m, 42, 85048)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn3694(m, 42, 85048)
	a = m.M
	LT = m.ExcPending
	if LT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Fn3694(m, 42, 85048)
	a = m.M
	LS = m.ExcPending
	if LS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn3694(m, 42, 85048)
	a = m.M
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn3694(m, 42, 85048)
	a = m.M
	LQ = m.ExcPending
	if LQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn3694(m, 42, 85048)
	a = m.M
	LP = m.ExcPending
	if LP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn3694(m, 42, 85048)
	a = m.M
	LO = m.ExcPending
	if LO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn3694(m, 42, 85048)
	a = m.M
	LN = m.ExcPending
	if LN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn3694(m, 42, 85048)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = n
	s0 = 4686661716325433344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = s0
	s1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = n
	Fn1509(m, b+21456, b+9232, b+9216, b+9200, b+9184)
	a = m.M
	LK = m.ExcPending
	if LK != 0 {
		goto a
	}
	amA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = amA
	amB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = amB
	Fn3692(m, b+9168)
	a = m.M
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn3694(m, 42, 85048)
	a = m.M
	LJ = m.ExcPending
	if LJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	Fn3694(m, 42, 85048)
	a = m.M
	LI = m.ExcPending
	if LI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	Fn3694(m, 42, 85048)
	a = m.M
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	Fn3694(m, 42, 85048)
	a = m.M
	LG = m.ExcPending
	if LG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn3694(m, 42, 85048)
	a = m.M
	LF = m.ExcPending
	if LF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	Fn3694(m, 42, 85048)
	a = m.M
	LE = m.ExcPending
	if LE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = l
	sY = 4686556987842887680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = sY
	sZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = l
	Fn1509(m, b+23200, b+12512, b+12496, b+12480, b+12464)
	a = m.M
	LC = m.ExcPending
	if LC != 0 {
		goto a
	}
	amy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = amy
	amz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = amz
	Fn3692(m, b+12448)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn3694(m, 42, 85048)
	a = m.M
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = k
	sW = 4686556987842887680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = sW
	sX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = k
	Fn1509(m, b+23440, b+16768, b+16752, b+16736, b+16720)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	amw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = amx
	Fn3692(m, b+16704)
	a = m.M
	LA = m.ExcPending
	if LA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	Fn3694(m, 42, 85048)
	a = m.M
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	Fn3694(m, 42, 85048)
	a = m.M
	Lx = m.ExcPending
	if Lx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	Fn3694(m, 42, 85048)
	a = m.M
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn3694(m, 42, 85048)
	a = m.M
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	amh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = amh
	ami = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ami
	goto cj
ci:
	Lk = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Lk == 0 {
		goto dv
	}
	sH = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = sH
	sI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = sI
	al1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sI
	Fn1777(m, b+26592, b+384, b+368, -1554927784)
	a = m.M
	Ll = m.ExcPending
	if Ll != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = sJ
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = al3
	if sJ == 1 {
		iL = b + 24208
		goto ea
	}
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al4
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al5
	Fn1523(m, b+26576, b+352)
	a = m.M
	Lm = m.ExcPending
	if Lm != 0 {
		goto a
	}
	iL = b + 26576
ea:
	aA = *(*float64)(unsafe.Add(a, uint32(iL)))
	if base.F64_lt(base.F64_abs(aA), float64(9.223372036854776e+18)) == 0 {
		goto eb
	}
	iN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
ec:
	sK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = sK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = base.F64_convert_i32_s(iN | 33554432)
	al6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al6
	al7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al7
	al8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sK
	Fn1559(m, b+26592, b+336, 48512, b+320, 1571984, 1)
	a = m.M
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	al9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al9
	ama = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ama
	amb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = amb
	amc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = amc
	Fn1107(m, b+26592, l1, b+304)
	a = m.M
	Lo = m.ExcPending
	if Lo != 0 {
		goto a
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Lp == 0 {
		goto ed
	}
	sL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = sL
	sM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sL
	amd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ame
	bQ = b + 288
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if bR < 6 {
		goto aN
	}
	if bR&2147483519 == 67 {
		goto aN
	}
	aAI = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(bR != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAI) != 0) != 0 {
		bS = bQ
		goto ee
	}
aN:
	bS = b + 272
ee:
	amf = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amf
	amg = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = amg
	goto b
ch:
	Lj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Lj == 0 {
		goto ef
	}
	sF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = sF
	sG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sF
	alX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alX
	alY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = alY
	bN = b + 448
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO < 6 {
		goto aO
	}
	if bO&2147483519 == 67 {
		goto aO
	}
	aAH = *(*float64)(unsafe.Add(a, uint32(bN)))
	if base.B2i32(bO != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAH) != 0) != 0 {
		bP = bN
		goto eg
	}
aO:
	bP = b + 432
eg:
	alZ = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alZ
	al0 = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al0
	goto b
cg:
	di = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = di
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(l6))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = di
	aly = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aly
	alz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = alz
	iF = Fn3804(m, b+768, b+752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if iF != 0 {
		goto eh
	}
	BS = float64(1)
ei:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = BS
	if iF != 0 {
		goto ej
	}
	alA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = alA
	alB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = alB
	Fn3806(m, b+26592, b+736, 149152, 1571624)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sq
	Fn3806(m, b+26592, b+720, 90520, 1571696)
	a = m.M
	K8 = m.ExcPending
	if K8 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dl
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(l6))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dk
ej:
	alC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = alC
	alD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = alD
	Fn3806(m, b+26592, b+704, 149152, 1571768)
	a = m.M
	K9 = m.ExcPending
	if K9 != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = st
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = st
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ss
	Fn3806(m, b+26592, b+688, 90520, 1571840)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = su
	alE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = alE
	alF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = alF
	iG = Fn3804(m, b+672, b+656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if iG != 0 {
		goto ek
	}
	BT = float64(1)
el:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = BT
	if iG != 0 {
		goto em
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Lb == 0 {
		goto dw
	}
	sw = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = sw
	sx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = sx
	alG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = alG
	alH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = alH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sx
	Fn1777(m, b+26592, b+640, b+624, -1554927784)
	a = m.M
	Lc = m.ExcPending
	if Lc != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = sy
	alI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = alI
	if sy == 1 {
		iH = b + 24208
		goto en
	}
	alJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = alJ
	alK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = alK
	Fn1523(m, b+26576, b+608)
	a = m.M
	Ld = m.ExcPending
	if Ld != 0 {
		goto a
	}
	iH = b + 26576
en:
	az = *(*float64)(unsafe.Add(a, uint32(iH)))
	if base.F64_lt(base.F64_abs(az), float64(9.223372036854776e+18)) == 0 {
		goto eo
	}
	iJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
ep:
	sz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = sz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = base.F64_convert_i32_s(iJ | 2048)
	alL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = alL
	alM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = alM
	alN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = alN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sz
	Fn1559(m, b+26592, b+592, 48512, b+576, 1571912, 1)
	a = m.M
	Le = m.ExcPending
	if Le != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sA
em:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(l1)
	Lf = *(*int32)(unsafe.Add(a, _consts[317]))
	iK = Lf + l1
	sC = int64(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[670]))))
	aAF = *(*float64)(unsafe.Add(a, uint32(iK)+uint32(_consts[671])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aAF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sC
	alO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = alO
	alP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = alP
	alQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = alQ
	Fn414(m, b+26592, l1, b+560, b+544)
	a = m.M
	Lg = m.ExcPending
	if Lg != 0 {
		goto a
	}
	alR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = alR
	alS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = alS
	Fn1107(m, b+26592, l1, b+528)
	a = m.M
	Lh = m.ExcPending
	if Lh != 0 {
		goto a
	}
	Li = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Li == 0 {
		goto eq
	}
	sD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = sD
	sE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sD
	alT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = alU
	bK = b + 512
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if bL < 6 {
		goto aP
	}
	if bL&2147483519 == 67 {
		goto aP
	}
	aAG = *(*float64)(unsafe.Add(a, uint32(bK)))
	if base.B2i32(bL != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAG) != 0) != 0 {
		bM = bK
		goto er
	}
aP:
	bM = b + 496
er:
	alV = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alV
	alW = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alW
	goto b
as:
	ajp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ajp
	ajq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ajq
	Fn431(m, b+26592, l1, b+2080)
	a = m.M
	Kc = m.ExcPending
	if Kc != 0 {
		goto a
	}
	ajr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ajs
	Fn428(m, b+26592, l1, b+2064)
	a = m.M
	Kd = m.ExcPending
	if Kd != 0 {
		goto a
	}
	ajt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ajt
	aju = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aju
	Fn3806(m, b+26592, b+2048, 149152, 1570040)
	a = m.M
	Ke = m.ExcPending
	if Ke != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rl
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rl
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rk
	Kf = Fn3804(m, b+2032, b+2016)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a0
	if Kf != 0 {
		goto es
	}
	Bl = float64(1)
et:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bl
	ajv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ajv
	ajw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ajw
	Kg = Fn3804(m, b+2000, b+1984)
	a = m.M
	if Kg != 0 {
		goto eu
	}
	ajx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ajx
	ajy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ajy
	Fn3806(m, b+26592, b+1888, 149152, 1570112)
	a = m.M
	Kh = m.ExcPending
	if Kh != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rn
	ro = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = ro
	rp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rm
	Ki = Fn3804(m, b+1872, b+1856)
	a = m.M
	if Ki != 0 {
		goto ev
	}
	Bm = float64(1)
ew:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Bm
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c7
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ajA
	ajB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ajB
	h8 = Fn3804(m, b+1840, b+1824)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c7
	if h8 != 0 {
		goto ex
	}
	Bn = float64(1)
ey:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Bn
	h9 = b + 24432
	if h8 != 0 {
		aK = h9
		goto N
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Kj == 0 {
		goto dA
	}
	rq = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = rq
	rr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = rr
	ajC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ajD
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = rr
	Fn1777(m, b+26592, b+1808, b+1792, -1554927784)
	a = m.M
	Kk = m.ExcPending
	if Kk != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rs
	ajE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ajE
	if rs == 1 {
		ia = b + 24208
		goto ez
	}
	ajF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ajG
	Fn1523(m, b+26576, b+1776)
	a = m.M
	Kl = m.ExcPending
	if Kl != 0 {
		goto a
	}
	ia = b + 26576
ez:
	as = *(*float64)(unsafe.Add(a, uint32(ia)))
	if base.F64_lt(base.F64_abs(as), float64(9.223372036854776e+18)) == 0 {
		goto eA
	}
	ic = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
eB:
	rt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = rt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = base.F64_convert_i32_s(ic | 8192)
	ajH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ajJ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = rt
	Fn1559(m, b+26592, b+1760, 48512, b+1744, 1570184, 1)
	a = m.M
	Km = m.ExcPending
	if Km != 0 {
		goto a
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ru
	aK = h9
N:
	ajU = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ajV
	aAC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_eq(aAC, float64(0)) != 0 {
		goto eC
	}
	ajW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ajW == 1 {
		ii = l6
		goto eD
	}
	ajX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ajY
	Fn1523(m, b+26592, b+1712)
	a = m.M
	Kr = m.ExcPending
	if Kr != 0 {
		goto a
	}
	ii = b + 26592
eD:
	au = *(*float64)(unsafe.Add(a, uint32(ii)))
	if base.F64_lt(base.F64_abs(au), float64(9.223372036854776e+18)) == 0 {
		goto eE
	}
	ik = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	il = int32(uint32(ik)>>29) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(il)
	if il == 0 {
		goto eG
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Ks != 9 {
		goto eH
	}
	ajZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ajZ
	aj0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aj0
	Fn1996(m, b+26592, b+1680)
	a = m.M
	Kt = m.ExcPending
	if Kt != 0 {
		goto a
	}
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aj1
	aj2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aj2
eI:
	aj7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if aj7 == 1 {
		im = b + 24416
		goto eJ
	}
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aj8
	aj9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aj9
	Fn1523(m, b+26592, b+1664)
	a = m.M
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	im = b + 26592
eJ:
	av = *(*float64)(unsafe.Add(a, uint32(im)))
	if base.F64_lt(base.F64_abs(av), float64(9.223372036854776e+18)) == 0 {
		goto eK
	}
	io = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
eL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(int32(uint32(io^-1)>>7) & 1)
eG:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c8
	aka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aka
	if 1 < uint64(c8+-1) {
		goto eM
	}
	Bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	Bx = float64(0)
	if base.F64_gt(Bw, Bx)|base.F64_lt(Bw, Bx) == 1 {
		goto aQ
	}
O:
	aku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = akv
eN:
	akA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = akA
	akB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = akB
	Fn3806(m, b+26592, b+1504, 147224, 1570544)
	a = m.M
	KF = m.ExcPending
	if KF != 0 {
		goto a
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rK
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = rJ
	*(*int64)(unsafe.Add(a, uint32(l6))) = rK
	rL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = rL
	rM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rL
	akC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = akD
	iw = Fn3804(m, b+1488, b+1472)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if iw != 0 {
		goto eO
	}
	BC = float64(1)
eP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BC
	if iw != 0 {
		goto eQ
	}
	akE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = akE
	akF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = akF
	akG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = akH
	Fn3806(m, b+26592, b+1456, 172640, 1570616)
	a = m.M
	KG = m.ExcPending
	if KG != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rO
	akI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = akI
	akJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = akJ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = rN
	Fn743(m, b+26592, l1, b+1440, b+1424)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	akK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = akK
	akL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = akL
eQ:
	c9 = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = c9
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l6))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c9
	akM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = akM
	akN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = akN
	ix = Fn3804(m, b+1408, b+1392)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if ix != 0 {
		goto eR
	}
	BD = float64(1)
eS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = BD
	if ix != 0 {
		goto eT
	}
	akO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = akP
	Fn3806(m, b+26592, b+1376, 149152, 1570688)
	a = m.M
	KI = m.ExcPending
	if KI != 0 {
		goto a
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rQ
	rR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = rR
	rS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = rQ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = rP
	KJ = Fn3804(m, b+1360, b+1344)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if KJ != 0 {
		goto eU
	}
	BE = float64(1)
eV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = BE
eT:
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = db
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = akQ
	if 1 < uint64(db+-1) {
		goto eW
	}
	BF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	BG = float64(0)
	if base.F64_gt(BF, BG)|base.F64_lt(BF, BG) == 1 {
		goto aR
	}
P:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dc
	akV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = akV
	if 1 < uint64(dc+-1) {
		goto eX
	}
	BI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	BJ = float64(0)
	if base.F64_gt(BI, BJ)|base.F64_lt(BI, BJ) == 1 {
		goto aS
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	ak0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak1
	Fn3806(m, b+26592, b+1184, 149152, 1571120)
	a = m.M
	KS = m.ExcPending
	if KS != 0 {
		goto a
	}
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = r4
	r5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r5
	r6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r3
	iy = Fn3804(m, b+1168, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if iy != 0 {
		goto eY
	}
	BK = float64(1)
eZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = BK
	if iy != 0 {
		goto e0
	}
	ak2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ak3
	Fn3806(m, b+26592, b+1136, 149152, 1571192)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r7
	Fn3806(m, b+26592, b+1120, 176368, 1571264)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = sa
	sb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = sb
	sc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = sb
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r9
	KV = Fn3804(m, b+1104, b+1088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if KV != 0 {
		goto e1
	}
	BL = float64(1)
e2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = BL
e0:
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = df
	ak4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak4
	if 1 < uint64(df+-1) {
		goto e3
	}
	BM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	BN = float64(0)
	if base.F64_gt(BM, BN)|base.F64_lt(BM, BN) == 1 {
		goto aT
	}
R:
	alb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = alb
	alc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = alc
	ald = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ald
	ale = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ale
	iz = Fn3804(m, b+1008, b+992)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	if iz != 0 {
		goto e4
	}
	BO = float64(1)
e5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = BO
	if iz != 0 {
		goto e6
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if K0 == 0 {
		goto dx
	}
	sf = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = sf
	sg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = sg
	alf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = alf
	alg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = alg
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sg
	Fn1777(m, b+26592, b+976, b+960, -1554927784)
	a = m.M
	K1 = m.ExcPending
	if K1 != 0 {
		goto a
	}
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = sh
	alh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = alh
	if sh == 1 {
		iA = b + 24208
		goto e7
	}
	ali = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = alj
	Fn1523(m, b+26576, b+944)
	a = m.M
	K2 = m.ExcPending
	if K2 != 0 {
		goto a
	}
	iA = b + 26576
e7:
	ay = *(*float64)(unsafe.Add(a, uint32(iA)))
	if base.F64_lt(base.F64_abs(ay), float64(9.223372036854776e+18)) == 0 {
		goto e8
	}
	iC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
e9:
	si = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = si
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = base.F64_convert_i32_s(iC | 2048)
	alk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = alk
	all = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = all
	alm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = alm
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = si
	Fn1559(m, b+26592, b+928, 48512, b+912, 1571552, 1)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = sj
e6:
	sl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = sl
	sm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = sl
	aln = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aln
	alo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = alo
	iD = Fn3804(m, b+896, b+880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	if iD != 0 {
		goto fa
	}
	BR = float64(1)
fb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = BR
	if iD != 0 {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(l1)
	K4 = *(*int32)(unsafe.Add(a, _consts[317]))
	iE = K4 + l1
	sn = int64(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[702]))))
	aAD = *(*float64)(unsafe.Add(a, uint32(iE)+uint32(_consts[703])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aAD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sn
	alp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = alp
	alq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = alq
	alr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = alr
	Fn400(m, b+26592, l1, b+864, b+848)
	a = m.M
	K5 = m.ExcPending
	if K5 != 0 {
		goto a
	}
	als = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = als
	alt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = alt
fc:
	K6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K6 == 0 {
		goto fd
	}
	so = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = so
	sp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = sp
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = sp
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = so
	alu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = alv
	bH = b + 832
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if bI < 6 {
		goto aU
	}
	if bI&2147483519 == 67 {
		goto aU
	}
	aAE = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.B2i32(bI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAE) != 0) != 0 {
		bJ = bH
		goto fe
	}
aU:
	bJ = b + 816
fe:
	alw = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alw
	alx = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alx
	goto b
cf:
	ae4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = ae5
	Fn432(m, b+26592, l1, b+5440)
	a = m.M
	Ip = m.ExcPending
	if Ip != 0 {
		goto a
	}
	ae6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = ae7
	Fn3806(m, b+26592, b+5424, 149152, 1560752)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cV
	pH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = pH
	pI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = cU
	Ir = Fn3804(m, b+5408, b+5392)
	a = m.M
	if Ir == 0 {
		goto ff
	}
	ae8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = ae8
	ae9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = ae9
	Fn1107(m, b+26592, l1, b+5376)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	It = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if It == 0 {
		goto fg
	}
	pJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = pJ
	pK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = pJ
	afa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = afa
	afb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = afb
	bw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[721])))
	if bw < 6 {
		goto aV
	}
	if bw&2147483519 == 67 {
		goto aV
	}
	aAl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[720])))
	if base.B2i32(bw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAl) != 0) != 0 {
		bx = b + 5360
		goto fh
	}
aV:
	bx = b + 5344
fh:
	afc = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afc
	afd = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = afd
	goto b
ce:
	aeU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = aeV
	Fn3806(m, b+26592, b+5568, 86568, 1560680)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = pD
	aeW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = aeW
	aeX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = aeX
	Fn414(m, b+26592, l1, b+5552, b+5536)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	aeY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = aeZ
	Fn1107(m, b+26592, l1, b+5520)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	Io = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Io == 0 {
		goto fi
	}
	pF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = pF
	pG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = pF
	ae0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = ae1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
	if bu < 6 {
		goto aW
	}
	if bu&2147483519 == 67 {
		goto aW
	}
	aAk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[734])))
	if base.B2i32(bu != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAk) != 0) != 0 {
		bv = b + 5504
		goto fj
	}
aW:
	bv = b + 5488
fj:
	ae2 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae3
	goto b
cd:
	aew = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = aex
	Fn23(m, b+26592, l1, b+5824)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	pr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = pr
	ps = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = ps
	aey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = aez
	hn = Fn3804(m, b+5808, b+5792)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_s(hn)
	if hn == 0 {
		goto fk
	}
	aeA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = aeB
	Fn3806(m, b+26592, b+5776, 147208, 1560464)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = pt
	Fn3806(m, b+26592, b+5760, 96992, 1560536)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = pv
	Fn317(m, b+26592, l1, b+5744)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aeD
fk:
	If = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if If == 0 {
		goto dM
	}
	px = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = px
	py = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = py
	aeE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = aeF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = py
	Fn1777(m, b+26592, b+5728, b+5712, -1554927784)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pz
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aeG
	if pz == 1 {
		ho = b + 24208
		goto fl
	}
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = aeI
	Fn1523(m, b+26576, b+5696)
	a = m.M
	Ih = m.ExcPending
	if Ih != 0 {
		goto a
	}
	ho = b + 26576
fl:
	ak = *(*float64)(unsafe.Add(a, uint32(ho)))
	if base.F64_lt(base.F64_abs(ak), float64(9.223372036854776e+18)) == 0 {
		goto fm
	}
	hq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
fn:
	pA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = pA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = base.F64_convert_i32_s(hq | 67108864)
	aeJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = aeJ
	aeK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = aeL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = pA
	Fn1559(m, b+26592, b+5680, 48512, b+5664, 1560608, 1)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	aeM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aeM
	aeN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aeN
	aeO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = aeO
	aeP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = aeP
	Fn1107(m, b+26592, l1, b+5648)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Ik == 0 {
		goto fo
	}
	pB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = pB
	pC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = pB
	aeQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = aeR
	bs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
	if bs < 6 {
		goto aX
	}
	if bs&2147483519 == 67 {
		goto aX
	}
	aAj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[770])))
	if base.B2i32(bs != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAj) != 0) != 0 {
		bt = b + 5632
		goto fp
	}
aX:
	bt = b + 5616
fp:
	aeS = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeS
	aeT = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aeT
	goto b
cc:
	Za = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = Zb
	Fn3806(m, b+26592, b+8928, 149152, 1556720)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = m3
	m4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = m4
	m5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = m2
	Zc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = Zd
	F3 = Fn3804(m, b+8912, b+8896)
	a = m.M
	if F3 != 0 {
		goto fq
	}
	Ze = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = Zf
	Fn3806(m, b+26592, b+8880, 149152, 1556792)
	a = m.M
	F4 = m.ExcPending
	if F4 != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = m7
	m8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = m8
	m9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = m6
	F5 = Fn3804(m, b+8864, b+8848)
	a = m.M
	if F5 != 0 {
		goto S
	}
	Zg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = Zh
	Fn3806(m, b+26592, b+8832, 149152, 1556864)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = na
	Fn3806(m, b+26592, b+8816, 155488, 1556936)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nd
	ne = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = ne
	nf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = nc
	F8 = Fn3804(m, b+8800, b+8784)
	a = m.M
	if F8 != 0 {
		goto S
	}
fq:
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Zj
	Zk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = Zl
	Fn755(m, b+26592, l1, b+8768)
	a = m.M
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	Zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Zn
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = ng
	nh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = nh
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = Zp
	Ga = Fn3804(m, b+8752, b+8736)
	a = m.M
	if Ga != 0 {
		goto aY
	}
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = Zr
	Fn3806(m, b+26592, b+8720, 155488, 1557008)
	a = m.M
	Gb = m.ExcPending
	if Gb != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nj
	nk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = nk
	nl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = ni
	Gc = Fn3804(m, b+8704, b+8688)
	a = m.M
	if Gc != 0 {
		goto aY
	}
	nm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = nm
	nn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = nm
	Zs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = Zt
	Gd = Fn3804(m, b+8528, b+8512)
	a = m.M
	if Gd == 0 {
		goto fr
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(no+-1) {
		goto fs
	}
	zg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	zh = float64(0)
	if base.F64_gt(zg, zh)|base.F64_lt(zg, zh) == 1 {
		goto aZ
	}
	goto I
cb:
	V1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = V2
	Fn3806(m, b+26592, b+10672, 149152, 1555424)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lR
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = lQ
	*(*int64)(unsafe.Add(a, uint32(l6))) = lR
	lS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = lS
	lT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = lS
	V3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = V4
	EU = Fn3804(m, b+10656, b+10640)
	a = m.M
	if EU != 0 {
		goto ft
	}
	V5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = V6
	Fn3806(m, b+26592, b+10624, 149152, 1555496)
	a = m.M
	EV = m.ExcPending
	if EV != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lV
	lW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = lW
	lX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = lU
	EW = Fn3804(m, b+10608, b+10592)
	a = m.M
	if EW != 0 {
		goto a0
	}
ft:
	V7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = V8
	Fn755(m, b+26592, l1, b+10576)
	a = m.M
	EX = m.ExcPending
	if EX != 0 {
		goto a
	}
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Wa
	lY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = lY
	lZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = lZ
	Wb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = Wc
	EY = Fn3804(m, b+10560, b+10544)
	a = m.M
	if EY != 0 {
		goto fu
	}
	l7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = l7
	l8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = l7
	Wd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = We
	EZ = Fn3804(m, b+10384, b+10368)
	a = m.M
	if EZ == 0 {
		goto fv
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(l9+-1) {
		goto fw
	}
	yE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	yF = float64(0)
	if base.F64_gt(yE, yF)|base.F64_lt(yE, yF) == 1 {
		goto a1
	}
	goto G
ca:
	lN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lN+-1) {
		goto fx
	}
	yB = *(*float64)(unsafe.Add(a, uint32(l4)))
	yC = float64(0)
	if base.F64_gt(yB, yC)|base.F64_lt(yB, yC) == 1 {
		goto a2
	}
	goto o
b9:
	Vh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = Vi
	Fn405(m, b+26592, l1, b+16528)
	a = m.M
	EA = m.ExcPending
	if EA != 0 {
		goto a
	}
	Vj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = Vk
	Fn3806(m, b+26592, b+16512, 86568, 1549232)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lx
	ly = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = ly
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lw
	Vl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = Vm
	EC = Fn3804(m, b+16496, b+16480)
	a = m.M
	if EC != 0 {
		goto T
	}
	Vn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = Vo
	Fn3806(m, b+26592, b+16464, 147208, 1549304)
	a = m.M
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cp
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Vp
	if cp == 0 {
		goto T
	}
	if cp != 7 {
		goto fy
	}
	azE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(azE) == 0 {
		goto T
	}
fy:
	Vq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = Vr
	Fn3806(m, b+26592, b+16448, 159616, 1549376)
	a = m.M
	EE = m.ExcPending
	if EE != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = lA
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = Vt
	fr = Fn3804(m, b+16432, b+16416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if fr != 0 {
		goto fz
	}
	yw = float64(1)
fA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yw
	if fr != 0 {
		goto m
	}
	Vu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = Vv
	Fn28(m, b+26592, b+16400)
	a = m.M
	EF = m.ExcPending
	if EF != 0 {
		goto a
	}
	goto m
b8:
	UH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = UI
	Fn405(m, b+26592, l1, b+17312)
	a = m.M
	Ei = m.ExcPending
	if Ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	Ej = *(*int32)(unsafe.Add(a, _consts[317]))
	fm = Ej + l1
	lc = int64(*(*uint8)(unsafe.Add(a, uint32(fm)+560)))
	azB = *(*float64)(unsafe.Add(a, uint32(fm)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = azB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = lc
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = UJ
	Fn3806(m, b+26592, b+17296, 91560, 1545128)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = ld
	Fn751(m, l6, b+17280)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	UK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = UL
	Fn3806(m, b+26592, b+17264, 86568, 1545200)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lg
	lh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = lh
	li = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = li
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = li
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lf
	UM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = UN
	En = Fn3804(m, b+17248, b+17232)
	a = m.M
	if En != 0 {
		goto U
	}
	UO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = UP
	Fn3806(m, b+26592, b+17216, 147208, 1545272)
	a = m.M
	Eo = m.ExcPending
	if Eo != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = co
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = UQ
	if co == 0 {
		goto U
	}
	if co != 7 {
		goto fB
	}
	azC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(azC) == 0 {
		goto U
	}
fB:
	UR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = UR
	US = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = US
	Fn3806(m, b+26592, b+17200, 159616, 1545344)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = lj
	UT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = UU
	fn = Fn3804(m, b+17184, b+17168)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if fn != 0 {
		goto fC
	}
	yr = float64(1)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yr
	if fn != 0 {
		goto q
	}
	UV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = UW
	Fn28(m, b+26592, b+17152)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	goto q
b7:
	TJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = TK
	Fn3806(m, b+26592, b+18016, 86568, 1542968)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kT
	TL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = TM
	Fn3806(m, b+26592, b+18000, 149152, 1543040)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kW
	kX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = kX
	kY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = kV
	TN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = TN
	TO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = TO
	D0 = Fn3804(m, b+17984, b+17968)
	a = m.M
	if D0 == 0 {
		goto fE
	}
	TP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = TQ
	Fn28(m, b+26592, b+17952)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	kZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = kZ
	k0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = k0
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = TS
	D2 = Fn3804(m, b+17936, b+17920)
	a = m.M
	if D2 != 0 {
		goto fF
	}
	TT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = TU
	Fn1107(m, b+26592, l1, b+17808)
	a = m.M
	D3 = m.ExcPending
	if D3 != 0 {
		goto a
	}
	TV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = TY
	Fn248(m, b+26592, l1, b+17792, b+17776)
	a = m.M
	D4 = m.ExcPending
	if D4 != 0 {
		goto a
	}
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = T0
	goto p
b6:
	SO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = SP
	Fn3806(m, b+26592, b+18832, 147208, 1537136)
	a = m.M
	Dy = m.ExcPending
	if Dy != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kv
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ku
	*(*int64)(unsafe.Add(a, uint32(l6))) = kv
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = cm
	cn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = cm
	SQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = SR
	fd = Fn3804(m, b+18816, b+18800)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if fd != 0 {
		goto fG
	}
	yf = float64(1)
fH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yf
	if fd != 0 {
		goto fI
	}
	SS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = ST
	Fn3806(m, b+26592, b+18784, 149152, 1537208)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = kw
	Fn3806(m, b+26592, b+18768, 90520, 1537280)
	a = m.M
	DA = m.ExcPending
	if DA != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ky
fI:
	SU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = SV
	Fn3806(m, b+26592, b+18752, 149152, 1537352)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = kA
	Fn3806(m, b+26592, b+18736, 90520, 1537424)
	a = m.M
	DC = m.ExcPending
	if DC != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = kC
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = SX
	fe = Fn3804(m, b+18720, b+18704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	if fe != 0 {
		goto fJ
	}
	yg = float64(1)
fK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yg
	if fe != 0 {
		goto fL
	}
	DD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if DD == 0 {
		goto d9
	}
	kE = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = kE
	kF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = kF
	SY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = SZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = kF
	Fn1777(m, b+26592, b+18688, b+18672, -1554927784)
	a = m.M
	DE = m.ExcPending
	if DE != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kG
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S0
	if kG == 1 {
		ff = b + 24416
		goto fM
	}
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = S2
	Fn1523(m, b+26576, b+18656)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	ff = b + 26576
fM:
	J = *(*float64)(unsafe.Add(a, uint32(ff)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto fN
	}
	fh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
fO:
	kH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = kH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = base.F64_convert_i32_s(fh | 2048)
	S3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = S5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = kH
	Fn1559(m, b+26592, b+18640, 48512, b+18624, 1537496, 1)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = S7
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	DH = *(*int32)(unsafe.Add(a, _consts[317]))
	fi = DH + l1
	kI = int64(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[670]))))
	azA = *(*float64)(unsafe.Add(a, uint32(fi)+uint32(_consts[671])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = azA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = kI
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = Ta
	Fn414(m, b+26592, l1, b+18608, b+18592)
	a = m.M
	DI = m.ExcPending
	if DI != 0 {
		goto a
	}
	Tb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = Tc
	Fn23(m, b+26592, l1, b+18576)
	a = m.M
	DJ = m.ExcPending
	if DJ != 0 {
		goto a
	}
	Td = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = Te
	Fn3806(m, b+26592, b+18560, 200328, 1537568)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aW
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	if 1 < uint64(aW+-1) {
		goto fP
	}
	yj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	yk = float64(0)
	if base.F64_gt(yj, yk)|base.F64_lt(yj, yk) == 1 {
		goto a3
	}
V:
	kM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = kM
	kN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = kM
	Tx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = Ty
	DR = Fn3804(m, b+18448, b+18432)
	a = m.M
	if DR != 0 {
		goto fQ
	}
	Tz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = TA
	Fn3806(m, b+26592, b+18416, 146088, 1537856)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kP
	kQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = kQ
	kR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = kO
	DT = Fn3804(m, b+18400, b+18384)
	a = m.M
	if DT == 0 {
		goto A
	}
fQ:
	TB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = TC
	Fn755(m, b+23648, l1, b+18368)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	if 1 < uint64(kS+-1) {
		goto fR
	}
	yl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	ym = float64(0)
	if base.F64_gt(yl, ym)|base.F64_lt(yl, ym) == 1 {
		goto a4
	}
	goto B
b5:
	SI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = SI
	SJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = SJ
	Fn1107(m, b+26592, l1, b+18912)
	a = m.M
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Dx == 0 {
		goto fS
	}
	ks = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = ks
	kt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = ks
	SK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = SL
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[985])))
	if a8 < 6 {
		goto a5
	}
	if a8&2147483519 == 67 {
		goto a5
	}
	azz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[984])))
	if base.B2i32(a8 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azz) != 0) != 0 {
		a9 = b + 18896
		goto fT
	}
a5:
	a9 = b + 18880
fT:
	SM = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SN
	goto b
fS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
fG:
	yf = float64(0)
	goto fH
fJ:
	yg = float64(0)
	goto fK
fN:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		fg = 0
		goto fU
	}
	yh = float64(4.294967296e+09)
	d7 = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), yh)), J)
	if base.F64_lt(d7, float64(0)) != 0 {
		goto fV
	}
	yi = d7
fW:
	fg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yi))
fU:
	fh = fg
	goto fO
fV:
	yi = base.F64_add(d7, yh)
	goto fW
a3:
	Th = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = Tk
	Fn3806(m, b+26592, b+18528, 200328, 1537640)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Tm
	DN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if DN == 0 {
		goto d8
	}
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = Tq
	Fn1559(m, b+26592, b+18512, 85088, b+18496, 1537712, 1)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ts
	DP = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if DP == 0 {
		goto d7
	}
	kK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = kK
	kL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = kL
	Tt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Tu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = Tu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = Tt
	Fn1559(m, b+26592, b+18480, 200328, b+18464, 1537784, 1)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Tw
	goto V
fP:
	if aW == 0 {
		goto V
	}
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = Tg
	DL = Fn3680(m, b+18544)
	a = m.M
	if DL == 0 {
		goto V
	}
	goto a3
a4:
	Fn239(m, b+26592, l1)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	TF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = TG
	Fn28(m, b+26592, b+18336)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = TI
	goto A
fR:
	if kS == 0 {
		goto B
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = TE
	DV = Fn3680(m, b+18352)
	a = m.M
	if DV == 0 {
		goto B
	}
	goto a4
fE:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(k3+-1) {
		goto fX
	}
	yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	yo = float64(0)
	if base.F64_gt(yn, yo)|base.F64_lt(yn, yo) == 1 {
		goto a6
	}
	goto E
fF:
	T1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = T2
	Fn1107(m, b+26592, l1, b+17904)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	k1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = k1
	k2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = k2
	T3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	T4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = T5
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = T6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = k2
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = T8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = T4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = T3
	T9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = Ua
	Fn245(m, b+26592, l1, b+17888, b+17872, b+17856, b+17840, b+17824)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Uc
	goto p
a6:
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = Ui
	Fn3806(m, b+26592, b+17744, 149152, 1544912)
	a = m.M
	D8 = m.ExcPending
	if D8 != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k5
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = Uk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = k4
	D9 = Fn3804(m, b+17728, b+17712)
	a = m.M
	if D9 != 0 {
		goto fY
	}
	Ul = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = Um
	Fn28(m, b+26592, b+17600)
	a = m.M
	Ea = m.ExcPending
	if Ea != 0 {
		goto a
	}
	Un = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = Uo
	Fn1107(m, b+26592, l1, b+17584)
	a = m.M
	Eb = m.ExcPending
	if Eb != 0 {
		goto a
	}
	Up = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = Us
	Fn248(m, b+26592, l1, b+17568, b+17552)
	a = m.M
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Uu
fZ:
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = UG
	goto p
fX:
	if k3 == 0 {
		goto E
	}
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = Ue
	D7 = Fn3680(m, b+17760)
	a = m.M
	if D7 == 0 {
		goto E
	}
	goto a6
fY:
	Uv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = Uw
	Fn1107(m, b+26592, l1, b+17696)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Ee == 0 {
		goto d6
	}
	k6 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = k6
	k7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = k7
	Ux = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = Uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = k7
	Fn1777(m, b+26592, b+17680, b+17664, -1554927784)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k8
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Uz
	if k8 == 1 {
		fj = b + 24336
		goto f0
	}
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = UB
	Fn1523(m, b+26576, b+17648)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	fj = b + 26576
f0:
	K = *(*float64)(unsafe.Add(a, uint32(fj)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto f1
	}
	fl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
f2:
	k9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = k9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = base.F64_convert_i32_s(fl & -16777217)
	UC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = UC
	UD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = UE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = k9
	Fn1559(m, b+26592, b+17632, 48512, b+17616, 1544984, 1)
	a = m.M
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = la
	goto fZ
f1:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		fk = 0
		goto f3
	}
	yp = float64(4.294967296e+09)
	d8 = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), yp)), K)
	if base.F64_lt(d8, float64(0)) != 0 {
		goto f4
	}
	yq = d8
f5:
	fk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yq))
f3:
	fl = fk
	goto f2
f4:
	yq = base.F64_add(d8, yp)
	goto f5
U:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(ll+-1) {
		goto f6
	}
	ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	yt = float64(0)
	if base.F64_gt(ys, yt)|base.F64_lt(ys, yt) != 1 {
		goto W
	}
	goto ay
fC:
	yr = float64(0)
	goto fD
W:
	UZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = U0
	Fn3806(m, b+26592, b+16816, 147208, 1545416)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ln
	lo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = lo
	lp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = lm
	Et = Fn3804(m, b+16800, b+16784)
	a = m.M
	if Et != 0 {
		goto d5
	}
	U1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = U2
	Fn1107(m, b+26592, l1, b+16688)
	a = m.M
	Eu = m.ExcPending
	if Eu != 0 {
		goto a
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Ev == 0 {
		goto d4
	}
	lq = 4684354666052452352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = lq
	lr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = lr
	U3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = U4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = lr
	Fn1777(m, b+26592, b+16672, b+16656, 1568779969)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ls
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U5
	if ls == 1 {
		fo = b + 24336
		goto f7
	}
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = U7
	Fn1523(m, b+26576, b+16640)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	fo = b + 26576
f7:
	L = *(*float64)(unsafe.Add(a, uint32(fo)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto f8
	}
	fq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
f9:
	lt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = lt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = base.F64_convert_i32_s(fq & -33554433)
	U8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = Va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = lt
	Fn1559(m, b+26592, b+16624, 148856, b+16608, 1545488, 1)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Vc
	Ez = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Ez == 0 {
		goto ga
	}
	lu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = lu
	lv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = lu
	Vd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = Ve
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1079])))
	if ba < 6 {
		goto a7
	}
	if ba&2147483519 == 67 {
		goto a7
	}
	azD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078])))
	if base.B2i32(ba != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azD) != 0) != 0 {
		bb = b + 16592
		goto gb
	}
a7:
	bb = b + 16576
gb:
	Vf = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vg
	goto b
f6:
	if ll == 0 {
		goto W
	}
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = UY
	Er = Fn3680(m, b+17136)
	a = m.M
	if Er != 0 {
		goto ay
	}
	goto W
f8:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		fp = 0
		goto gc
	}
	yu = float64(4.294967296e+09)
	d9 = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), yu)), L)
	if base.F64_lt(d9, float64(0)) != 0 {
		goto gd
	}
	yv = d9
ge:
	fp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yv))
gc:
	fq = fp
	goto f9
gd:
	yv = base.F64_add(d9, yu)
	goto ge
ga:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
T:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(lC+-1) {
		goto gf
	}
	yx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	yy = float64(0)
	if base.F64_gt(yx, yy)|base.F64_lt(yx, yy) != 1 {
		goto X
	}
	goto aC
fz:
	yw = float64(0)
	goto fA
X:
	Vy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = Vz
	Fn3806(m, b+26592, b+12560, 147208, 1549448)
	a = m.M
	EH = m.ExcPending
	if EH != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lE
	lF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = lF
	lG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = lD
	EI = Fn3804(m, b+12544, b+12528)
	a = m.M
	if EI != 0 {
		goto d3
	}
	VA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = VB
	Fn1107(m, b+26592, l1, b+12432)
	a = m.M
	EJ = m.ExcPending
	if EJ != 0 {
		goto a
	}
	EK = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if EK == 0 {
		goto d2
	}
	lH = 4684354666052452352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = lH
	lI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = lI
	VC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = VD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = lI
	Fn1777(m, b+26592, b+12416, b+12400, 1568779969)
	a = m.M
	EL = m.ExcPending
	if EL != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lJ
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = VE
	if lJ == 1 {
		fs = b + 24336
		goto gg
	}
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = VG
	Fn1523(m, b+26576, b+12384)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	fs = b + 26576
gg:
	N = *(*float64)(unsafe.Add(a, uint32(fs)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto gh
	}
	fu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
gi:
	lK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = lK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = base.F64_convert_i32_s(fu & -33554433)
	VH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = VJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = lK
	Fn1559(m, b+26592, b+12368, 148856, b+12352, 1549520, 1)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = VL
	EO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if EO == 0 {
		goto gj
	}
	lL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = lL
	lM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = lL
	VM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = VN
	bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1111])))
	if bc < 6 {
		goto a8
	}
	if bc&2147483519 == 67 {
		goto a8
	}
	azF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110])))
	if base.B2i32(bc != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azF) != 0) != 0 {
		bd = b + 12336
		goto gk
	}
a8:
	bd = b + 12320
gk:
	VO = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = VP
	goto b
gf:
	if lC == 0 {
		goto X
	}
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = Vx
	EG = Fn3680(m, b+16384)
	a = m.M
	if EG != 0 {
		goto aC
	}
	goto X
gh:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		ft = 0
		goto gl
	}
	yz = float64(4.294967296e+09)
	ea = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), yz)), N)
	if base.F64_lt(ea, float64(0)) != 0 {
		goto gm
	}
	yA = ea
gn:
	ft = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yA))
gl:
	fu = ft
	goto gi
gm:
	yA = base.F64_add(ea, yz)
	goto gn
gj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a2:
	VS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = VT
	Fn3806(m, b+26592, b+12256, 147208, 1553768)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cq
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = VU
	if cq == 0 {
		goto o
	}
	if cq != 7 {
		goto gp
	}
	azG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(azG) == 0 {
		goto o
	}
gp:
	VV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = VW
	Fn3806(m, b+26592, b+12240, 159616, 1553840)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = lO
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = VY
	fv = Fn3804(m, b+12224, b+12208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if fv != 0 {
		goto gq
	}
	yD = float64(1)
gr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yD
	if fv != 0 {
		goto n
	}
	VZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = V0
	Fn28(m, b+26592, b+12192)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	goto n
fx:
	if lN == 0 {
		goto o
	}
	VQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = VR
	EP = Fn3680(m, b+12272)
	a = m.M
	if EP == 0 {
		goto o
	}
	goto a2
gq:
	yD = float64(0)
	goto gr
a0:
	Y4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = Y5
	Fn1107(m, b+26592, l1, b+9152)
	a = m.M
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F1 == 0 {
		goto gs
	}
	m0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = m0
	m1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = m0
	Y6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = Y7
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1133])))
	if bi < 6 {
		goto a9
	}
	if bi&2147483519 == 67 {
		goto a9
	}
	azU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132])))
	if base.B2i32(bi != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azU) != 0) != 0 {
		bj = b + 9136
		goto gt
	}
a9:
	bj = b + 9120
gt:
	Y8 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y9
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l4))) = h
	zb = float64(0)
	if base.F64_gt(h, zb)|base.F64_lt(h, zb) != 0 {
		goto gu
	}
	FO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if FO != 9 {
		goto gv
	}
	Ys = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136]))) = Ys
	Yt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = Yt
	Fn1996(m, b+26592, b+9088)
	a = m.M
	FP = m.ExcPending
	if FP != 0 {
		goto a
	}
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Yv
gw:
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if YA == 1 {
		f4 = b + 24480
		goto gx
	}
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = YC
	Fn1523(m, b+26592, b+9072)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	f4 = b + 26592
gx:
	U = *(*float64)(unsafe.Add(a, uint32(f4)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto gy
	}
	f6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
gz:
	if f6&256 == 0 {
		goto gA
	}
	YD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = YE
	Fn431(m, b+26592, l1, b+9056)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	FT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if FT == 0 {
		goto gB
	}
	YF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = YF
	YG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143]))) = YG
	YH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144]))) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = YI
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	if be < 6 {
		goto ba
	}
	if be&2147483519 == 67 {
		goto ba
	}
	azS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	if base.B2i32(be != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azS) != 0) != 0 {
		bf = b + 9040
		goto gC
	}
ba:
	bf = b + 9024
gC:
	YJ = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = YJ
	YK = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YK
	goto b
fu:
	Fn688(m, b+26592, l1)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Yc
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = Yd
	mP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = mP
	mQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = mP
	Ye = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = Ye
	Yf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = Yf
	f3 = Fn3804(m, b+10528, b+10512)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if f3 != 0 {
		goto gD
	}
	y6 = float64(1)
gE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y6
	if f3 != 0 {
		goto gF
	}
	Yg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = Yh
	Fn3806(m, b+26592, b+10496, 149152, 1556360)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mS
	mT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = mT
	mU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = mR
	FK = Fn3804(m, b+10480, b+10464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if FK != 0 {
		goto gG
	}
	y7 = float64(1)
gH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y7
gF:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cw
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Yi
	if 1 < uint64(cw+-1) {
		goto gI
	}
	y8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	y9 = float64(0)
	if base.F64_gt(y8, y9)|base.F64_lt(y8, y9) == 1 {
		goto bb
	}
gJ:
	h = float64(1)
	goto d
fv:
	Fn239(m, b+26592, l1)
	a = m.M
	Fj = m.ExcPending
	if Fj != 0 {
		goto a
	}
	Fn412(m, b+26592, l1)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Fl != 9 {
		goto gK
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = W9
	Fn1996(m, b+26592, b+9728)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Xb
gL:
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Xg == 1 {
		fI = b + 24480
		goto gM
	}
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = Xh
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = Xi
	Fn1523(m, b+26592, b+9712)
	a = m.M
	Fo = m.ExcPending
	if Fo != 0 {
		goto a
	}
	fI = b + 26592
gM:
	Q = *(*float64)(unsafe.Add(a, uint32(fI)))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto gN
	}
	fK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
gO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	fL = int32(uint32(fK) >> 7)
	fM = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u((fL ^ -1) & fM)
	if fL&fM != 0 {
		goto gP
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Fp == 0 {
		goto d0
	}
	mw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = mw
	mx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = mx
	Xj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Xk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = Xk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = Xj
	Fn1559(m, b+26592, b+9696, 149152, b+9680, 1556000, 1)
	a = m.M
	Fq = m.ExcPending
	if Fq != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cu
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(l6))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ct
gP:
	Fr = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Fr == 0 {
		goto dZ
	}
	my = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = my
	mz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171]))) = mz
	Xl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172]))) = Xl
	Xm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173]))) = Xm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174]))) = my
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175]))) = mz
	Fn1777(m, b+26592, b+9664, b+9648, -1554927784)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mA
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Xn
	if mA == 1 {
		fN = b + 24208
		goto gQ
	}
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176]))) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = Xp
	Fn1523(m, b+26576, b+9632)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	fN = b + 26576
gQ:
	R = *(*float64)(unsafe.Add(a, uint32(fN)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto gR
	}
	fP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
gS:
	mB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = mB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = base.F64_convert_i32_s(fP | 4)
	Xq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = Xs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183]))) = mB
	Fn1559(m, b+26592, b+9616, 48512, b+9600, 1556072, 1)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto a
	}
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184]))) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185]))) = Xw
	Fn1107(m, b+26592, l1, b+9584)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	Xx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186]))) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187]))) = Xy
	Fn3806(m, b+26592, b+9568, 123240, 1556144)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mC
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Xz
	mD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mD
	yV = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yV
	fQ = *(*int32)(unsafe.Add(a, _consts[317]))
	fR = fQ + l1
	XA = int64(*(*uint8)(unsafe.Add(a, uint32(fR)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = XA
	azN = *(*float64)(unsafe.Add(a, uint32(fR)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = azN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = yV
	if mC == 1 {
		fS = b + 24432
		goto gT
	}
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188]))) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189]))) = XC
	Fn1523(m, b+26592, b+9552)
	a = m.M
	Fx = m.ExcPending
	if Fx != 0 {
		goto a
	}
	fS = b + 26592
gT:
	S = *(*float64)(unsafe.Add(a, uint32(fS)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto gU
	}
	fU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
gV:
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if XD == 1 {
		fV = b + 24400
		goto gW
	}
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190]))) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191]))) = XF
	Fn1523(m, b+26576, b+9536)
	a = m.M
	Fy = m.ExcPending
	if Fy != 0 {
		goto a
	}
	fV = b + 26576
gW:
	T = *(*float64)(unsafe.Add(a, uint32(fV)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto gX
	}
	fX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
gY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192]))) = base.F64_convert_i32_s(fX & fU)
	azO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fY = fQ + base.I32_trunc_sat_f64_u(azO)
	azP = *(*float64)(unsafe.Add(a, uint32(fY)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193]))) = azP
	mE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194]))) = mE
	mF = int64(*(*uint8)(unsafe.Add(a, uint32(fY)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195]))) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196]))) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197]))) = mF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198]))) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = XH
	fZ = Fn3804(m, b+9520, b+9504)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if fZ != 0 {
		goto gZ
	}
	y0 = float64(1)
g0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y0
	if fZ != 0 {
		goto g1
	}
	mG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1200]))) = mG
	mH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1201]))) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1202]))) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1203]))) = mG
	XI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204]))) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1205]))) = XJ
	Fz = Fn3804(m, b+9488, b+9472)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if Fz != 0 {
		goto g2
	}
	y1 = float64(1)
g3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y1
g1:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cv
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = XK
	if 1 < uint64(cv+-1) {
		goto g4
	}
	ek = float64(0)
	y2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(y2, ek)|base.F64_lt(y2, ek) == 1 {
		goto bc
	}
	h = ek
	goto d
a1:
	Wh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1206]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1207]))) = Wi
	Fn3806(m, b+26592, b+10336, 149152, 1555568)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mb
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ma
	*(*int64)(unsafe.Add(a, uint32(l4))) = mb
	mc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1208]))) = mc
	md = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1209]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1210]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1211]))) = mc
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1212]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213]))) = Wk
	E2 = Fn3804(m, b+10320, b+10304)
	a = m.M
	if E2 != 0 {
		goto g5
	}
	Wl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215]))) = Wm
	Fn3806(m, b+26592, b+10288, 155488, 1555640)
	a = m.M
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = me
g6:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cr
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Wn
	if 1 < uint64(cr+-1) {
		goto g7
	}
	yG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	yH = float64(0)
	if base.F64_gt(yG, yH)|base.F64_lt(yG, yH) == 1 {
		goto bd
	}
	goto H
fw:
	if l9 == 0 {
		goto G
	}
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1217]))) = Wg
	E0 = Fn3680(m, b+10352)
	a = m.M
	if E0 == 0 {
		goto G
	}
	goto a1
g5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto g6
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	eb = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eb
	fw = *(*int32)(unsafe.Add(a, _consts[317]))
	aP = fw + l1
	mg = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mg
	azH = *(*float64)(unsafe.Add(a, uint32(aP)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = azH
	Wq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218]))) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1219]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1220]))) = Ws
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1221]))) = mg
	Wt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1222]))) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1223]))) = Wu
	Fn2466(m, b+26592, b+10256, b+10240, b+10224)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	Wv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1224]))) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225]))) = Ww
	Fn1107(m, b+26592, l1, b+10208)
	a = m.M
	E6 = m.ExcPending
	if E6 != 0 {
		goto a
	}
	Wx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226]))) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1227]))) = Wy
	Fn3806(m, b+26592, b+10192, 123240, 1555712)
	a = m.M
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mh
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Wz
	mi = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eb
	WA = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = WA
	azI = *(*float64)(unsafe.Add(a, uint32(aP)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = azI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eb
	if mh == 1 {
		fx = b + 24480
		goto g8
	}
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1228]))) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1229]))) = WC
	Fn1523(m, b+26592, b+10176)
	a = m.M
	E8 = m.ExcPending
	if E8 != 0 {
		goto a
	}
	fx = b + 26592
g8:
	O = *(*float64)(unsafe.Add(a, uint32(fx)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto g9
	}
	fz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
ha:
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if WD == 1 {
		fA = b + 24448
		goto hb
	}
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230]))) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1231]))) = WF
	Fn1523(m, b+26576, b+10160)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	fA = b + 26576
hb:
	P = *(*float64)(unsafe.Add(a, uint32(fA)))
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto hc
	}
	fC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
hd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232]))) = base.F64_convert_i32_s(fC & fz)
	azJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	fD = fw + base.I32_trunc_sat_f64_u(azJ)
	azK = *(*float64)(unsafe.Add(a, uint32(fD)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233]))) = azK
	mj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234]))) = mj
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(fD)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1235]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1236]))) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1237]))) = mk
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1238]))) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1239]))) = WH
	fE = Fn3804(m, b+10144, b+10128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if fE != 0 {
		goto he
	}
	yM = float64(1)
hf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yM
	if fE != 0 {
		goto hg
	}
	ml = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1240]))) = ml
	mm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1241]))) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1242]))) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1243]))) = ml
	WI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1244]))) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245]))) = WJ
	Fa = Fn3804(m, b+10112, b+10096)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if Fa != 0 {
		goto hh
	}
	yN = float64(1)
hi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yN
hg:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cs
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = WK
	if 1 < uint64(cs+-1) {
		goto hj
	}
	ee = float64(0)
	yO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(yO, ee)|base.F64_lt(yO, ee) == 1 {
		goto be
	}
	h = ee
	goto d
g7:
	if cr == 0 {
		goto H
	}
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1247]))) = Wp
	E4 = Fn3680(m, b+10272)
	a = m.M
	if E4 == 0 {
		goto H
	}
	goto bd
g9:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		fy = 0
		goto hk
	}
	yI = float64(4.294967296e+09)
	ec = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), yI)), O)
	if base.F64_lt(ec, float64(0)) != 0 {
		goto hl
	}
	yJ = ec
hm:
	fy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yJ))
hk:
	fz = fy
	goto ha
hl:
	yJ = base.F64_add(ec, yI)
	goto hm
hc:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		fB = 0
		goto hn
	}
	yK = float64(4.294967296e+09)
	ed = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), yK)), P)
	if base.F64_lt(ed, float64(0)) != 0 {
		goto ho
	}
	yL = ed
hp:
	fB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yL))
hn:
	fC = fB
	goto hd
ho:
	yL = base.F64_add(ed, yK)
	goto hp
he:
	yM = float64(0)
	goto hf
hh:
	yN = float64(0)
	goto hi
be:
	WN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1248]))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1249]))) = WO
	Fn3806(m, b+26592, b+10064, 146088, 1555784)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mo
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = mn
	*(*int64)(unsafe.Add(a, uint32(l4))) = mo
	mp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1250]))) = mp
	mq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1251]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1252]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1253]))) = mp
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1254]))) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255]))) = WQ
	fF = Fn3804(m, b+10048, b+10032)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	ef = float64(0)
	if fF != 0 {
		goto hq
	}
	yQ = float64(1)
hr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = yQ
	if fF != 0 {
		h = ef
		goto d
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Fd == 0 {
		goto d1
	}
	mr = 4684729324639617024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256]))) = mr
	ms = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257]))) = ms
	WR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258]))) = WR
	WS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1259]))) = WS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260]))) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1261]))) = ms
	Fn1777(m, b+26592, b+10016, b+10000, -1127692283)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1262]))) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1263]))) = WW
	Fn3806(m, b+26592, b+9984, 159760, 1696976)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if WZ == 1 {
		fG = b + 24208
		goto hs
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1264]))) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1265]))) = W1
	Fn1523(m, b+26576, b+9968)
	a = m.M
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	fG = b + 26576
hs:
	azL = *(*float64)(unsafe.Add(a, uint32(fG)))
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if W2 == 1 {
		fH = b + 24192
		goto ht
	}
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1266]))) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267]))) = W4
	Fn1523(m, b+21664, b+9952)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	fH = b + 21664
ht:
	mt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268]))) = mt
	azM = *(*float64)(unsafe.Add(a, uint32(fH)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269]))) = base.F64_sub(azL, azM)
	W5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270]))) = W7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1271]))) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1272]))) = W6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1273]))) = W5
	Fn1559(m, b+26592, b+9936, 159760, b+9920, 1555856, 1)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mu
	h = ef
	goto d
hj:
	yP = float64(0)
	if cs == 0 {
		h = yP
		goto d
	}
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1274]))) = WL
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275]))) = WM
	Fb = Fn3680(m, b+10080)
	a = m.M
	if Fb == 0 {
		h = yP
		goto d
	}
	goto be
hq:
	yQ = ef
	goto hr
gK:
	Xc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276]))) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277]))) = Xd
	Fn3806(m, b+26592, b+9744, 48512, 1555928)
	a = m.M
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Xf
	goto gL
gN:
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		fJ = 0
		goto hu
	}
	yR = float64(4.294967296e+09)
	eg = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), yR)), Q)
	if base.F64_lt(eg, float64(0)) != 0 {
		goto hv
	}
	yS = eg
hw:
	fJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yS))
hu:
	fK = fJ
	goto gO
hv:
	yS = base.F64_add(eg, yR)
	goto hw
gR:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		fO = 0
		goto hx
	}
	yT = float64(4.294967296e+09)
	eh = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), yT)), R)
	if base.F64_lt(eh, float64(0)) != 0 {
		goto hy
	}
	yU = eh
hz:
	fO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yU))
hx:
	fP = fO
	goto gS
hy:
	yU = base.F64_add(eh, yT)
	goto hz
gU:
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		fT = 0
		goto hA
	}
	yW = float64(4.294967296e+09)
	ei = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), yW)), S)
	if base.F64_lt(ei, float64(0)) != 0 {
		goto hB
	}
	yX = ei
hC:
	fT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yX))
hA:
	fU = fT
	goto gV
hB:
	yX = base.F64_add(ei, yW)
	goto hC
gX:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		fW = 0
		goto hD
	}
	yY = float64(4.294967296e+09)
	ej = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), yY)), T)
	if base.F64_lt(ej, float64(0)) != 0 {
		goto hE
	}
	yZ = ej
hF:
	fW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(yZ))
hD:
	fX = fW
	goto gY
hE:
	yZ = base.F64_add(ej, yY)
	goto hF
gZ:
	y0 = float64(0)
	goto g0
g2:
	y1 = float64(0)
	goto g3
bc:
	XN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278]))) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1279]))) = XO
	Fn3806(m, b+24288, b+9440, 146088, 1556216)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = XQ
	mI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1280]))) = mI
	mJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1281]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1282]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283]))) = mI
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284]))) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1285]))) = XS
	f0 = Fn3804(m, b+9424, b+9408)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	y4 = float64(0)
	if f0 != 0 {
		goto hG
	}
	y5 = float64(1)
hH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = y5
	if f0 != 0 {
		goto hI
	}
	FC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if FC == 0 {
		goto dY
	}
	mK = 4684729324639617024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286]))) = mK
	mL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1287]))) = mL
	XT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1288]))) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1289]))) = XU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1290]))) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1291]))) = mL
	Fn1777(m, b+26592, b+9392, b+9376, -1127692283)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1292]))) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1293]))) = XY
	Fn3806(m, b+26592, b+9360, 159760, 1697048)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto a
	}
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if X1 == 1 {
		f1 = b + 24208
		goto hJ
	}
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294]))) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1295]))) = X3
	Fn1523(m, b+26576, b+9344)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	f1 = b + 26576
hJ:
	azQ = *(*float64)(unsafe.Add(a, uint32(f1)))
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if X4 == 1 {
		f2 = b + 24192
		goto hK
	}
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1296]))) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1297]))) = X6
	Fn1523(m, b+21664, b+9328)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	f2 = b + 21664
hK:
	mM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1298]))) = mM
	azR = *(*float64)(unsafe.Add(a, uint32(f2)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299]))) = base.F64_sub(azQ, azR)
	X7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	X8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300]))) = X9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1301]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1302]))) = X8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1303]))) = X7
	Fn1559(m, b+26592, b+9312, 159760, b+9296, 1556288, 1)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mN
hI:
	Ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Yb
	h = y4
	goto d
g4:
	y3 = float64(0)
	if cv == 0 {
		h = y3
		goto d
	}
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1304]))) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1305]))) = XM
	FA = Fn3680(m, b+9456)
	a = m.M
	if FA == 0 {
		h = y3
		goto d
	}
	goto bc
hG:
	y5 = y4
	goto hH
gD:
	y6 = float64(0)
	goto gE
gG:
	y7 = float64(0)
	goto gH
bb:
	Yl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1306]))) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1307]))) = Ym
	Fn3806(m, b+26592, b+10432, 149152, 1556432)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mV
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Yn
	if base.I32_wrap_i64(mV) == 0 {
		goto dX
	}
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1308]))) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309]))) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310]))) = Yq
	Yr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311]))) = Yr
	Fn1559(m, b+26592, b+10416, 177696, b+10400, 1556504, 1)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mW
	goto gJ
gI:
	za = float64(1)
	if cw == 0 {
		h = za
		goto d
	}
	Yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312]))) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313]))) = Yk
	FL = Fn3680(m, b+10448)
	a = m.M
	if FL == 0 {
		h = za
		goto d
	}
	goto bb
gu:
	FW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if FW != 9 {
		goto hL
	}
	YT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314]))) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1315]))) = YU
	Fn1996(m, b+26592, b+9264)
	a = m.M
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = YW
hM:
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Y1 == 1 {
		f7 = b + 24480
		goto hN
	}
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1316]))) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1317]))) = Y3
	Fn1523(m, b+26592, b+9248)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	f7 = b + 26592
hN:
	V = *(*float64)(unsafe.Add(a, uint32(f7)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto hO
	}
	f9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
hP:
	if f9&128 != 0 {
		goto dW
	}
	goto a0
gv:
	Yw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318]))) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1319]))) = Yx
	Fn3806(m, b+26592, b+9104, 48512, 1556576)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Yy
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Yz
	goto gw
gy:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		f5 = 0
		goto hQ
	}
	zc = float64(4.294967296e+09)
	el = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), zc)), U)
	if base.F64_lt(el, float64(0)) != 0 {
		goto hR
	}
	zd = el
hS:
	f5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zd))
hQ:
	f6 = f5
	goto gz
hR:
	zd = base.F64_add(el, zc)
	goto hS
gA:
	YN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1320]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = YO
	Fn431(m, b+26592, l1, b+9008)
	a = m.M
	FU = m.ExcPending
	if FU != 0 {
		goto a
	}
	FV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if FV == 0 {
		goto hT
	}
	mY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = mY
	mZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1323]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1325]))) = mY
	YP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1326]))) = YP
	YQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1327]))) = YQ
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1325])))
	if bg < 6 {
		goto bf
	}
	if bg&2147483519 == 67 {
		goto bf
	}
	azT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324])))
	if base.B2i32(bg != 7)|base.B2i32(base.I32_trunc_sat_f64_u(azT) != 0) != 0 {
		bh = b + 8992
		goto hU
	}
bf:
	bh = b + 8976
hU:
	YR = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YS
	goto b
gB:
	YL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = YL
	YM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = YM
	goto b
hT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
hL:
	YX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1328]))) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = YY
	Fn3806(m, b+26592, b+9280, 48512, 1556648)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y0
	goto hM
hO:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		f8 = 0
		goto hV
	}
	ze = float64(4.294967296e+09)
	em = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), ze)), V)
	if base.F64_lt(em, float64(0)) != 0 {
		goto hW
	}
	zf = em
hX:
	f8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zf))
hV:
	f9 = f8
	goto hP
hW:
	zf = base.F64_add(em, ze)
	goto hX
gs:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
S:
	abY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1331]))) = abZ
	Fn431(m, b+26592, l1, b+7424)
	a = m.M
	Hb = m.ExcPending
	if Hb != 0 {
		goto a
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Hc != 9 {
		goto hY
	}
	ab0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1332]))) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1333]))) = ab1
	Fn1996(m, b+26592, b+7392)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ab3
hZ:
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ab8 == 1 {
		gM = b + 24480
		goto h0
	}
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334]))) = ab9
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1335]))) = aca
	Fn1523(m, b+26592, b+7376)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto a
	}
	gM = b + 26592
h0:
	ad = *(*float64)(unsafe.Add(a, uint32(gM)))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto h1
	}
	gO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
h2:
	if gO&128 == 0 {
		goto h3
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Hg == 0 {
		goto dQ
	}
	acb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1336]))) = acb
	acc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1339]))) = ace
	Fn1559(m, b+26592, b+7360, 148216, b+7344, 1558232, 1)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = acf
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = acg
	ach = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340]))) = ach
	aci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1341]))) = aci
	Fn3806(m, b+26592, b+7328, 123240, 1558304)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ob
	acj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = acj
	oc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = oc
	zS = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = zS
	gP = *(*int32)(unsafe.Add(a, _consts[317]))
	gQ = gP + l1
	ack = int64(*(*uint8)(unsafe.Add(a, uint32(gQ)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ack
	az8 = *(*float64)(unsafe.Add(a, uint32(gQ)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = az8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zS
	if ob == 1 {
		gR = b + 24448
		goto h4
	}
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1342]))) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343]))) = acm
	Fn1523(m, b+26592, b+7312)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	gR = b + 26592
h4:
	ae = *(*float64)(unsafe.Add(a, uint32(gR)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto h5
	}
	gT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
h6:
	acn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if acn == 1 {
		gU = b + 24416
		goto h7
	}
	aco = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344]))) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = acp
	Fn1523(m, b+26576, b+7296)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	gU = b + 26576
h7:
	af = *(*float64)(unsafe.Add(a, uint32(gU)))
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto h8
	}
	gW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
h9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = base.F64_convert_i32_s(gW & gT)
	az9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	gX = gP + base.I32_trunc_sat_f64_u(az9)
	aAa = *(*float64)(unsafe.Add(a, uint32(gX)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347]))) = aAa
	od = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348]))) = od
	oe = int64(*(*uint8)(unsafe.Add(a, uint32(gX)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349]))) = od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351]))) = oe
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352]))) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = acr
	gY = Fn3804(m, b+7280, b+7264)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if gY != 0 {
		goto ia
	}
	zX = float64(1)
ib:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zX
	if gY != 0 {
		goto ic
	}
	acs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = acs
	act = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355]))) = act
	Fn1252(m, b+26592, b+7248)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = acv
ic:
	Hm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Hm == 0 {
		goto id
	}
	acw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357]))) = acx
	acy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358]))) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359]))) = acz
	bo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1356])))
	if bo < 6 {
		goto bg
	}
	if bo&2147483519 == 67 {
		goto bg
	}
	aAb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357])))
	if base.B2i32(bo != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAb) != 0) != 0 {
		bp = b + 7232
		goto ie
	}
bg:
	bp = b + 7216
ie:
	acA = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acB
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	zN = float64(0)
	if base.F64_gt(i, zN)|base.F64_lt(i, zN) != 0 {
		goto S
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if G3 != 9 {
		goto ig
	}
	abx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361]))) = aby
	Fn1996(m, b+26592, b+5984)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = abA
ih:
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if abF == 1 {
		gJ = b + 24480
		goto ii
	}
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362]))) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1363]))) = abH
	Fn1523(m, b+26592, b+5968)
	a = m.M
	G6 = m.ExcPending
	if G6 != 0 {
		goto a
	}
	gJ = b + 26592
ii:
	ac = *(*float64)(unsafe.Add(a, uint32(gJ)))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto ij
	}
	gL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
ik:
	if gL&256 == 0 {
		goto il
	}
	abI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364]))) = abI
	abJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365]))) = abJ
	Fn431(m, b+26592, l1, b+5952)
	a = m.M
	G7 = m.ExcPending
	if G7 != 0 {
		goto a
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G8 == 0 {
		goto im
	}
	abK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366]))) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367]))) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368]))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369]))) = abN
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1366])))
	if bk < 6 {
		goto bh
	}
	if bk&2147483519 == 67 {
		goto bh
	}
	az6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	if base.B2i32(bk != 7)|base.B2i32(base.I32_trunc_sat_f64_u(az6) != 0) != 0 {
		bl = b + 5936
		goto in
	}
bh:
	bl = b + 5920
in:
	abO = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abP
	goto b
aY:
	Fn688(m, b+24384, l1)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	n0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370]))) = n0
	n1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1371]))) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1372]))) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1373]))) = n0
	abj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374]))) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = abk
	gI = Fn3804(m, b+8672, b+8656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if gI != 0 {
		goto io
	}
	zI = float64(1)
ip:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zI
	if gI != 0 {
		goto iq
	}
	abl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377]))) = abm
	Fn3806(m, b+26592, b+8640, 149152, 1557872)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n3
	n4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378]))) = n4
	n5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379]))) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381]))) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383]))) = n2
	GY = Fn3804(m, b+8624, b+8608)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if GY != 0 {
		goto ir
	}
	zJ = float64(1)
is:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zJ
iq:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cI
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = abn
	if 1 < uint64(cI+-1) {
		goto it
	}
	zK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	zL = float64(0)
	if base.F64_gt(zK, zL)|base.F64_lt(zK, zL) == 1 {
		goto bi
	}
iu:
	i = float64(1)
	goto e
fr:
	Fn239(m, b+26592, l1)
	a = m.M
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	Fn412(m, b+26592, l1)
	a = m.M
	Gy = m.ExcPending
	if Gy != 0 {
		goto a
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Gz != 9 {
		goto iv
	}
	aaj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384]))) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385]))) = aak
	Fn1996(m, b+26592, b+7872)
	a = m.M
	GA = m.ExcPending
	if GA != 0 {
		goto a
	}
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aal
	aam = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aam
iw:
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if aar == 1 {
		gm = b + 24480
		goto ix
	}
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386]))) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387]))) = aat
	Fn1523(m, b+26592, b+7856)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	gm = b + 26592
ix:
	Y = *(*float64)(unsafe.Add(a, uint32(gm)))
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto iy
	}
	gp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
iz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	gq = int32(uint32(gp) >> 7)
	gr = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u((gq ^ -1) & gr)
	if gq&gr != 0 {
		goto iA
	}
	GD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if GD == 0 {
		goto dU
	}
	nH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388]))) = nH
	nI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389]))) = nI
	aau = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aav = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390]))) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392]))) = aav
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1393]))) = aau
	Fn1559(m, b+26592, b+7840, 149152, b+7824, 1557512, 1)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cD
iA:
	GF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if GF == 0 {
		goto dT
	}
	nJ = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1394]))) = nJ
	nK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395]))) = nK
	aaw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396]))) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = aax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399]))) = nK
	Fn1777(m, b+26592, b+7808, b+7792, -1554927784)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = nL
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aay
	if nL == 1 {
		gs = b + 24208
		goto iB
	}
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400]))) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401]))) = aaA
	Fn1523(m, b+26576, b+7776)
	a = m.M
	GH = m.ExcPending
	if GH != 0 {
		goto a
	}
	gs = b + 26576
iB:
	Z = *(*float64)(unsafe.Add(a, uint32(gs)))
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto iC
	}
	gu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
iD:
	nM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402]))) = nM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403]))) = base.F64_convert_i32_s(gu | 4)
	aaB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1404]))) = aaB
	aaC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405]))) = aaC
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406]))) = aaD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1407]))) = nM
	Fn1559(m, b+26592, b+7760, 48512, b+7744, 1557584, 1)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aaF
	aaG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408]))) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1409]))) = aaH
	Fn1107(m, b+26592, l1, b+7728)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	aaI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1410]))) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411]))) = aaJ
	Fn3806(m, b+26592, b+7712, 123240, 1557656)
	a = m.M
	GK = m.ExcPending
	if GK != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nN
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aaK
	nO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nO
	zx = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zx
	gv = *(*int32)(unsafe.Add(a, _consts[317]))
	gw = gv + l1
	aaL = int64(*(*uint8)(unsafe.Add(a, uint32(gw)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aaL
	az1 = *(*float64)(unsafe.Add(a, uint32(gw)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = az1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zx
	if nN == 1 {
		gx = b + 24432
		goto iE
	}
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412]))) = aaM
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413]))) = aaN
	Fn1523(m, b+26592, b+7696)
	a = m.M
	GL = m.ExcPending
	if GL != 0 {
		goto a
	}
	gx = b + 26592
iE:
	aa = *(*float64)(unsafe.Add(a, uint32(gx)))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto iF
	}
	gz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
iG:
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if aaO == 1 {
		gA = b + 24400
		goto iH
	}
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414]))) = aaP
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1415]))) = aaQ
	Fn1523(m, b+26576, b+7680)
	a = m.M
	GM = m.ExcPending
	if GM != 0 {
		goto a
	}
	gA = b + 26576
iH:
	ab = *(*float64)(unsafe.Add(a, uint32(gA)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto iI
	}
	gC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
iJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416]))) = base.F64_convert_i32_s(gC & gz)
	az2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	gD = gv + base.I32_trunc_sat_f64_u(az2)
	az3 = *(*float64)(unsafe.Add(a, uint32(gD)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417]))) = az3
	nP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418]))) = nP
	nQ = int64(*(*uint8)(unsafe.Add(a, uint32(gD)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421]))) = nQ
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422]))) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1423]))) = aaS
	gE = Fn3804(m, b+7664, b+7648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if gE != 0 {
		goto iK
	}
	zC = float64(1)
iL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zC
	if gE != 0 {
		goto iM
	}
	nR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1424]))) = nR
	nS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1425]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1426]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1427]))) = nR
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1428]))) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1429]))) = aaU
	GN = Fn3804(m, b+7632, b+7616)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if GN != 0 {
		goto iN
	}
	zD = float64(1)
iO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zD
iM:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cF
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aaV
	if 1 < uint64(cF+-1) {
		goto iP
	}
	ew = float64(0)
	zE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(zE, ew)|base.F64_lt(zE, ew) == 1 {
		goto bj
	}
	i = ew
	goto e
aZ:
	Zw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430]))) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1431]))) = Zx
	Fn3806(m, b+26592, b+8480, 149152, 1557080)
	a = m.M
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cy
	np = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1432]))) = np
	nq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1433]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1434]))) = np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1435]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1436]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437]))) = cx
	Gg = Fn3804(m, b+8464, b+8448)
	a = m.M
	if Gg != 0 {
		goto iQ
	}
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438]))) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439]))) = Zz
	Fn3806(m, b+26592, b+8432, 155488, 1557152)
	a = m.M
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nr
iR:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ZA
	if 1 < uint64(cz+-1) {
		goto iS
	}
	zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	zj = float64(0)
	if base.F64_gt(zi, zj)|base.F64_lt(zi, zj) == 1 {
		goto bk
	}
	goto J
fs:
	if no == 0 {
		goto I
	}
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440]))) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1441]))) = Zv
	Ge = Fn3680(m, b+8496)
	a = m.M
	if Ge == 0 {
		goto I
	}
	goto aZ
iQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto iR
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	en = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = en
	ga = *(*int32)(unsafe.Add(a, _consts[317]))
	aQ = ga + l1
	nt = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+1216)))
	azV = *(*float64)(unsafe.Add(a, uint32(aQ)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = azV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nt
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1442]))) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1443]))) = ZE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1444]))) = nt
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1445]))) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1446]))) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1447]))) = ZH
	Fn2466(m, b+26592, b+8400, b+8384, b+8368)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	ZI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1448]))) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1449]))) = ZJ
	Fn1107(m, b+26592, l1, b+8352)
	a = m.M
	Gk = m.ExcPending
	if Gk != 0 {
		goto a
	}
	ZK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450]))) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1451]))) = ZL
	Fn3806(m, b+26592, b+8336, 123240, 1557224)
	a = m.M
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nu
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ZM
	nv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = en
	ZN = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ZN
	azW = *(*float64)(unsafe.Add(a, uint32(aQ)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = azW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = en
	if nu == 1 {
		gb = b + 24480
		goto iT
	}
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1452]))) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453]))) = ZP
	Fn1523(m, b+26592, b+8320)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	gb = b + 26592
iT:
	W = *(*float64)(unsafe.Add(a, uint32(gb)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto iU
	}
	gd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
iV:
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if ZQ == 1 {
		ge = b + 24448
		goto iW
	}
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454]))) = ZR
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1455]))) = ZS
	Fn1523(m, b+26576, b+8304)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	ge = b + 26576
iW:
	X = *(*float64)(unsafe.Add(a, uint32(ge)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto iX
	}
	gg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
iY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456]))) = base.F64_convert_i32_s(gg & gd)
	azX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	gh = ga + base.I32_trunc_sat_f64_u(azX)
	azY = *(*float64)(unsafe.Add(a, uint32(gh)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457]))) = azY
	nw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458]))) = nw
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(gh)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1459]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1460]))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1461]))) = nx
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1462]))) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463]))) = ZU
	gi = Fn3804(m, b+8288, b+8272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if gi != 0 {
		goto iZ
	}
	zo = float64(1)
i0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zo
	if gi != 0 {
		goto i1
	}
	ny = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464]))) = ny
	nz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1465]))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1466]))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1467]))) = ny
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1468]))) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1469]))) = ZW
	Go = Fn3804(m, b+8256, b+8240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if Go != 0 {
		goto i2
	}
	zp = float64(1)
i3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zp
i1:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cA
	ZX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ZX
	if 1 < uint64(cA+-1) {
		goto i4
	}
	eq = float64(0)
	zq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(zq, eq)|base.F64_lt(zq, eq) == 1 {
		goto bl
	}
	i = eq
	goto e
iS:
	if cz == 0 {
		goto J
	}
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1470]))) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471]))) = ZC
	Gi = Fn3680(m, b+8416)
	a = m.M
	if Gi == 0 {
		goto J
	}
	goto bk
iU:
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		gc = 0
		goto i5
	}
	zk = float64(4.294967296e+09)
	eo = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), zk)), W)
	if base.F64_lt(eo, float64(0)) != 0 {
		goto i6
	}
	zl = eo
i7:
	gc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zl))
i5:
	gd = gc
	goto iV
i6:
	zl = base.F64_add(eo, zk)
	goto i7
iX:
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		gf = 0
		goto i8
	}
	zm = float64(4.294967296e+09)
	ep = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), zm)), X)
	if base.F64_lt(ep, float64(0)) != 0 {
		goto i9
	}
	zn = ep
ja:
	gf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zn))
i8:
	gg = gf
	goto iY
i9:
	zn = base.F64_add(ep, zm)
	goto ja
iZ:
	zo = float64(0)
	goto i0
i2:
	zp = float64(0)
	goto i3
bl:
	Z0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472]))) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1473]))) = Z1
	Fn3806(m, b+26592, b+8208, 146088, 1557296)
	a = m.M
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cC
	nA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1474]))) = nA
	nB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1477]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1478]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479]))) = cB
	gj = Fn3804(m, b+8192, b+8176)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	er = float64(0)
	if gj != 0 {
		goto jb
	}
	zs = float64(1)
jc:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zs
	if gj != 0 {
		i = er
		goto e
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Gr == 0 {
		goto dV
	}
	nC = 4684729324639617024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480]))) = nC
	nD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1481]))) = nD
	Z2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1482]))) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1483]))) = Z3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1484]))) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485]))) = nD
	Fn1777(m, b+26592, b+8160, b+8144, -1127692283)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Z4
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486]))) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487]))) = Z7
	Fn3806(m, b+26592, b+8128, 159760, 1697120)
	a = m.M
	Gt = m.ExcPending
	if Gt != 0 {
		goto a
	}
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Z8
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if aaa == 1 {
		gk = b + 24208
		goto jd
	}
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488]))) = aab
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489]))) = aac
	Fn1523(m, b+26576, b+8112)
	a = m.M
	Gu = m.ExcPending
	if Gu != 0 {
		goto a
	}
	gk = b + 26576
jd:
	azZ = *(*float64)(unsafe.Add(a, uint32(gk)))
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if aad == 1 {
		gl = b + 24192
		goto je
	}
	aae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1491]))) = aaf
	Fn1523(m, b+21664, b+8096)
	a = m.M
	Gv = m.ExcPending
	if Gv != 0 {
		goto a
	}
	gl = b + 21664
je:
	nE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1492]))) = nE
	az0 = *(*float64)(unsafe.Add(a, uint32(gl)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493]))) = base.F64_sub(azZ, az0)
	aag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aah = *(*int64)(unsafe.Add(a, uint32(l5)))
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1494]))) = aai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1495]))) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1496]))) = aah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1497]))) = aag
	Fn1559(m, b+26592, b+8080, 159760, b+8064, 1557368, 1)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nF
	i = er
	goto e
i4:
	zr = float64(0)
	if cA == 0 {
		i = zr
		goto e
	}
	ZY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1498]))) = ZY
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499]))) = ZZ
	Gp = Fn3680(m, b+8224)
	a = m.M
	if Gp == 0 {
		i = zr
		goto e
	}
	goto bl
jb:
	zs = er
	goto jc
iv:
	aan = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1500]))) = aan
	aao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1501]))) = aao
	Fn3806(m, b+26592, b+7888, 48512, 1557440)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aap
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aaq
	goto iw
iy:
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		gn = 0
		goto jf
	}
	zt = float64(4.294967296e+09)
	es = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), zt)), Y)
	if base.F64_lt(es, float64(0)) != 0 {
		goto jg
	}
	zu = es
jh:
	gn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zu))
jf:
	gp = gn
	goto iz
jg:
	zu = base.F64_add(es, zt)
	goto jh
iC:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		gt = 0
		goto ji
	}
	zv = float64(4.294967296e+09)
	et = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), zv)), Z)
	if base.F64_lt(et, float64(0)) != 0 {
		goto jj
	}
	zw = et
jk:
	gt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zw))
ji:
	gu = gt
	goto iD
jj:
	zw = base.F64_add(et, zv)
	goto jk
iF:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		gy = 0
		goto jl
	}
	zy = float64(4.294967296e+09)
	eu = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), zy)), aa)
	if base.F64_lt(eu, float64(0)) != 0 {
		goto jm
	}
	zz = eu
jn:
	gy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zz))
jl:
	gz = gy
	goto iG
jm:
	zz = base.F64_add(eu, zy)
	goto jn
iI:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		gB = 0
		goto jo
	}
	zA = float64(4.294967296e+09)
	ev = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), zA)), ab)
	if base.F64_lt(ev, float64(0)) != 0 {
		goto jp
	}
	zB = ev
jq:
	gB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zB))
jo:
	gC = gB
	goto iJ
jp:
	zB = base.F64_add(ev, zA)
	goto jq
iK:
	zC = float64(0)
	goto iL
iN:
	zD = float64(0)
	goto iO
bj:
	aaY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502]))) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503]))) = aaZ
	Fn3806(m, b+26592, b+7584, 146088, 1557728)
	a = m.M
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cH
	nT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504]))) = nT
	nU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1505]))) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506]))) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1507]))) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1508]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509]))) = cG
	gF = Fn3804(m, b+7568, b+7552)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	zG = float64(0)
	if gF != 0 {
		goto jr
	}
	zH = float64(1)
js:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zH
	if gF != 0 {
		goto jt
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if GQ == 0 {
		goto dS
	}
	nV = 4684729324639617024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510]))) = nV
	nW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511]))) = nW
	aa0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512]))) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1513]))) = aa1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1514]))) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1515]))) = nW
	Fn1777(m, b+26592, b+7536, b+7520, -1127692283)
	a = m.M
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aa3
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1516]))) = aa4
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1517]))) = aa5
	Fn3806(m, b+26592, b+7504, 159760, 1697192)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aa7
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if aa8 == 1 {
		gG = b + 24208
		goto ju
	}
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1518]))) = aa9
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = aba
	Fn1523(m, b+26576, b+7488)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	gG = b + 26576
ju:
	az4 = *(*float64)(unsafe.Add(a, uint32(gG)))
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if abb == 1 {
		gH = b + 24192
		goto jv
	}
	abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521]))) = abd
	Fn1523(m, b+21664, b+7472)
	a = m.M
	GU = m.ExcPending
	if GU != 0 {
		goto a
	}
	gH = b + 21664
jv:
	nX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522]))) = nX
	az5 = *(*float64)(unsafe.Add(a, uint32(gH)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523]))) = base.F64_sub(az4, az5)
	abe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	abf = *(*int64)(unsafe.Add(a, uint32(l5)))
	abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524]))) = abg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1525]))) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1526]))) = abf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1527]))) = abe
	Fn1559(m, b+26592, b+7456, 159760, b+7440, 1557800, 1)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nY
jt:
	abh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = abi
	i = zG
	goto e
iP:
	zF = float64(0)
	if cF == 0 {
		i = zF
		goto e
	}
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1528]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529]))) = aaX
	GO = Fn3680(m, b+7600)
	a = m.M
	if GO == 0 {
		i = zF
		goto e
	}
	goto bj
jr:
	zH = zG
	goto js
io:
	zI = float64(0)
	goto ip
ir:
	zJ = float64(0)
	goto is
bi:
	abq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530]))) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531]))) = abr
	Fn3806(m, b+26592, b+8576, 149152, 1557944)
	a = m.M
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n6
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = abs
	if base.I32_wrap_i64(n6) == 0 {
		goto dR
	}
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532]))) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1533]))) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1534]))) = abv
	abw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1535]))) = abw
	Fn1559(m, b+26592, b+8560, 177696, b+8544, 1558016, 1)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n7
	goto iu
it:
	zM = float64(1)
	if cI == 0 {
		i = zM
		goto e
	}
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1536]))) = abo
	abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1537]))) = abp
	GZ = Fn3680(m, b+8592)
	a = m.M
	if GZ == 0 {
		i = zM
		goto e
	}
	goto bi
ig:
	abB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1538]))) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1539]))) = abC
	Fn3806(m, b+26592, b+6000, 48512, 1558088)
	a = m.M
	G5 = m.ExcPending
	if G5 != 0 {
		goto a
	}
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = abE
	goto ih
ij:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		gK = 0
		goto jw
	}
	zO = float64(4.294967296e+09)
	ex = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), zO)), ac)
	if base.F64_lt(ex, float64(0)) != 0 {
		goto jx
	}
	zP = ex
jy:
	gK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zP))
jw:
	gL = gK
	goto ik
jx:
	zP = base.F64_add(ex, zO)
	goto jy
il:
	abS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1540]))) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1541]))) = abT
	Fn431(m, b+26592, l1, b+5904)
	a = m.M
	G9 = m.ExcPending
	if G9 != 0 {
		goto a
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Ha == 0 {
		goto jz
	}
	n9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542]))) = n9
	oa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1543]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1545]))) = n9
	abU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1546]))) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1547]))) = abV
	bm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1545])))
	if bm < 6 {
		goto bm
	}
	if bm&2147483519 == 67 {
		goto bm
	}
	az7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544])))
	if base.B2i32(bm != 7)|base.B2i32(base.I32_trunc_sat_f64_u(az7) != 0) != 0 {
		bn = b + 5888
		goto jA
	}
bm:
	bn = b + 5872
jA:
	abW = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abX
	goto b
im:
	abQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abR
	goto b
jz:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
hY:
	ab4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1548]))) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1549]))) = ab5
	Fn3806(m, b+26592, b+7408, 48512, 1558160)
	a = m.M
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ab7
	goto hZ
h1:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		gN = 0
		goto jB
	}
	zQ = float64(4.294967296e+09)
	ey = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), zQ)), ad)
	if base.F64_lt(ey, float64(0)) != 0 {
		goto jC
	}
	zR = ey
jD:
	gN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zR))
jB:
	gO = gN
	goto h2
jC:
	zR = base.F64_add(ey, zQ)
	goto jD
h3:
	of = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1550]))) = of
	og = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1551]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1552]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553]))) = of
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554]))) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = acF
	Hn = Fn3804(m, b+7200, b+7184)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	if Hn != 0 {
		goto jE
	}
	zY = float64(1)
jF:
	*(*float64)(unsafe.Add(a, uint32(l6))) = zY
	oh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = oh
	oi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1557]))) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1558]))) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1559]))) = oh
	acG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1560]))) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561]))) = acH
	gZ = Fn3804(m, b+7168, b+7152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if gZ != 0 {
		goto jG
	}
	zZ = float64(1)
jH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zZ
	if gZ != 0 {
		goto jI
	}
	acI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562]))) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563]))) = acJ
	Fn3806(m, b+26592, b+7136, 149152, 1558376)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ok
	ol = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564]))) = ol
	om = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1565]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1566]))) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1567]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1568]))) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1569]))) = oj
	Hp = Fn3804(m, b+7120, b+7104)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if Hp != 0 {
		goto jJ
	}
	z0 = float64(1)
jK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z0
jI:
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = acN
	aAc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_eq(aAc, float64(0)) != 0 {
		goto bn
	}
	acO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1570]))) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571]))) = acP
	Fn3806(m, b+26592, b+7088, 146088, 1558448)
	a = m.M
	Hq = m.ExcPending
	if Hq != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1573]))) = cJ
	Fn3806(m, b+26592, b+7072, 147936, 1558520)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = oo
	op = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1574]))) = op
	oq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1575]))) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1576]))) = op
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577]))) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578]))) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579]))) = on
	g0 = Fn3804(m, b+7056, b+7040)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if g0 != 0 {
		goto jL
	}
	z1 = float64(1)
jM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = z1
	if g0 != 0 {
		goto jN
	}
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580]))) = acR
	Fn3806(m, b+26592, b+7024, 147936, 1558592)
	a = m.M
	Hs = m.ExcPending
	if Hs != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1581]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = or
	Fn3806(m, b+26592, b+7008, 149152, 1558664)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ou
	ov = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1582]))) = ov
	ow = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1583]))) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1584]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1585]))) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1586]))) = ot
	Hu = Fn3804(m, b+6992, b+6976)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if Hu != 0 {
		goto jO
	}
	z2 = float64(1)
jP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = z2
jN:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cL
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = acS
	if 1 < uint64(cL+-1) {
		goto jQ
	}
	z3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	z4 = float64(0)
	if base.F64_gt(z3, z4)|base.F64_lt(z3, z4) == 1 {
		goto bo
	}
Y:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cM
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = acX
	if 1 < uint64(cM+-1) {
		goto jR
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	z7 = float64(0)
	if base.F64_gt(z6, z7)|base.F64_lt(z6, z7) == 1 {
		goto bp
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1587]))) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1588]))) = ac3
	Fn3806(m, b+26592, b+6784, 149152, 1559240)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oM
	oN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1589]))) = oN
	oO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1590]))) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1591]))) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1592]))) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1593]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1594]))) = oL
	g1 = Fn3804(m, b+6768, b+6752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if g1 != 0 {
		goto jS
	}
	z8 = float64(1)
jT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = z8
	if g1 != 0 {
		goto jU
	}
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1595]))) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1596]))) = ac5
	Fn3806(m, b+26592, b+6736, 149152, 1559312)
	a = m.M
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1597]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1598]))) = oP
	Fn3806(m, b+26592, b+6720, 176368, 1559384)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oS
	oT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1599]))) = oT
	oU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1600]))) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1601]))) = oT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1602]))) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1603]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1604]))) = oR
	HI = Fn3804(m, b+6704, b+6688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if HI != 0 {
		goto jV
	}
	z9 = float64(1)
jW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = z9
jU:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cP
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ac6
	if 1 < uint64(cP+-1) {
		goto jX
	}
	Aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Ab = float64(0)
	if base.F64_gt(Aa, Ab)|base.F64_lt(Aa, Ab) == 1 {
		goto bq
	}
aa:
	adb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1605]))) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1606]))) = adc
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1607]))) = add
	ade = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1608]))) = ade
	g2 = Fn3804(m, b+6608, b+6592)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if g2 != 0 {
		goto jY
	}
	Ac = float64(1)
jZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ac
	if g2 != 0 {
		goto bn
	}
	HN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if HN == 0 {
		goto dP
	}
	oZ = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1609]))) = oZ
	o0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1610]))) = o0
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1611]))) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1612]))) = adg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1613]))) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1614]))) = o0
	Fn1777(m, b+26592, b+6576, b+6560, -1554927784)
	a = m.M
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = o1
	adh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = adh
	if o1 == 1 {
		g3 = b + 24208
		goto j0
	}
	adi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1615]))) = adi
	adj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1616]))) = adj
	Fn1523(m, b+26576, b+6544)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	g3 = b + 26576
j0:
	ag = *(*float64)(unsafe.Add(a, uint32(g3)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto j1
	}
	g5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
j2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1617]))) = base.F64_convert_i32_s(g5 | 2048)
	o2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1618]))) = o2
	adk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1619]))) = adk
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1620]))) = adl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1621]))) = o2
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1617])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1622]))) = adm
	Fn1559(m, b+26592, b+6528, 48512, b+6512, 1559672, 1)
	a = m.M
	HQ = m.ExcPending
	if HQ != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o3
bn:
	adn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1623]))) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1624]))) = ado
	adp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1625]))) = adp
	adq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1626]))) = adq
	g6 = Fn3804(m, b+6496, b+6480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if g6 != 0 {
		goto j3
	}
	Af = float64(1)
j4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Af
	if g6 != 0 {
		goto j5
	}
	adr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = adr
	ads = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ads
j5:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cS
	adt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = adt
	if 1 < uint64(cS+-1) {
		goto j6
	}
	Ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Ah = float64(0)
	if base.F64_gt(Ag, Ah)|base.F64_lt(Ag, Ah) == 1 {
		goto br
	}
ab:
	adJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adK
	adL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1627]))) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1628]))) = adM
	Fn3806(m, b+26592, b+6352, 147224, 1560176)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = pb
	adN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1629]))) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1630]))) = adO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1631]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1632]))) = pa
	Fn743(m, b+26592, l1, b+6336, b+6320)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	adP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1633]))) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1634]))) = adQ
	Fn1107(m, b+26592, l1, b+6304)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	adR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1635]))) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1636]))) = adS
	Fn3806(m, b+26592, b+6288, 123240, 1560248)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pc
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adT
	pd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pd
	Ak = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ak
	ha = *(*int32)(unsafe.Add(a, _consts[317]))
	hb = ha + l1
	adU = int64(*(*uint8)(unsafe.Add(a, uint32(hb)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = adU
	aAd = *(*float64)(unsafe.Add(a, uint32(hb)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aAd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ak
	if pc == 1 {
		hc = b + 24480
		goto j7
	}
	adV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1637]))) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1638]))) = adW
	Fn1523(m, b+26592, b+6272)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	hc = b + 26592
j7:
	ai = *(*float64)(unsafe.Add(a, uint32(hc)))
	if base.F64_lt(base.F64_abs(ai), float64(9.223372036854776e+18)) == 0 {
		goto j8
	}
	he = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
j9:
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if adX == 1 {
		hf = b + 24448
		goto ka
	}
	adY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1639]))) = adY
	adZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1640]))) = adZ
	Fn1523(m, b+26576, b+6256)
	a = m.M
	H1 = m.ExcPending
	if H1 != 0 {
		goto a
	}
	hf = b + 26576
ka:
	aj = *(*float64)(unsafe.Add(a, uint32(hf)))
	if base.F64_lt(base.F64_abs(aj), float64(9.223372036854776e+18)) == 0 {
		goto kb
	}
	hh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
kc:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1641]))) = base.F64_convert_i32_s(hh & he)
	aAe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	hi = ha + base.I32_trunc_sat_f64_u(aAe)
	aAf = *(*float64)(unsafe.Add(a, uint32(hi)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1642]))) = aAf
	pe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1643]))) = pe
	pf = int64(*(*uint8)(unsafe.Add(a, uint32(hi)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1644]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1645]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1646]))) = pf
	ad0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1647]))) = ad0
	ad1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1648]))) = ad1
	hj = Fn3804(m, b+6240, b+6224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if hj != 0 {
		goto kd
	}
	Ap = float64(1)
ke:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ap
	if hj != 0 {
		goto kf
	}
	ad2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ad3
kf:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cT
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad4
	if 1 < uint64(cT+-1) {
		goto kg
	}
	Aq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	Ar = float64(0)
	if base.F64_gt(Aq, Ar)|base.F64_lt(Aq, Ar) == 1 {
		goto bs
	}
t:
	Ia = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Ia == 0 {
		goto kh
	}
	pp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1649]))) = pp
	pq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1650]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1651]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1652]))) = pp
	aes = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1653]))) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1654]))) = aet
	bq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1652])))
	if bq < 6 {
		goto bt
	}
	if bq&2147483519 == 67 {
		goto bt
	}
	aAi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1651])))
	if base.B2i32(bq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAi) != 0) != 0 {
		br = b + 6032
		goto ki
	}
bt:
	br = b + 6016
ki:
	aeu = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aev
	goto b
h5:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		gS = 0
		goto kj
	}
	zT = float64(4.294967296e+09)
	ez = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), zT)), ae)
	if base.F64_lt(ez, float64(0)) != 0 {
		goto kk
	}
	zU = ez
kl:
	gS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zU))
kj:
	gT = gS
	goto h6
kk:
	zU = base.F64_add(ez, zT)
	goto kl
h8:
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		gV = 0
		goto km
	}
	zV = float64(4.294967296e+09)
	eA = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), zV)), af)
	if base.F64_lt(eA, float64(0)) != 0 {
		goto kn
	}
	zW = eA
ko:
	gV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(zW))
km:
	gW = gV
	goto h9
kn:
	zW = base.F64_add(eA, zV)
	goto ko
ia:
	zX = float64(0)
	goto ib
id:
	acC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acD
	goto b
jE:
	zY = float64(0)
	goto jF
jG:
	zZ = float64(0)
	goto jH
jJ:
	z0 = float64(0)
	goto jK
jL:
	z1 = float64(0)
	goto jM
jO:
	z2 = float64(0)
	goto jP
bo:
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1655]))) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1656]))) = acW
	Fn3806(m, b+26592, b+6944, 147936, 1558736)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1657]))) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1658]))) = ox
	Fn3806(m, b+26592, b+6928, 149152, 1558808)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1659]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1660]))) = oz
	Fn3806(m, b+26592, b+6912, 176368, 1558880)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oC
	oD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1661]))) = oD
	oE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1662]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1663]))) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1664]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1665]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1666]))) = oB
	Hz = Fn3804(m, b+6896, b+6880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if Hz != 0 {
		goto kp
	}
	z5 = float64(1)
kq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z5
	goto Y
jQ:
	if cL == 0 {
		goto Y
	}
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1667]))) = acU
	Hv = Fn3680(m, b+6960)
	a = m.M
	if Hv == 0 {
		goto Y
	}
	goto bo
kp:
	z5 = float64(0)
	goto kq
bp:
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1668]))) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1669]))) = ac1
	Fn3806(m, b+26592, b+6848, 147936, 1558952)
	a = m.M
	HB = m.ExcPending
	if HB != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1670]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1671]))) = oF
	Fn3806(m, b+26592, b+6832, 149152, 1559024)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1672]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1673]))) = oH
	Fn3806(m, b+26592, b+6816, 176368, 1559096)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1674]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1675]))) = oJ
	Fn3806(m, b+26592, b+6800, 176384, 1559168)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cN
	goto Z
jR:
	if cM == 0 {
		goto Z
	}
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1676]))) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1677]))) = acZ
	HA = Fn3680(m, b+6864)
	a = m.M
	if HA == 0 {
		goto Z
	}
	goto bp
jS:
	z8 = float64(0)
	goto jT
jV:
	z9 = float64(0)
	goto jW
bq:
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1678]))) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1679]))) = ada
	Fn3806(m, b+26592, b+6656, 149152, 1559456)
	a = m.M
	HK = m.ExcPending
	if HK != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1680]))) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1681]))) = oV
	Fn3806(m, b+26592, b+6640, 176368, 1559528)
	a = m.M
	HL = m.ExcPending
	if HL != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1682]))) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1683]))) = oX
	Fn3806(m, b+26592, b+6624, 176384, 1559600)
	a = m.M
	HM = m.ExcPending
	if HM != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cQ
	goto aa
jX:
	if cP == 0 {
		goto aa
	}
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684]))) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1685]))) = ac8
	HJ = Fn3680(m, b+6672)
	a = m.M
	if HJ == 0 {
		goto aa
	}
	goto bq
jY:
	Ac = float64(0)
	goto jZ
j1:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		g4 = 0
		goto kr
	}
	Ad = float64(4.294967296e+09)
	eB = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), Ad)), ag)
	if base.F64_lt(eB, float64(0)) != 0 {
		goto ks
	}
	Ae = eB
kt:
	g4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ae))
kr:
	g5 = g4
	goto j2
ks:
	Ae = base.F64_add(eB, Ad)
	goto kt
j3:
	Af = float64(0)
	goto j4
br:
	adw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1686]))) = adw
	adx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1687]))) = adx
	Fn3806(m, b+26592, b+6448, 146088, 1559744)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o5
	ady = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ady
	if base.I32_wrap_i64(o5) == 0 {
		goto dO
	}
	o6 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1688]))) = o6
	o7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689]))) = o7
	adz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1690]))) = adz
	adA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1691]))) = adA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1692]))) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1693]))) = o7
	Fn1777(m, b+26592, b+6432, b+6416, -1554927784)
	a = m.M
	HT = m.ExcPending
	if HT != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = o8
	adB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = adB
	if o8 == 1 {
		g7 = b + 24208
		goto ku
	}
	adC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694]))) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1695]))) = adD
	Fn1523(m, b+26576, b+6400)
	a = m.M
	HU = m.ExcPending
	if HU != 0 {
		goto a
	}
	g7 = b + 26576
ku:
	ah = *(*float64)(unsafe.Add(a, uint32(g7)))
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto kv
	}
	g9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
kw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696]))) = base.F64_convert_i32_s(g9 | 8192)
	o9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1697]))) = o9
	adE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1698]))) = adE
	adF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699]))) = adF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1700]))) = o9
	adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1701]))) = adG
	Fn1559(m, b+26592, b+6384, 48512, b+6368, 1559816, 1)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	adH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = adH
	adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = adI
	goto ab
j6:
	if cS == 0 {
		goto ab
	}
	adu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702]))) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1703]))) = adv
	HR = Fn3680(m, b+6464)
	a = m.M
	if HR == 0 {
		goto ab
	}
	goto br
kv:
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		g8 = 0
		goto kx
	}
	Ai = float64(4.294967296e+09)
	eC = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), Ai)), ah)
	if base.F64_lt(eC, float64(0)) != 0 {
		goto ky
	}
	Aj = eC
kz:
	g8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Aj))
kx:
	g9 = g8
	goto kw
ky:
	Aj = base.F64_add(eC, Ai)
	goto kz
j8:
	if 9218868437227405311 < base.I64_reinterpret_f64(ai)&9223372036854775807 {
		hd = 0
		goto kA
	}
	Al = float64(4.294967296e+09)
	eD = base.F64_copysign(base.F64_sub(ai, base.F64_mul(base.F64_trunc(base.F64_mul(ai, float64(2.3283064365386963e-10))), Al)), ai)
	if base.F64_lt(eD, float64(0)) != 0 {
		goto kB
	}
	Am = eD
kC:
	hd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Am))
kA:
	he = hd
	goto j9
kB:
	Am = base.F64_add(eD, Al)
	goto kC
kb:
	if 9218868437227405311 < base.I64_reinterpret_f64(aj)&9223372036854775807 {
		hg = 0
		goto kD
	}
	An = float64(4.294967296e+09)
	eE = base.F64_copysign(base.F64_sub(aj, base.F64_mul(base.F64_trunc(base.F64_mul(aj, float64(2.3283064365386963e-10))), An)), aj)
	if base.F64_lt(eE, float64(0)) != 0 {
		goto kE
	}
	Ao = eE
kF:
	hg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ao))
kD:
	hh = hg
	goto kc
kE:
	Ao = base.F64_add(eE, An)
	goto kF
kd:
	Ap = float64(0)
	goto ke
bs:
	ad7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1704]))) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1705]))) = ad8
	Fn3806(m, b+26592, b+6192, 146088, 1560320)
	a = m.M
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ph
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = pg
	*(*int64)(unsafe.Add(a, uint32(l4))) = ph
	pi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1706]))) = pi
	pj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1707]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1708]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1709]))) = pi
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1710]))) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1711]))) = aea
	hk = Fn3804(m, b+6176, b+6160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if hk != 0 {
		goto kG
	}
	As = float64(1)
kH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = As
	if hk != 0 {
		goto t
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if H4 == 0 {
		goto dN
	}
	pk = 4684729324639617024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1712]))) = pk
	pl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1713]))) = pl
	aeb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714]))) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1715]))) = aec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1717]))) = pl
	Fn1777(m, b+26592, b+6144, b+6128, -1127692283)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	aed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1718]))) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1719]))) = aeg
	Fn3806(m, b+26592, b+6112, 159760, 1697264)
	a = m.M
	H6 = m.ExcPending
	if H6 != 0 {
		goto a
	}
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if aej == 1 {
		hl = b + 24208
		goto kI
	}
	aek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720]))) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1721]))) = ael
	Fn1523(m, b+26576, b+6096)
	a = m.M
	H7 = m.ExcPending
	if H7 != 0 {
		goto a
	}
	hl = b + 26576
kI:
	aAg = *(*float64)(unsafe.Add(a, uint32(hl)))
	aem = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if aem == 1 {
		hm = b + 24192
		goto kJ
	}
	aen = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722]))) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1723]))) = aeo
	Fn1523(m, b+21664, b+6080)
	a = m.M
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	hm = b + 21664
kJ:
	pm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1724]))) = pm
	aAh = *(*float64)(unsafe.Add(a, uint32(hm)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1725]))) = base.F64_sub(aAg, aAh)
	aep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aeq = *(*int64)(unsafe.Add(a, uint32(l5)))
	aer = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1725])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1726]))) = aer
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1727]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728]))) = aeq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1729]))) = aep
	Fn1559(m, b+26592, b+6064, 159760, b+6048, 1560392, 1)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pn
	goto t
kg:
	if cT == 0 {
		goto t
	}
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730]))) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1731]))) = ad6
	H2 = Fn3680(m, b+6208)
	a = m.M
	if H2 == 0 {
		goto t
	}
	goto bs
kG:
	As = float64(0)
	goto kH
kh:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
fm:
	if 9218868437227405311 < base.I64_reinterpret_f64(ak)&9223372036854775807 {
		hp = 0
		goto kK
	}
	At = float64(4.294967296e+09)
	eF = base.F64_copysign(base.F64_sub(ak, base.F64_mul(base.F64_trunc(base.F64_mul(ak, float64(2.3283064365386963e-10))), At)), ak)
	if base.F64_lt(eF, float64(0)) != 0 {
		goto kL
	}
	Au = eF
kM:
	hp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Au))
kK:
	hq = hp
	goto fn
kL:
	Au = base.F64_add(eF, At)
	goto kM
fo:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
fi:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ff:
	Iu = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Iu != 9 {
		goto kN
	}
	afe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1732]))) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1733]))) = aff
	Fn1996(m, b+26592, b+5312)
	a = m.M
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	afg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = afh
kO:
	afm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if afm == 1 {
		hr = b + 24480
		goto kP
	}
	afn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1734]))) = afn
	afo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1735]))) = afo
	Fn1523(m, b+26592, b+5296)
	a = m.M
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	hr = b + 26592
kP:
	al = *(*float64)(unsafe.Add(a, uint32(hr)))
	if base.F64_lt(base.F64_abs(al), float64(9.223372036854776e+18)) == 0 {
		goto kQ
	}
	ht = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
kR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	hu = int32(uint32(ht)>>7) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(hu)
	afp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1736]))) = afp
	afq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1737]))) = afq
	Fn3806(m, b+26592, b+5280, 211728, 1560896)
	a = m.M
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cX
	pL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1738]))) = pL
	pM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1739]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1740]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1741]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1742]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1743]))) = cW
	Iz = Fn3804(m, b+5264, b+5248)
	a = m.M
	if Iz == 0 {
		goto kS
	}
	if hu == 0 {
		goto kT
	}
	pN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1744]))) = pN
	pO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1745]))) = pO
	afr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1746]))) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1747]))) = afs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1748]))) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1749]))) = pN
	Fn824(m, b+26592, l1, b+5232, b+5216)
	a = m.M
	IA = m.ExcPending
	if IA != 0 {
		goto a
	}
	goto j
fg:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
kN:
	afi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1750]))) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1751]))) = afj
	Fn3806(m, b+26592, b+5328, 48512, 1560824)
	a = m.M
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	afk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = afl
	goto kO
kQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(al)&9223372036854775807 {
		hs = 0
		goto kU
	}
	Av = float64(4.294967296e+09)
	eG = base.F64_copysign(base.F64_sub(al, base.F64_mul(base.F64_trunc(base.F64_mul(al, float64(2.3283064365386963e-10))), Av)), al)
	if base.F64_lt(eG, float64(0)) != 0 {
		goto kV
	}
	Aw = eG
kW:
	hs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Aw))
kU:
	ht = hs
	goto kR
kV:
	Aw = base.F64_add(eG, Av)
	goto kW
kS:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(qI+-1) {
		goto kX
	}
	AR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	AS = float64(0)
	if base.F64_gt(AR, AS)|base.F64_lt(AR, AS) != 1 {
		goto ac
	}
h:
	ai4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ai5
	Fn3806(m, b+26592, b+3280, 216232, 1568528)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c6
	ai6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ai6
	if 1 < uint64(c6+-1) {
		goto kY
	}
	Bj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Bk = float64(0)
	if base.F64_gt(Bj, Bk)|base.F64_lt(Bj, Bk) == 1 {
		goto bu
	}
	goto M
kT:
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = A
	pP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pP
	IB = 0
	hv = *(*int32)(unsafe.Add(a, _consts[317]))
	g = hv + l1
	aAm = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[1636])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1752]))) = aAm
	aAn = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[1634])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1753]))) = aAn
	pQ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1633]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1754]))) = pQ
	pR = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1631]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1755]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1756]))) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1757]))) = pR
	aft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1752])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1758]))) = aft
	afu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1753])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1759]))) = afu
	IC = Fn3804(m, b+5200, b+5184)
	a = m.M
	if IC == IB {
		goto kZ
	}
	pS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1760]))) = pS
	pT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1761]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1762]))) = pS
	afv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = afv
	afw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = afw
	ID = Fn3804(m, b+5168, b+5152)
	a = m.M
	if ID != 0 {
		goto u
	}
	IE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if IE != 9 {
		goto k0
	}
	afx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1763]))) = afx
	afy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1764]))) = afy
	Fn1996(m, b+26592, b+5120)
	a = m.M
	IF = m.ExcPending
	if IF != 0 {
		goto a
	}
	afz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = afz
	afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = afA
k1:
	afF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if afF == 1 {
		hw = b + 24448
		goto k2
	}
	afG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1765]))) = afG
	afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1766]))) = afH
	Fn1523(m, b+26592, b+5104)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto a
	}
	hw = b + 26592
k2:
	am = *(*float64)(unsafe.Add(a, uint32(hw)))
	if base.F64_lt(base.F64_abs(am), float64(9.223372036854776e+18)) == 0 {
		goto k3
	}
	hy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
k4:
	if hy&128 == 0 {
		goto u
	}
kZ:
	afI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1767]))) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1768]))) = afJ
	Fn3806(m, b+26592, b+5088, 146088, 1562048)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pV
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = pU
	*(*int64)(unsafe.Add(a, uint32(l4))) = pV
	pW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1769]))) = pW
	pX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1770]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1771]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1772]))) = pW
	afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1773]))) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1774]))) = afL
	IJ = Fn3804(m, b+5072, b+5056)
	a = m.M
	if IJ != 0 {
		goto u
	}
k5:
	afM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1775]))) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1776]))) = afN
	Fn1162(m, b+26592, l1, b+5040)
	a = m.M
	IK = m.ExcPending
	if IK != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pZ
	p0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1777]))) = p0
	p1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1778]))) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1779]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1780]))) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1781]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1782]))) = pY
	IL = Fn3804(m, b+5024, b+5008)
	a = m.M
	if IL != 0 {
		goto k6
	}
	IM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if IM == 0 {
		goto dL
	}
	p2 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1783]))) = p2
	p3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1784]))) = p3
	afO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1785]))) = afO
	afP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1786]))) = afP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1787]))) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1788]))) = p3
	Fn1777(m, b+26592, b+4672, b+4656, -1554927784)
	a = m.M
	IN = m.ExcPending
	if IN != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p4
	afQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = afQ
	if p4 == 1 {
		hz = b + 24208
		goto k7
	}
	afR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1789]))) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1790]))) = afS
	Fn1523(m, b+26576, b+4640)
	a = m.M
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	hz = b + 26576
k7:
	an = *(*float64)(unsafe.Add(a, uint32(hz)))
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) == 0 {
		goto k8
	}
	hB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
k9:
	p5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1791]))) = p5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1792]))) = base.F64_convert_i32_s(hB | 128)
	afT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1793]))) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1794]))) = afU
	afV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1792])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1795]))) = afV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1796]))) = p5
	Fn1559(m, b+26592, b+4624, 48512, b+4608, 1563920, 1)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	afW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = afW
	afX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = afX
	p6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1797]))) = p6
	p7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1798]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1799]))) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = p7
	afY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1800]))) = afZ
	Fn824(m, b+26592, l1, b+4592, b+4576)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1801]))) = af1
	Fn3806(m, b+26592, b+4560, 147224, 1563992)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p9
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p8
	*(*int64)(unsafe.Add(a, uint32(l4))) = p9
	IS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if IS == 0 {
		goto dK
	}
	af2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1802]))) = af2
	af3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1803]))) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1804]))) = af5
	Fn1559(m, b+26592, b+4544, 147224, b+4528, 1564064, 1)
	a = m.M
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = af7
	af8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1805]))) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1806]))) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1807]))) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1808]))) = agb
	Fn743(m, b+26592, l1, b+4512, b+4496)
	a = m.M
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	IV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if IV == 0 {
		goto dJ
	}
	qa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1809]))) = qa
	qb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1810]))) = qb
	agc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1811]))) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1812]))) = agd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1813]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1814]))) = qb
	Fn1559(m, b+26592, b+4480, 148856, b+4464, 1564136, 1)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	age = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = age
	agf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1815]))) = agi
	agj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1816]))) = agj
	Fn3806(m, b+26592, b+4448, 146088, 1564208)
	a = m.M
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qd
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = qc
	*(*int64)(unsafe.Add(a, uint32(l6))) = qd
	qe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1817]))) = qe
	qf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1818]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1819]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1820]))) = qe
	agk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1821]))) = agk
	agl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1822]))) = agl
	IY = Fn3804(m, b+4432, b+4416)
	a = m.M
	if IY != 0 {
		goto la
	}
lb:
	agm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1823]))) = agm
	agn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1824]))) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1825]))) = ago
	agp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1826]))) = agp
	Fn1037(m, b+26592, b+4400, b+4384)
	a = m.M
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	agq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1827]))) = agq
	agr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1828]))) = agr
	Fn3806(m, b+26592, b+4368, 149136, 1567016)
	a = m.M
	I0 = m.ExcPending
	if I0 != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qh
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = qg
	*(*int64)(unsafe.Add(a, uint32(l6))) = qh
	qi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1817]))) = qi
	qj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1818]))) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1829]))) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1830]))) = qi
	ags = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1831]))) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1832]))) = agt
	I1 = Fn3804(m, b+4352, b+4336)
	a = m.M
	if I1 == 0 {
		goto lb
	}
la:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	agu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = agv
	qk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[592]))))
	aAo = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[593])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aAo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1833]))) = qk
	agw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1834]))) = agw
	Fn3806(m, b+26592, b+4320, 91560, 1567304)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ql
	agx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = agx
	qm = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = A
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[578]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qm
	AB = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[579])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = AB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = A
	qn = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(hC) & qn
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1591]))))
	AC = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[1594])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = AC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.I64_extend_i32_u(hD) & qn
	if ql == 1 {
		hE = b + 24400
		goto lc
	}
	agy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1835]))) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1836]))) = agz
	Fn1523(m, b+26592, b+4304)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	hE = b + 26592
lc:
	ao = *(*float64)(unsafe.Add(a, uint32(hE)))
	if base.F64_lt(base.F64_abs(ao), float64(9.223372036854776e+18)) == 0 {
		goto ld
	}
	hG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
le:
	if hC&255 == 1 {
		D = AB
		goto lf
	}
	agA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1837]))) = agA
	agB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1838]))) = agB
	Fn1523(m, b+26576, b+4288)
	a = m.M
	I4 = m.ExcPending
	if I4 != 0 {
		goto a
	}
	aAp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1839])))
	D = aAp
lf:
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto lg
	}
	hI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
lh:
	if hD&255 == 1 {
		E = AC
		goto li
	}
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1840]))) = agC
	agD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1841]))) = agD
	Fn1523(m, b+21664, b+4272)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	aAq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1842])))
	E = aAq
li:
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto lj
	}
	hK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
lk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(hK | hI&hG)
	qo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qo
	agE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1843]))) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1844]))) = agF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1845]))) = qo
	agG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1846]))) = agG
	Fn26(m, b+26592, l1, b+4256, b+4240)
	a = m.M
	I6 = m.ExcPending
	if I6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = A
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3600)))
	aAr = *(*float64)(unsafe.Add(a, uint32(g)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aAr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.I64_extend_i32_u(by) & 255
	if 1 < uint32((by+-1)&255) {
		goto ll
	}
	AJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	AK = float64(0)
	if base.F64_gt(AJ, AK)|base.F64_lt(AJ, AK) == 1 {
		goto bv
	}
ad:
	agP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1847]))) = agP
	agQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1848]))) = agQ
	Fn3806(m, b+26592, b+4160, 146088, 1567448)
	a = m.M
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	agR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = agS
	Jb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Jb == 0 {
		goto lm
	}
	agT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1849]))) = agT
	agU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1850]))) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1851]))) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1852]))) = agW
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1849])))
	if bz < 6 {
		goto bw
	}
	if bz&2147483519 == 67 {
		goto bw
	}
	aAs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1850])))
	if base.B2i32(bz != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAs) != 0) != 0 {
		bA = b + 4144
		goto ln
	}
bw:
	bA = b + 4128
ln:
	agX = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agX
	agY = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agY
	goto b
u:
	ag5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1853]))) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1854]))) = ag6
	Fn3806(m, b+26592, b+4944, 211744, 1567592)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qw
	qx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1855]))) = qx
	qy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1856]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1857]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1858]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1859]))) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1860]))) = qv
	hL = Fn3804(m, b+4928, b+4912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if hL != 0 {
		goto lo
	}
	AL = float64(1)
lp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = AL
	if hL != 0 {
		goto lq
	}
	qz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = A
	qA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[586]))))
	aAt = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[587])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aAt
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1861]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1862]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1863]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1864]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1865]))) = aX
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1866]))) = ag7
	Fn2475(m, b+20160, b+4896, b+4880)
	a = m.M
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	aAu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	hM = hv + base.I32_trunc_sat_f64_u(aAu)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+uint32(_consts[1578]))))
	AM = *(*float64)(unsafe.Add(a, uint32(hM)+uint32(_consts[1580])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = AM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.I64_extend_i32_u(hN) & 255
	ag8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1867])))
	if ag8 != 1 {
		goto bx
	}
	if hN&255 != 1 {
		goto bx
	}
	aAv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1868])))
	hO = base.F64_gt(aAv, AM)
lr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(hO)
lq:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cY
	ahd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ahd
	if 1 < uint64(cY+-1) {
		goto ls
	}
	AN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	AO = float64(0)
	if base.F64_gt(AN, AO)|base.F64_lt(AN, AO) == 1 {
		goto by
	}
	goto j
k0:
	afB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1869]))) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = afC
	Fn3806(m, b+26592, b+5136, 48512, 1561976)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto a
	}
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = afE
	goto k1
k3:
	if 9218868437227405311 < base.I64_reinterpret_f64(am)&9223372036854775807 {
		hx = 0
		goto lt
	}
	Ax = float64(4.294967296e+09)
	eH = base.F64_copysign(base.F64_sub(am, base.F64_mul(base.F64_trunc(base.F64_mul(am, float64(2.3283064365386963e-10))), Ax)), am)
	if base.F64_lt(eH, float64(0)) != 0 {
		goto lu
	}
	Ay = eH
lv:
	hx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ay))
lt:
	hy = hx
	goto k4
lu:
	Ay = base.F64_add(eH, Ax)
	goto lv
k6:
	ag1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1870]))) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1871]))) = ag2
	Fn3806(m, b+26592, b+4992, 149136, 1567520)
	a = m.M
	Jc = m.ExcPending
	if Jc != 0 {
		goto a
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qs
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = qr
	*(*int64)(unsafe.Add(a, uint32(l4))) = qs
	qt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1769]))) = qt
	qu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1770]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1872]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1873]))) = qt
	ag3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1874]))) = ag3
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1875]))) = ag4
	Jd = Fn3804(m, b+4976, b+4960)
	a = m.M
	if Jd == 0 {
		goto k5
	}
	goto u
k8:
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		hA = 0
		goto lw
	}
	Az = float64(4.294967296e+09)
	eI = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), Az)), an)
	if base.F64_lt(eI, float64(0)) != 0 {
		goto lx
	}
	AA = eI
ly:
	hA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AA))
lw:
	hB = hA
	goto k9
lx:
	AA = base.F64_add(eI, Az)
	goto ly
ld:
	if 9218868437227405311 < base.I64_reinterpret_f64(ao)&9223372036854775807 {
		hF = 0
		goto lz
	}
	AD = float64(4.294967296e+09)
	eJ = base.F64_copysign(base.F64_sub(ao, base.F64_mul(base.F64_trunc(base.F64_mul(ao, float64(2.3283064365386963e-10))), AD)), ao)
	if base.F64_lt(eJ, float64(0)) != 0 {
		goto lA
	}
	AE = eJ
lB:
	hF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AE))
lz:
	hG = hF
	goto le
lA:
	AE = base.F64_add(eJ, AD)
	goto lB
lg:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		hH = 0
		goto lC
	}
	AF = float64(4.294967296e+09)
	eK = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), AF)), D)
	if base.F64_lt(eK, float64(0)) != 0 {
		goto lD
	}
	AG = eK
lE:
	hH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AG))
lC:
	hI = hH
	goto lh
lD:
	AG = base.F64_add(eK, AF)
	goto lE
lj:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		hJ = 0
		goto lF
	}
	AH = float64(4.294967296e+09)
	eL = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), AH)), E)
	if base.F64_lt(eL, float64(0)) != 0 {
		goto lG
	}
	AI = eL
lH:
	hJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AI))
lF:
	hK = hJ
	goto lk
lG:
	AI = base.F64_add(eL, AH)
	goto lH
bv:
	agJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = agJ
	agK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1876]))) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1877]))) = agM
	Fn3806(m, b+26592, b+4208, 216184, 1567376)
	a = m.M
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qq
	agN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1878]))) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1879]))) = agO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1880]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1881]))) = qp
	Fn406(m, b+26592, l1, b+4192, b+4176)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	goto ad
ll:
	if by&255 == 0 {
		goto ad
	}
	agH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1882]))) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1883]))) = agI
	I7 = Fn3680(m, b+4224)
	a = m.M
	if I7 == 0 {
		goto ad
	}
	goto bv
lm:
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agZ
	ag0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag0
	goto b
lo:
	AL = float64(0)
	goto lp
bx:
	ag9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1867])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1884]))) = ag9
	aha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1868])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1885]))) = aha
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1886]))) = ahb
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1887]))) = ahc
	Jg = Fn3800(m, b+4864, b+4848)
	a = m.M
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	hO = base.B2i32(Jg == 1)
	goto lr
by:
	Jj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Jj == 0 {
		goto dI
	}
	qB = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1888]))) = qB
	qC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1889]))) = qC
	ahg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1890]))) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1891]))) = ahh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1892]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1893]))) = qC
	Fn1777(m, b+26592, b+4816, b+4800, -1554927784)
	a = m.M
	Jk = m.ExcPending
	if Jk != 0 {
		goto a
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qD
	ahi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ahi
	if qD == 1 {
		hP = b + 24208
		goto lI
	}
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1894]))) = ahj
	ahk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1895]))) = ahk
	Fn1523(m, b+26576, b+4784)
	a = m.M
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	hP = b + 26576
lI:
	ap = *(*float64)(unsafe.Add(a, uint32(hP)))
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) == 0 {
		goto lJ
	}
	hR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
lK:
	qE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1896]))) = qE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1897]))) = base.F64_convert_i32_s(hR | 128)
	ahl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1898]))) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1899]))) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1897])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1900]))) = ahn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1901]))) = qE
	Fn1559(m, b+26592, b+4768, 48512, b+4752, 1567664, 1)
	a = m.M
	Jm = m.ExcPending
	if Jm != 0 {
		goto a
	}
	aho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aho
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ahp
	cZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	qF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1902]))) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1903]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1904]))) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1905]))) = cZ
	ahq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1906]))) = ahq
	ahr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1907]))) = ahr
	Fn824(m, b+26592, l1, b+4736, b+4720)
	a = m.M
	Jn = m.ExcPending
	if Jn != 0 {
		goto a
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Jo == 0 {
		goto dH
	}
	qG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1908]))) = qG
	qH = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1909]))) = qH
	ahs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aht = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1910]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1911]))) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1912]))) = aht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1913]))) = ahs
	Fn1559(m, b+26592, b+4704, 148216, b+4688, 1567736, 1)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	ahu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ahv
	goto j
ls:
	if cY == 0 {
		goto j
	}
	ahe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1914]))) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1915]))) = ahf
	Ji = Fn3680(m, b+4832)
	a = m.M
	if Ji == 0 {
		goto j
	}
	goto by
lJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		hQ = 0
		goto lL
	}
	AP = float64(4.294967296e+09)
	eM = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), AP)), ap)
	if base.F64_lt(eM, float64(0)) != 0 {
		goto lM
	}
	AQ = eM
lN:
	hQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AQ))
lL:
	hR = hQ
	goto lK
lM:
	AQ = base.F64_add(eM, AP)
	goto lN
ac:
	ahy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1916]))) = ahy
	ahz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1917]))) = ahz
	Fn1162(m, b+26592, l1, b+4096)
	a = m.M
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	ahA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ahA
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ahB
	qJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1918]))) = qJ
	qK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1919]))) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = qJ
	ahC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ahC
	ahD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ahD
	Js = Fn3804(m, b+4080, b+4064)
	a = m.M
	if Js != 0 {
		goto lO
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Jt == 0 {
		goto dG
	}
	qL = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1920]))) = qL
	qM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1921]))) = qM
	ahE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ahF
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = qM
	Fn1777(m, b+26592, b+3744, b+3728, -1554927784)
	a = m.M
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qN
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ahG
	if qN == 1 {
		hS = b + 24208
		goto lP
	}
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ahH
	ahI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ahI
	Fn1523(m, b+26576, b+3712)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
	hS = b + 26576
lP:
	aq = *(*float64)(unsafe.Add(a, uint32(hS)))
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto lQ
	}
	hU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
lR:
	qO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1922]))) = qO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1923]))) = base.F64_convert_i32_s(hU | 128)
	ahJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ahJ
	ahK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ahK
	ahL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1923])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ahL
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = qO
	Fn1559(m, b+26592, b+3696, 48512, b+3680, 1567808, 1)
	a = m.M
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	ahM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ahN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	ahO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ahO
	ahP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ahP
	Fn3806(m, b+26592, b+3664, 147224, 1567880)
	a = m.M
	Jx = m.ExcPending
	if Jx != 0 {
		goto a
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = qP
	*(*int64)(unsafe.Add(a, uint32(l4))) = qQ
	Jy = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Jy == 0 {
		goto dF
	}
	ahQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ahQ
	ahR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ahS
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ahT
	Fn1559(m, b+26592, b+3648, 147224, b+3632, 1567952, 1)
	a = m.M
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ahU
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ahV
	ahW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ahX
	ahY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ahY
	ahZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ahZ
	Fn743(m, b+26592, l1, b+3616, b+3600)
	a = m.M
	JA = m.ExcPending
	if JA != 0 {
		goto a
	}
	qR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1924]))) = qR
	qS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1925]))) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = qS
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ah0
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ah1
	Fn824(m, b+26592, l1, b+3584, b+3568)
	a = m.M
	JB = m.ExcPending
	if JB != 0 {
		goto a
	}
	ah2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ah2
	ah3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ah3
	Fn3806(m, b+26592, b+3552, 211744, 1568024)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = qU
	qV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1926]))) = qV
	qW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1927]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = qT
	hV = Fn3804(m, b+3536, b+3520)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_s(hV)
	if hV == 0 {
		goto lS
	}
	ah4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ah5
	Fn3806(m, b+26592, b+3504, 216080, 1568096)
	a = m.M
	JD = m.ExcPending
	if JD != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = qX
	JE = Fn3786(m, b+3488, 216096, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if JE != 0 {
		goto lT
	}
	AV = float64(1)
lU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = AV
lS:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c0
	ah6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah6
	if 1 < uint64(c0+-1) {
		goto lV
	}
	AW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	AX = float64(0)
	if base.F64_gt(AW, AX)|base.F64_lt(AW, AX) == 1 {
		goto bz
	}
ae:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c1
	aib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aib
	if 1 < uint64(c1+-1) {
		goto lW
	}
	AZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	A0 = float64(0)
	if base.F64_gt(AZ, A0)|base.F64_lt(AZ, A0) == 1 {
		goto bA
	}
af:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c3
	aij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aij
	if 1 < uint64(c3+-1) {
		goto lX
	}
	A3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	A4 = float64(0)
	if base.F64_gt(A3, A4)|base.F64_lt(A3, A4) == 1 {
		goto bB
	}
ag:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if 1 < uint64(q1+-1) {
		goto lY
	}
	A6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	A7 = float64(0)
	if base.F64_gt(A6, A7)|base.F64_lt(A6, A7) == 1 {
		goto bC
	}
	goto h
kX:
	if qI == 0 {
		goto ac
	}
	ahw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1928]))) = ahw
	ahx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1929]))) = ahx
	Jq = Fn3680(m, b+4112)
	a = m.M
	if Jq != 0 {
		goto h
	}
	goto ac
lO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	eP = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eP
	hY = *(*int32)(unsafe.Add(a, _consts[317]))
	hZ = hY + l1
	q4 = int64(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[586]))))
	aAx = *(*float64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[587])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aAx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q4
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1930]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1931]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aY
	aiw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = aiw
	Fn2475(m, b+26592, b+4048, b+4032)
	a = m.M
	JR = m.ExcPending
	if JR != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = q5
	aix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aix
	if q5 == 1 {
		h0 = b + 24448
		goto lZ
	}
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aiy
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aiz
	Fn1523(m, b+26592, b+4016)
	a = m.M
	JS = m.ExcPending
	if JS != 0 {
		goto a
	}
	h0 = b + 26592
lZ:
	A8 = *(*float64)(unsafe.Add(a, uint32(h0)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_add(A8, A8)
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aiB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	Fn3806(m, b+26592, b+4000, 216208, 1568312)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = q6
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aiC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eP
	aAy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if q6 == 1 {
		A9 = eP
		h1 = b + 24416
		goto l0
	}
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = aiE
	Fn1523(m, b+21664, b+3984)
	a = m.M
	JU = m.ExcPending
	if JU != 0 {
		goto a
	}
	aAz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	A9 = aAz
	h1 = b + 21664
l0:
	h2 = hY + base.I32_trunc_sat_f64_u(A9)
	Ba = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[1580])))
	q7 = int64(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[1578]))))
	aAA = *(*float64)(unsafe.Add(a, uint32(h1)))
	Bb = base.F64_sub(aAy, aAA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1839]))) = Bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = q7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Ba
	q8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1932]))) = q8
	if q7 != q8 {
		goto l1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	h3 = base.F64_gt(Bb, Ba)
	if h3 != 0 {
		goto l2
	}
	Bc = float64(0)
l3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Bc
	if h3 != 0 {
		goto bD
	}
bE:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c4
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aiL
	if 1 < uint64(c4+-1) {
		goto l4
	}
	Bf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	Bg = float64(0)
	if base.F64_gt(Bf, Bg)|base.F64_lt(Bf, Bg) == 1 {
		goto bF
	}
	goto h
lQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		hT = 0
		goto l5
	}
	AT = float64(4.294967296e+09)
	eN = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), AT)), aq)
	if base.F64_lt(eN, float64(0)) != 0 {
		goto l6
	}
	AU = eN
l7:
	hT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(AU))
l5:
	hU = hT
	goto lR
l6:
	AU = base.F64_add(eN, AT)
	goto l7
lT:
	AV = float64(0)
	goto lU
bz:
	ah9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ah9
	aia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aia
	Fn3806(m, b+26592, b+3456, 216080, 1568168)
	a = m.M
	JG = m.ExcPending
	if JG != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = qZ
	JH = Fn3786(m, b+3440, 206512, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if JH != 0 {
		goto l8
	}
	AY = float64(1)
l9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = AY
	goto ae
lV:
	if c0 == 0 {
		goto ae
	}
	ah7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ah7
	ah8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ah8
	JF = Fn3680(m, b+3472)
	a = m.M
	if JF == 0 {
		goto ae
	}
	goto bz
l8:
	AY = float64(0)
	goto l9
bA:
	aie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aie
	aif = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aif
	Fn3806(m, b+26592, b+3408, 147936, 1568240)
	a = m.M
	JJ = m.ExcPending
	if JJ != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c2
	aig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aig
	if 1 < uint64(c2+-1) {
		goto ma
	}
	A1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	A2 = float64(0)
	bB = base.F64_gt(A1, A2) | base.F64_lt(A1, A2) ^ 1
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(bB)
	goto af
lW:
	if c1 == 0 {
		goto af
	}
	aic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aic
	aid = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aid
	JI = Fn3680(m, b+3424)
	a = m.M
	if JI == 0 {
		goto af
	}
	goto bA
ma:
	if base.B2i32(c2 == 0) != 0 {
		bB = 1
		goto bG
	}
	aih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aii
	JK = Fn3680(m, b+3392)
	a = m.M
	bB = base.B2i32(JK == 0)
	goto bG
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(l1)
	JM = *(*int32)(unsafe.Add(a, _consts[317]))
	hW = JM + l1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+3600)))
	eO = *(*float64)(unsafe.Add(a, uint32(hW)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.I64_extend_i32_u(bC) & 255
	hX = 1
	if uint32(hX) < uint32((bC+-1)&255) {
		goto mb
	}
	A5 = float64(0)
	bD = base.F64_gt(eO, A5) | base.F64_lt(eO, A5) ^ 1
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(bD)
	goto ag
lX:
	if c3 == 0 {
		goto ag
	}
	aik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ail
	JL = Fn3680(m, b+3376)
	a = m.M
	if JL == 0 {
		goto ag
	}
	goto bB
mb:
	if bC&255 == 0 {
		bD = hX
		goto bH
	}
	aim = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aim
	ain = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ain
	JN = Fn3680(m, b+3360)
	a = m.M
	bD = base.B2i32(JN == 0)
	goto bH
bC:
	aiq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = air
	Fn1107(m, b+26592, l1, b+3328)
	a = m.M
	JP = m.ExcPending
	if JP != 0 {
		goto a
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if JQ == 0 {
		goto mc
	}
	q2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1933]))) = q2
	q3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1934]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = q2
	ais = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ais
	ait = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ait
	bE = b + 3312
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if bF < 6 {
		goto bI
	}
	if bF&2147483519 == 67 {
		goto bI
	}
	aAw = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.B2i32(bF != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAw) != 0) != 0 {
		bG = bE
		goto md
	}
bI:
	bG = b + 3296
md:
	aiu = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiv
	goto b
lY:
	if q1 == 0 {
		goto h
	}
	aio = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aio
	aip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aip
	JO = Fn3680(m, b+3344)
	a = m.M
	if JO == 0 {
		goto h
	}
	goto bC
mc:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bD:
	q9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1935]))) = q9
	ra = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1936]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = q9
	aiJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = aiK
	JW = Fn3804(m, b+3936, b+3920)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if JW != 0 {
		goto me
	}
	Be = float64(1)
mf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Be
	goto bE
l1:
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1932])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = aiF
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1839])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aiH
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aiI
	h4 = Fn3800(m, b+3968, b+3952)
	a = m.M
	JV = m.ExcPending
	if JV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if h4 == 1 {
		goto mg
	}
	Bd = float64(0)
mh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Bd
	if h4 != 1 {
		goto bE
	}
	goto bD
l2:
	Bc = float64(1)
	goto l3
mg:
	Bd = float64(1)
	goto mh
me:
	Be = float64(0)
	goto mf
bF:
	JY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if JY == 0 {
		goto dE
	}
	rb = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1937]))) = rb
	rc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1938]))) = rc
	aiO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = aiP
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = rc
	Fn1777(m, b+26592, b+3888, b+3872, -1554927784)
	a = m.M
	JZ = m.ExcPending
	if JZ != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rd
	aiQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aiQ
	if rd == 1 {
		h5 = b + 24208
		goto mi
	}
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aiS
	Fn1523(m, b+26576, b+3856)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	h5 = b + 26576
mi:
	ar = *(*float64)(unsafe.Add(a, uint32(h5)))
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto mj
	}
	h7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
mk:
	re = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1939]))) = re
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1940]))) = base.F64_convert_i32_s(h7 | 128)
	aiT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = aiT
	aiU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aiU
	aiV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1940])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = aiV
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = re
	Fn1559(m, b+26592, b+3840, 48512, b+3824, 1568384, 1)
	a = m.M
	J1 = m.ExcPending
	if J1 != 0 {
		goto a
	}
	aiW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aiW
	aiX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aiX
	c5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	rf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1941]))) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1942]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c5
	aiY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aiZ
	Fn824(m, b+26592, l1, b+3808, b+3792)
	a = m.M
	J2 = m.ExcPending
	if J2 != 0 {
		goto a
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if J3 == 0 {
		goto dD
	}
	rg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1943]))) = rg
	rh = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1944]))) = rh
	ai0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ai1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ai1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ai0
	Fn1559(m, b+26592, b+3776, 148216, b+3760, 1568456, 1)
	a = m.M
	J4 = m.ExcPending
	if J4 != 0 {
		goto a
	}
	ai2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ai2
	ai3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai3
	goto h
l4:
	if c4 == 0 {
		goto h
	}
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aiM
	aiN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aiN
	JX = Fn3680(m, b+3904)
	a = m.M
	if JX == 0 {
		goto h
	}
	goto bF
mj:
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		h6 = 0
		goto ml
	}
	Bh = float64(4.294967296e+09)
	eQ = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), Bh)), ar)
	if base.F64_lt(eQ, float64(0)) != 0 {
		goto mm
	}
	Bi = eQ
mn:
	h6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bi))
ml:
	h7 = h6
	goto mk
mm:
	Bi = base.F64_add(eQ, Bh)
	goto mn
bu:
	ai9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ai9
	aja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ajc
	Fn3806(m, b+26592, b+3248, 146088, 1568600)
	a = m.M
	J7 = m.ExcPending
	if J7 != 0 {
		goto a
	}
	ajd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ajd
	aje = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aje
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if J8 == 0 {
		goto dC
	}
	ajf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ajg
	ajh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ajh
	aji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aji
	Fn1559(m, b+26592, b+3232, 149136, b+3216, 1568672, 1)
	a = m.M
	J9 = m.ExcPending
	if J9 != 0 {
		goto a
	}
	ajj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ajk
	Ka = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Ka == 0 {
		goto dB
	}
	ajl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ajm
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ajo
	Fn1559(m, b+26592, b+3200, 146088, b+3184, 1568744, 1)
	a = m.M
	Kb = m.ExcPending
	if Kb != 0 {
		goto a
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ri
	goto j
kY:
	if c6 == 0 {
		goto M
	}
	ai7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ai7
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ai8
	J6 = Fn3680(m, b+3264)
	a = m.M
	if J6 == 0 {
		goto M
	}
	goto bu
es:
	Bl = float64(0)
	goto et
eu:
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ajL
	id = b + 24448
	aAB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_eq(aAB, float64(0)) != 0 {
		aK = id
		goto N
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Kn == 0 {
		goto dz
	}
	rw = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1945]))) = rw
	rx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1946]))) = rx
	ajM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ajN
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = rx
	Fn1777(m, b+26592, b+1968, b+1952, -1554927784)
	a = m.M
	Ko = m.ExcPending
	if Ko != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ry
	ajO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ajO
	if ry == 1 {
		ie = b + 24208
		goto mo
	}
	ajP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ajQ
	Fn1523(m, b+26576, b+1936)
	a = m.M
	Kp = m.ExcPending
	if Kp != 0 {
		goto a
	}
	ie = b + 26576
mo:
	at = *(*float64)(unsafe.Add(a, uint32(ie)))
	if base.F64_lt(base.F64_abs(at), float64(9.223372036854776e+18)) == 0 {
		goto mp
	}
	ih = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
mq:
	rz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1947]))) = rz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1948]))) = base.F64_convert_i32_s(ih | 8192)
	ajR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ajS
	ajT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1948])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ajT
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rz
	Fn1559(m, b+26592, b+1920, 48512, b+1904, 1570256, 1)
	a = m.M
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rA
	aK = id
	goto N
ev:
	Bm = float64(0)
	goto ew
ex:
	Bn = float64(0)
	goto ey
eA:
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		ib = 0
		goto mr
	}
	Bo = float64(4.294967296e+09)
	eR = base.F64_copysign(base.F64_sub(as, base.F64_mul(base.F64_trunc(base.F64_mul(as, float64(2.3283064365386963e-10))), Bo)), as)
	if base.F64_lt(eR, float64(0)) != 0 {
		goto ms
	}
	Bp = eR
mt:
	ib = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bp))
mr:
	ic = ib
	goto eB
ms:
	Bp = base.F64_add(eR, Bo)
	goto mt
mp:
	if 9218868437227405311 < base.I64_reinterpret_f64(at)&9223372036854775807 {
		ig = 0
		goto mu
	}
	Bq = float64(4.294967296e+09)
	eS = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), Bq)), at)
	if base.F64_lt(eS, float64(0)) != 0 {
		goto mv
	}
	Br = eS
mw:
	ig = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Br))
mu:
	ih = ig
	goto mq
mv:
	Br = base.F64_add(eS, Bq)
	goto mw
eC:
	akw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = akx
	Fn1107(m, b+26592, l1, b+1728)
	a = m.M
	KE = m.ExcPending
	if KE != 0 {
		goto a
	}
	aky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = akz
	goto eN
eE:
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		ij = 0
		goto mx
	}
	Bs = float64(4.294967296e+09)
	eT = base.F64_copysign(base.F64_sub(au, base.F64_mul(base.F64_trunc(base.F64_mul(au, float64(2.3283064365386963e-10))), Bs)), au)
	if base.F64_lt(eT, float64(0)) != 0 {
		goto my
	}
	Bt = eT
mz:
	ij = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bt))
mx:
	ik = ij
	goto eF
my:
	Bt = base.F64_add(eT, Bs)
	goto mz
eH:
	aj3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aj3
	aj4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aj4
	Fn3806(m, b+26592, b+1696, 48512, 1570328)
	a = m.M
	Ku = m.ExcPending
	if Ku != 0 {
		goto a
	}
	aj5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aj5
	aj6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aj6
	goto eI
eK:
	if 9218868437227405311 < base.I64_reinterpret_f64(av)&9223372036854775807 {
		in = 0
		goto mA
	}
	Bu = float64(4.294967296e+09)
	eU = base.F64_copysign(base.F64_sub(av, base.F64_mul(base.F64_trunc(base.F64_mul(av, float64(2.3283064365386963e-10))), Bu)), av)
	if base.F64_lt(eU, float64(0)) != 0 {
		goto mB
	}
	Bv = eU
mC:
	in = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bv))
mA:
	io = in
	goto eL
mB:
	Bv = base.F64_add(eU, Bu)
	goto mC
aQ:
	akd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = akd
	ake = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ake
	Fn1107(m, b+26592, l1, b+1632)
	a = m.M
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	akf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = akf
	akg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = akg
	Fn3806(m, b+26592, b+1616, 148856, 1570400)
	a = m.M
	Ky = m.ExcPending
	if Ky != 0 {
		goto a
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = rC
	akh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = akh
	if rC == 1 {
		ip = b + 24400
		goto mD
	}
	aki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aki
	akj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = akj
	Fn1523(m, b+26592, b+1600)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	ip = b + 26592
mD:
	aw = *(*float64)(unsafe.Add(a, uint32(ip)))
	if base.F64_lt(base.F64_abs(aw), float64(9.223372036854776e+18)) == 0 {
		goto mE
	}
	ir = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
mF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	is = ir & 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(is)
	if is == 0 {
		goto mG
	}
	KA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if KA == 0 {
		goto dy
	}
	rD = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1949]))) = rD
	rE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1950]))) = rE
	akk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = akk
	akl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = akl
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = rE
	Fn1777(m, b+26592, b+1584, b+1568, -1554927784)
	a = m.M
	KB = m.ExcPending
	if KB != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rF
	akm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = akm
	if rF == 1 {
		it = b + 24208
		goto mH
	}
	akn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = akn
	ako = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ako
	Fn1523(m, b+26576, b+1552)
	a = m.M
	KC = m.ExcPending
	if KC != 0 {
		goto a
	}
	it = b + 26576
mH:
	ax = *(*float64)(unsafe.Add(a, uint32(it)))
	if base.F64_lt(base.F64_abs(ax), float64(9.223372036854776e+18)) == 0 {
		goto mI
	}
	iv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
mJ:
	rG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1951]))) = rG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1952]))) = base.F64_convert_i32_s(iv | 8192)
	akp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = akq
	akr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1952])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = akr
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = rG
	Fn1559(m, b+26592, b+1536, 48512, b+1520, 1570472, 1)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rH
mG:
	aks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aks
	akt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = akt
	goto O
eM:
	if c8 == 0 {
		goto O
	}
	akb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = akc
	Kw = Fn3680(m, b+1648)
	a = m.M
	if Kw == 0 {
		goto O
	}
	goto aQ
mE:
	if 9218868437227405311 < base.I64_reinterpret_f64(aw)&9223372036854775807 {
		iq = 0
		goto mK
	}
	By = float64(4.294967296e+09)
	eV = base.F64_copysign(base.F64_sub(aw, base.F64_mul(base.F64_trunc(base.F64_mul(aw, float64(2.3283064365386963e-10))), By)), aw)
	if base.F64_lt(eV, float64(0)) != 0 {
		goto mL
	}
	Bz = eV
mM:
	iq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bz))
mK:
	ir = iq
	goto mF
mL:
	Bz = base.F64_add(eV, By)
	goto mM
mI:
	if 9218868437227405311 < base.I64_reinterpret_f64(ax)&9223372036854775807 {
		iu = 0
		goto mN
	}
	BA = float64(4.294967296e+09)
	eW = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), BA)), ax)
	if base.F64_lt(eW, float64(0)) != 0 {
		goto mO
	}
	BB = eW
mP:
	iu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(BB))
mN:
	iv = iu
	goto mJ
mO:
	BB = base.F64_add(eW, BA)
	goto mP
eO:
	BC = float64(0)
	goto eP
eR:
	BD = float64(0)
	goto eS
eU:
	BE = float64(0)
	goto eV
aR:
	akT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = akT
	akU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = akU
	Fn3806(m, b+26592, b+1312, 149152, 1570760)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = rT
	Fn3806(m, b+26592, b+1296, 176368, 1570832)
	a = m.M
	KM = m.ExcPending
	if KM != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rW
	rX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1953]))) = rX
	rY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1954]))) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = rV
	KN = Fn3804(m, b+1280, b+1264)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if KN != 0 {
		goto mQ
	}
	BH = float64(1)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = BH
	goto P
eW:
	if db == 0 {
		goto P
	}
	akR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = akR
	akS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = akS
	KK = Fn3680(m, b+1328)
	a = m.M
	if KK == 0 {
		goto P
	}
	goto aR
mQ:
	BH = float64(0)
	goto mR
aS:
	akY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = akZ
	Fn3806(m, b+26592, b+1232, 149152, 1570904)
	a = m.M
	KP = m.ExcPending
	if KP != 0 {
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = rZ
	Fn3806(m, b+26592, b+1216, 176368, 1570976)
	a = m.M
	KQ = m.ExcPending
	if KQ != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r1
	Fn3806(m, b+26592, b+1200, 176384, 1571048)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = de
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(l6))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dd
	goto Q
eX:
	if dc == 0 {
		goto Q
	}
	akW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = akW
	akX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = akX
	KO = Fn3680(m, b+1248)
	a = m.M
	if KO == 0 {
		goto Q
	}
	goto aS
eY:
	BK = float64(0)
	goto eZ
e1:
	BL = float64(0)
	goto e2
aT:
	ak7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ak7
	ak8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ak8
	Fn3806(m, b+26592, b+1056, 149152, 1571336)
	a = m.M
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = se
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = se
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = sd
	Fn3806(m, b+24240, b+1040, 176368, 1571408)
	a = m.M
	KY = m.ExcPending
	if KY != 0 {
		goto a
	}
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ak9
	ala = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ala
	Fn3806(m, b+26592, b+1024, 176384, 1571480)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dg
	goto R
e3:
	if df == 0 {
		goto R
	}
	ak5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak5
	ak6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ak6
	KW = Fn3680(m, b+1072)
	a = m.M
	if KW == 0 {
		goto R
	}
	goto aT
e4:
	BO = float64(0)
	goto e5
e8:
	if 9218868437227405311 < base.I64_reinterpret_f64(ay)&9223372036854775807 {
		iB = 0
		goto mS
	}
	BP = float64(4.294967296e+09)
	eX = base.F64_copysign(base.F64_sub(ay, base.F64_mul(base.F64_trunc(base.F64_mul(ay, float64(2.3283064365386963e-10))), BP)), ay)
	if base.F64_lt(eX, float64(0)) != 0 {
		goto mT
	}
	BQ = eX
mU:
	iB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(BQ))
mS:
	iC = iB
	goto e9
mT:
	BQ = base.F64_add(eX, BP)
	goto mU
fa:
	BR = float64(0)
	goto fb
fd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
eh:
	BS = float64(0)
	goto ei
ek:
	BT = float64(0)
	goto el
eo:
	if 9218868437227405311 < base.I64_reinterpret_f64(az)&9223372036854775807 {
		iI = 0
		goto mV
	}
	BU = float64(4.294967296e+09)
	eY = base.F64_copysign(base.F64_sub(az, base.F64_mul(base.F64_trunc(base.F64_mul(az, float64(2.3283064365386963e-10))), BU)), az)
	if base.F64_lt(eY, float64(0)) != 0 {
		goto mW
	}
	BV = eY
mX:
	iI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(BV))
mV:
	iJ = iI
	goto ep
mW:
	BV = base.F64_add(eY, BU)
	goto mX
eq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ef:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
eb:
	if 9218868437227405311 < base.I64_reinterpret_f64(aA)&9223372036854775807 {
		iM = 0
		goto mY
	}
	BW = float64(4.294967296e+09)
	eZ = base.F64_copysign(base.F64_sub(aA, base.F64_mul(base.F64_trunc(base.F64_mul(aA, float64(2.3283064365386963e-10))), BW)), aA)
	if base.F64_lt(eZ, float64(0)) != 0 {
		goto mZ
	}
	BX = eZ
m0:
	iM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(BX))
mY:
	iN = iM
	goto ec
mZ:
	BX = base.F64_add(eZ, BW)
	goto m0
ed:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
z:
	amq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = amq
	amr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = amr
	goto ck
dt:
	Mk = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Mk == 0 {
		goto dn
	}
	amM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = amM
	amN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = amN
	amO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = amP
	Fn1559(m, b+26592, b+3120, 146088, b+3104, 1568960, 1)
	a = m.M
	Ml = m.ExcPending
	if Ml != 0 {
		goto a
	}
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = amQ
	amR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = amR
	goto du
dp:
	anS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = anS
	anT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = anT
	Fn1107(m, b+26592, l1, b+2976)
	a = m.M
	MM = m.ExcPending
	if MM != 0 {
		goto a
	}
	MN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if MN == 0 {
		goto m1
	}
	tu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1955]))) = tu
	tv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1956]))) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = tu
	anU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = anU
	anV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = anV
	bU = b + 2960
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV < 6 {
		goto bJ
	}
	if bV&2147483519 == 67 {
		goto bJ
	}
	aAO = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.B2i32(bV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aAO) != 0) != 0 {
		bW = bU
		goto m2
	}
bJ:
	bW = b + 2944
m2:
	anW = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anW
	anX = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anX
	goto b
m3:
	e0 = BY
	goto aL
dr:
	am6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = am6
	am7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = am7
	Fn3806(m, b+26592, b+2832, 149136, 1569320)
	a = m.M
	Mu = m.ExcPending
	if Mu != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tj
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ti
	*(*int64)(unsafe.Add(a, uint32(l6))) = tj
	tk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = tk
	tl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = tk
	am8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = am8
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = am9
	Mv = Fn3804(m, b+2816, b+2800)
	a = m.M
	if Mv == 0 {
		goto dq
	}
	goto m3
aM:
	tt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = tt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	anH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[578]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = anH
	aAM = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[579])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aAM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	anI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1591]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = anI
	aAN = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1594])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aAN
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if anJ == 1 {
		iO = b + 24368
		goto m4
	}
	anK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = anK
	anL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = anL
	Fn1523(m, b+26592, b+2576)
	a = m.M
	MJ = m.ExcPending
	if MJ != 0 {
		goto a
	}
	iO = b + 26592
m4:
	aB = *(*float64)(unsafe.Add(a, uint32(iO)))
	if base.F64_lt(base.F64_abs(aB), float64(9.223372036854776e+18)) == 0 {
		goto m5
	}
	iQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
m6:
	anM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if anM == 1 {
		iR = b + 24432
		goto m7
	}
	anN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = anN
	anO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = anO
	Fn1523(m, b+26576, b+2560)
	a = m.M
	MK = m.ExcPending
	if MK != 0 {
		goto a
	}
	iR = b + 26576
m7:
	aC = *(*float64)(unsafe.Add(a, uint32(iR)))
	if base.F64_lt(base.F64_abs(aC), float64(9.223372036854776e+18)) == 0 {
		goto m8
	}
	iT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
m9:
	anP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if anP == 1 {
		iU = b + 24400
		goto na
	}
	anQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = anQ
	anR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = anR
	Fn1523(m, b+21664, b+2544)
	a = m.M
	ML = m.ExcPending
	if ML != 0 {
		goto a
	}
	iU = b + 21664
na:
	aD = *(*float64)(unsafe.Add(a, uint32(iU)))
	if base.F64_lt(base.F64_abs(aD), float64(9.223372036854776e+18)) == 0 {
		goto nb
	}
	iW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
nc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_s(iW | iT&iQ)
	goto aH
ds:
	if ts == 0 {
		goto L
	}
	anF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = anF
	anG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = anG
	MI = Fn3680(m, b+2592)
	a = m.M
	if MI == 0 {
		goto L
	}
	goto aM
m5:
	if 9218868437227405311 < base.I64_reinterpret_f64(aB)&9223372036854775807 {
		iP = 0
		goto nd
	}
	B1 = float64(4.294967296e+09)
	e1 = base.F64_copysign(base.F64_sub(aB, base.F64_mul(base.F64_trunc(base.F64_mul(aB, float64(2.3283064365386963e-10))), B1)), aB)
	if base.F64_lt(e1, float64(0)) != 0 {
		goto ne
	}
	B2 = e1
nf:
	iP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B2))
nd:
	iQ = iP
	goto m6
ne:
	B2 = base.F64_add(e1, B1)
	goto nf
m8:
	if 9218868437227405311 < base.I64_reinterpret_f64(aC)&9223372036854775807 {
		iS = 0
		goto ng
	}
	B3 = float64(4.294967296e+09)
	e2 = base.F64_copysign(base.F64_sub(aC, base.F64_mul(base.F64_trunc(base.F64_mul(aC, float64(2.3283064365386963e-10))), B3)), aC)
	if base.F64_lt(e2, float64(0)) != 0 {
		goto nh
	}
	B4 = e2
ni:
	iS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B4))
ng:
	iT = iS
	goto m9
nh:
	B4 = base.F64_add(e2, B3)
	goto ni
nb:
	if 9218868437227405311 < base.I64_reinterpret_f64(aD)&9223372036854775807 {
		iV = 0
		goto nj
	}
	B5 = float64(4.294967296e+09)
	e3 = base.F64_copysign(base.F64_sub(aD, base.F64_mul(base.F64_trunc(base.F64_mul(aD, float64(2.3283064365386963e-10))), B5)), aD)
	if base.F64_lt(e3, float64(0)) != 0 {
		goto nk
	}
	B6 = e3
nl:
	iV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B6))
nj:
	iW = iV
	goto nc
nk:
	B6 = base.F64_add(e3, B5)
	goto nl
m1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
dd:
	if 9218868437227405311 < base.I64_reinterpret_f64(aE)&9223372036854775807 {
		iY = 0
		goto nm
	}
	B7 = float64(4.294967296e+09)
	e4 = base.F64_copysign(base.F64_sub(aE, base.F64_mul(base.F64_trunc(base.F64_mul(aE, float64(2.3283064365386963e-10))), B7)), aE)
	if base.F64_lt(e4, float64(0)) != 0 {
		goto nn
	}
	B8 = e4
no:
	iY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B8))
nm:
	iZ = iY
	goto de
nn:
	B8 = base.F64_add(e4, B7)
	goto no
dg:
	if 9218868437227405311 < base.I64_reinterpret_f64(aF)&9223372036854775807 {
		i1 = 0
		goto np
	}
	B9 = float64(4.294967296e+09)
	e5 = base.F64_copysign(base.F64_sub(aF, base.F64_mul(base.F64_trunc(base.F64_mul(aF, float64(2.3283064365386963e-10))), B9)), aF)
	if base.F64_lt(e5, float64(0)) != 0 {
		goto nq
	}
	Ca = e5
nr:
	i1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ca))
np:
	i2 = i1
	goto dh
nq:
	Ca = base.F64_add(e5, B9)
	goto nr
ah:
	aol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aol
	aom = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = aom
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	tB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1759]))))
	aAQ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1762])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aAQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = tB
	aon = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aon
	aoo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aoo
	aop = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aop
	aoq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aoq
	aor = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aor
	Fn401(m, b+26592, l1, b+2400, b+2384, b+2368)
	a = m.M
	M4 = m.ExcPending
	if M4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = t
	tC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[592]))))
	aAR = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[593])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aAR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = tC
	aos = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aos
	aot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aou
	aov = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aov
	aow = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aow
	Fn401(m, b+26592, l1, b+2352, b+2336, b+2320)
	a = m.M
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	aAS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1756])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1957]))) = aAS
	tD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1958]))) = tD
	tE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1959]))) = tE
	tF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1758]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = tE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1960]))) = tF
	aox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1957])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aox
	i3 = Fn3804(m, b+2304, b+2288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_s(i3)
	if i3 == 0 {
		goto ns
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = t
	aAT = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1756]))) = aAT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	aoy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1758]))) = uint8(aoy)
	M6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(M6) < 3 {
		goto nt
	}
	Fn3723(m, l1)
	a = m.M
nt:
	aoz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aoz
	aoA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aoA
ns:
	aoB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aoB
	aoC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aoC
	goto c8
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3600)))
	e6 = *(*float64)(unsafe.Add(a, uint32(e)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.I64_extend_i32_u(bX) & 255
	if 1 < uint32((bX+-1)&255) {
		goto nu
	}
	Cd = float64(0)
	if base.F64_gt(e6, Cd)|base.F64_lt(e6, Cd) == 1 {
		goto l
	}
	goto ah
c7:
	if tA == 0 {
		goto l
	}
	aob = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aoc
	M1 = Fn3680(m, b+2432)
	a = m.M
	if M1 == 0 {
		goto l
	}
	goto aI
nu:
	if bX&255 == 0 {
		goto ah
	}
	aod = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aod
	aoe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aoe
	M2 = Fn3680(m, b+2416)
	a = m.M
	if M2 == 0 {
		goto ah
	}
	goto l
aJ:
	aoF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aoF
	aoG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aoG
	aoH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aoH
	aoI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aoI
	Fn3806(m, b+26592, b+2224, 216184, 1569968)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = tH
	aoJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aoJ
	aoK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aoK
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = tG
	Fn406(m, b+26592, l1, b+2208, b+2192)
	a = m.M
	M9 = m.ExcPending
	if M9 != 0 {
		goto a
	}
	goto K
c9:
	if bY&255 == 0 {
		goto K
	}
	aoD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aoD
	aoE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aoE
	M7 = Fn3680(m, b+2240)
	a = m.M
	if M7 == 0 {
		goto K
	}
	goto aJ
da:
	aoR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoR
	aoS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aoS
	goto b
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	aN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aN
	i4 = *(*int32)(unsafe.Add(a, _consts[317]))
	u = i4 + l1
	tW = int64(*(*uint8)(unsafe.Add(a, uint32(u)+560)))
	aAW = *(*float64)(unsafe.Add(a, uint32(u)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aAW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1961]))) = tW
	ao6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1962]))) = ao6
	Fn3806(m, b+26592, b+12048, 91560, 1553984)
	a = m.M
	Nn = m.ExcPending
	if Nn != 0 {
		goto a
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1963]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1964]))) = tX
	Fn751(m, b+26592, b+12032)
	a = m.M
	No = m.ExcPending
	if No != 0 {
		goto a
	}
	ao7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ao7
	ao8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ao8
	Fn752(m, b+26592, l1)
	a = m.M
	Np = m.ExcPending
	if Np != 0 {
		goto a
	}
	ao9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ao9
	apa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = apa
	apb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1965]))) = apb
	apc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1966]))) = apc
	Fn755(m, b+22320, l1, b+12016)
	a = m.M
	Nq = m.ExcPending
	if Nq != 0 {
		goto a
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967])))
	if 1 < uint64(tZ+-1) {
		goto nv
	}
	Cg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1968])))
	Ch = float64(0)
	if base.F64_gt(Cg, Ch)|base.F64_lt(Cg, Ch) == 1 {
		goto bK
	}
bL:
	aqv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1969]))) = aqv
	aqw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1970]))) = aqw
	Fn3806(m, b+26592, b+11040, 180120, 1554920)
	a = m.M
	N6 = m.ExcPending
	if N6 != 0 {
		goto a
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1971]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1972]))) = uM
	Fn3806(m, b+26592, b+11024, 91560, 1554992)
	a = m.M
	N7 = m.ExcPending
	if N7 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a3
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uO
	if a3 != 0 {
		goto nw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 0
bM:
	aqH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1973]))) = aqH
	aqI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1974]))) = aqI
	Fn30(m, b+26592, b+10912)
	a = m.M
	Oc = m.ExcPending
	if Oc != 0 {
		goto a
	}
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1975]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1976]))) = uV
	Fn3806(m, b+26592, b+10896, 197072, 1555280)
	a = m.M
	Od = m.ExcPending
	if Od != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1977]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1978]))) = dv
	aqJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1979]))) = aqJ
	aqK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1980]))) = aqK
	aqL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1981]))) = aqL
	aqM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1982]))) = aqM
	Fn2464(m, b+26592, b+10880, b+10864, b+10848)
	a = m.M
	Oe = m.ExcPending
	if Oe != 0 {
		goto a
	}
	aqN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aqN
	aqO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aqO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aN
	uX = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uX
	aA1 = *(*float64)(unsafe.Add(a, uint32(u)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aA1
	aqP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1983]))) = aqP
	aqQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1984]))) = aqQ
	aqR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1985]))) = aqR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1986]))) = uX
	aqS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1987]))) = aqS
	aqT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1988]))) = aqT
	Fn2466(m, b+26592, b+10832, b+10816, b+10800)
	a = m.M
	Of = m.ExcPending
	if Of != 0 {
		goto a
	}
	Og = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Og == 0 {
		goto c4
	}
	aqU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1989]))) = aqU
	aqV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1990]))) = aqV
	aqW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1991]))) = aqW
	aqX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1992]))) = aqX
	Fn1559(m, b+26592, b+10784, 147208, b+10768, 1555352, 1)
	a = m.M
	Oh = m.ExcPending
	if Oh != 0 {
		goto a
	}
	aqY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aqY
	aqZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aqZ
	goto n
bK:
	apf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1993]))) = apf
	apg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1994]))) = apg
	Fn3806(m, b+26592, b+11984, 147208, 1554056)
	a = m.M
	Ns = m.ExcPending
	if Ns != 0 {
		goto a
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = t0
	*(*int64)(unsafe.Add(a, uint32(l4))) = t1
	aph = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1995]))) = aph
	api = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1996]))) = api
	Fn3806(m, b+26592, b+11968, 159616, 1554128)
	a = m.M
	Nt = m.ExcPending
	if Nt != 0 {
		goto a
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t3
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = t2
	*(*int64)(unsafe.Add(a, uint32(l6))) = t3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aN
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3648)))
	e7 = *(*float64)(unsafe.Add(a, uint32(u)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.I64_extend_i32_u(b2) & 255
	i5 = 1
	if uint32(i5) < uint32((b2+-1)&255) {
		goto nx
	}
	Ci = float64(0)
	b3 = base.F64_gt(e7, Ci) | base.F64_lt(e7, Ci) ^ 1
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	do = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(b3)
	t4 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+3728)))
	aAX = *(*float64)(unsafe.Add(a, uint32(u)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aAX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1997]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1998]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1999]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2000]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2001]))) = t4
	apl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2002]))) = apl
	Nv = Fn3804(m, b+11936, b+11920)
	a = m.M
	if Nv != 0 {
		goto i
	}
	apm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2003]))) = apm
	apn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2004]))) = apn
	Fn3806(m, b+26592, b+11904, 86328, 1554200)
	a = m.M
	Nw = m.ExcPending
	if Nw != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dr
	t5 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2005]))) = t5
	t6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2006]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2007]))) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2008]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2009]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2010]))) = dq
	Nx = Fn3804(m, b+11888, b+11872)
	a = m.M
	if Nx != 0 {
		goto ny
	}
	t7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2011]))) = t7
	apo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2012]))) = apo
	app = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2013]))) = app
	t8 = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2014]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2015]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2016]))) = t7
	Ny = Fn3804(m, b+11664, b+11648)
	a = m.M
	if Ny != 0 {
		goto nz
	}
	t9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2017]))) = t9
	apq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2018]))) = apq
	apr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2019]))) = apr
	ua = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2020]))) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2021]))) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2022]))) = t9
	Nz = Fn3804(m, b+11632, b+11616)
	a = m.M
	if Nz == 0 {
		goto i
	}
nz:
	aps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2023]))) = aps
	apt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2024]))) = apt
	Fn3806(m, b+26592, b+11600, 159616, 1554560)
	a = m.M
	NA = m.ExcPending
	if NA != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ub
	apu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = apu
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ds
	if 1 < uint64(ds+-1) {
		goto nA
	}
	Cj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Ck = float64(0)
	if base.F64_gt(Cj, Ck)|base.F64_lt(Cj, Ck) == 1 {
		goto bO
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aN
	ur = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ur
	aAZ = *(*float64)(unsafe.Add(a, uint32(u)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aAZ
	ap7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2025]))) = ap7
	ap8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2026]))) = ap8
	ap9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2027]))) = ap9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2028]))) = ur
	aqa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2029]))) = aqa
	aqb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2030]))) = aqb
	Fn2466(m, b+26592, b+11376, b+11360, b+11344)
	a = m.M
	NO = m.ExcPending
	if NO != 0 {
		goto a
	}
	aqc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2031]))) = aqc
	aqd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2032]))) = aqd
	Fn3806(m, b+26592, b+11328, 150840, 1554704)
	a = m.M
	NP = m.ExcPending
	if NP != 0 {
		goto a
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2033]))) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2034]))) = us
	aqe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2035]))) = aqe
	aqf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2036]))) = aqf
	a5 = float64(1)
	NQ = Fn3804(m, b+11312, b+11296)
	a = m.M
	if NQ != 0 {
		F = a5
		goto v
	}
	uu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2037]))) = uu
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2038]))) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2039]))) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2040]))) = uu
	aqg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2041]))) = aqg
	aqh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2042]))) = aqh
	NR = Fn3804(m, b+11280, b+11264)
	a = m.M
	if NR != 0 {
		goto nB
	}
	aqi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2043]))) = aqi
	aqj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2044]))) = aqj
	Fn3806(m, b+26592, b+11248, 124184, 1554776)
	a = m.M
	NS = m.ExcPending
	if NS != 0 {
		goto a
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ux
	uy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2045]))) = uy
	uz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2046]))) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2047]))) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2048]))) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2049]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2050]))) = uw
	NT = Fn3804(m, b+11232, b+11216)
	a = m.M
	if NT != 0 {
		F = a5
		goto v
	}
nB:
	aqk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2051]))) = aqk
	aql = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2052]))) = aql
	Fn3806(m, b+26592, b+11200, 150840, 1554848)
	a = m.M
	NU = m.ExcPending
	if NU != 0 {
		goto a
	}
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2053]))) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2054]))) = uA
	aqm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2055]))) = aqm
	aqn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2056]))) = aqn
	Fn25(m, b+26592, l1, b+11184, b+11168)
	a = m.M
	NV = m.ExcPending
	if NV != 0 {
		goto a
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if 1 < uint64(uC+-1) {
		goto nC
	}
	Cn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	Co = float64(0)
	if base.F64_gt(Cn, Co)|base.F64_lt(Cn, Co) != 1 {
		goto ai
	}
	F = a5
v:
	dt = 2
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = F
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uD
	Cp = float64(0)
	if base.F64_gt(F, Cp)|base.F64_lt(F, Cp) != 0 {
		goto n
	}
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[2057])))
	jd = 72
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jc<<1)+uint32(_consts[2058]))))
	b4 = jc * 12
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2059])))
	NX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2060])))
	if uint32(NX) <= uint32(aR) {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2059]))) = aR + je
	NY = *(*int32)(unsafe.Add(a, _consts[2061]))
	*(*uint8)(unsafe.Add(a, uint32(NY+int32(uint32(aR)>>4)))) = uint8(jd)
	I = aR
nE:
	aS = i4 + I
	du = 2
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = I + 16
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = jf
	aqq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2062]))) = aqq
	aqr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2063]))) = aqr
	Fn3768(m, I, jf, b+11136)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2064]))) = du
	uE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2065]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2066]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2067]))) = du
	y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2066])))
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2067])))
	uG = uF + -1
	if 3 < uint64(uG) {
		goto aj
	}
	switch base.I32_wrap_i64(uG) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto nF
	}
	uH = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(uH) {
		goto nG
	}
	uI = uH
nH:
	a2 = uI
bP:
	N2 = *(*int32)(unsafe.Add(a, _consts[317]))
	jj = N2 + I
	*(*int32)(unsafe.Add(a, uint32(jj))) = 2
	if a2 == 0 {
		goto nI
	}
	uK = a2
nJ:
	*(*int64)(unsafe.Add(a, uint32(jj+8)+16)) = uK
	*(*int32)(unsafe.Add(a, uint32(aS))) = 2
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2068]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2069]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2070]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2071]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2072]))) = base.F64_convert_i32_u(I)
	uL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2073]))) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2074]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2075]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2076]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2077]))) = z
	aqs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aqt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2078]))) = uL
	aqu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2072])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2079]))) = aqu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2080]))) = aqt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2081]))) = aqs
	Fn236(m, b+26592, l1, b+11104, b+11088, b+11072, b+11056)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	goto n
nv:
	if tZ == 0 {
		goto bL
	}
	apd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2082]))) = apd
	ape = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1968])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2083]))) = ape
	Nr = Fn3680(m, b+12000)
	a = m.M
	if Nr == 0 {
		goto bL
	}
	goto bK
nx:
	if b2&255 == 0 {
		b3 = i5
		goto bN
	}
	apj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2084]))) = apj
	apk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2085]))) = apk
	Nu = Fn3680(m, b+11952)
	a = m.M
	b3 = base.B2i32(Nu == 0)
	goto bN
nK:
	Fn3694(m, 42, 85048)
	a = m.M
	N5 = m.ExcPending
	if N5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
nL:
	Fn3694(m, 42, 85048)
	a = m.M
	N4 = m.ExcPending
	if N4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	apP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2086]))) = apP
	apQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2087]))) = apQ
	apR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2088]))) = apR
	apS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2089]))) = apS
	apT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2090]))) = apT
	apU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2091]))) = apU
	Fn485(m, b+24384, l1, b+11568, b+11552, b+11536)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto a
	}
	uk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2092]))) = uk
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2093]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2094]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2095]))) = uk
	apV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2096]))) = apV
	apW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2097]))) = apW
	i9 = Fn3804(m, b+11520, b+11504)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if i9 != 0 {
		goto nM
	}
	Cm = float64(1)
nN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Cm
	if i9 != 0 {
		goto nO
	}
	NJ = 0
	NK = *(*int32)(unsafe.Add(a, _consts[2098]))
	ja = Fn3674(m, NJ, 6)
	a = m.M
	NL = *(*int32)(unsafe.Add(a, _consts[317]))
	jb = ja + NL
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jb))) = NK + 462
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(ja)
	um = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = um
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2099]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2100]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2101]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2102]))) = w
	un = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2103]))) = un
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2104]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2105]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2106]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2107]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2108]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2109]))) = w
	apX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2110]))) = apX
	apY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2111]))) = apY
	apZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2112]))) = apZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2113]))) = un
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2114]))) = w
	Fn885(m, b+26592, b+11488, l1, b+11472, b+11456, b+11440, b+11424)
	a = m.M
	NM = m.ExcPending
	if NM != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uo
	ap0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap0
	if base.I32_wrap_i64(uo) == 0 {
		goto nK
	}
	ap1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2115]))) = ap1
	ap2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2116]))) = ap2
	ap3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2117]))) = ap3
	ap4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2118]))) = ap4
	Fn1559(m, b+26592, b+11408, 150048, b+11392, 1554632, 1)
	a = m.M
	NN = m.ExcPending
	if NN != 0 {
		goto a
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = up
nO:
	ap5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ap5
	ap6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ap6
	goto i
nA:
	if ds == 0 {
		goto i
	}
	apN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2119]))) = apN
	apO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2120]))) = apO
	NH = Fn3680(m, b+11584)
	a = m.M
	if NH == 0 {
		goto i
	}
	goto bO
ny:
	apv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = apv
	apw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = apw
	aAY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_eq(aAY, float64(0)) != 0 {
		goto i
	}
	apx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2121]))) = apx
	apy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2122]))) = apy
	apz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2123]))) = apz
	apA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2124]))) = apA
	apB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2125]))) = apB
	apC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2126]))) = apC
	Fn485(m, b+24384, l1, b+11856, b+11840, b+11824)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	ud = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2127]))) = ud
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2128]))) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2129]))) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2130]))) = ud
	apD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2131]))) = apD
	apE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2132]))) = apE
	i6 = Fn3804(m, b+11808, b+11792)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	if i6 != 0 {
		goto nP
	}
	Cl = float64(1)
nQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Cl
	if i6 != 0 {
		goto i
	}
	NC = 0
	ND = *(*int32)(unsafe.Add(a, _consts[2098]))
	i7 = Fn3674(m, NC, 6)
	a = m.M
	NE = *(*int32)(unsafe.Add(a, _consts[317]))
	i8 = i7 + NE
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i8))) = ND + 462
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(i7)
	uf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uf
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2133]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2134]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2135]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2136]))) = v
	ug = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2137]))) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2138]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2139]))) = uf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2140]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2141]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2142]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2143]))) = v
	apF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2144]))) = apF
	apG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2145]))) = apG
	apH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2146]))) = apH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2147]))) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2148]))) = v
	Fn885(m, b+26592, b+11776, l1, b+11760, b+11744, b+11728, b+11712)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uh
	apI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = apI
	if base.I32_wrap_i64(uh) == 0 {
		goto nL
	}
	apJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2149]))) = apJ
	apK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2150]))) = apK
	apL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2151]))) = apL
	apM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2152]))) = apM
	Fn1559(m, b+26592, b+11696, 150048, b+11680, 1554488, 1)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto a
	}
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ui
	goto i
nP:
	Cl = float64(0)
	goto nQ
nM:
	Cm = float64(0)
	goto nN
ai:
	F = float64(0)
	goto v
nC:
	if uC == 0 {
		goto ai
	}
	aqo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2153]))) = aqo
	aqp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2154]))) = aqp
	NW = Fn3680(m, b+11152)
	a = m.M
	if NW != 0 {
		F = a5
		goto v
	}
	goto ai
nD:
	NZ = Fn3696(m, je, jd)
	a = m.M
	I = NZ
	goto nE
aj:
	a2 = uF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto bP
nF:
	if base.F64_ge(y, float64(0)) == 0 {
		goto nR
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto aj
	}
nR:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	ji = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
nS:
	a2 = base.I64_extend_i32_u(ji) | -2212217395085312
	goto bP
nG:
	uI = 9221120237041090560
	goto nH
bQ:
	N0 = 0
	jg = Fn3674(m, N0, 4)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, _consts[317]))
	b5 = jg + N1
	uJ = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = uJ
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.F64_lt(y, float64(0))
	if uint64(uJ) < 4294967296 {
		goto nT
	}
	jh = 2
nU:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = jh
	ji = jg
	goto nS
nT:
	jh = 1
	goto nU
nI:
	uK = -2243003720663040
	goto nJ
nw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	aA0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	jk = base.B2i32(a3 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aA0) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(jk)
	if jk != 1 {
		goto bM
	}
	aqx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2155]))) = aqx
	aqy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2156]))) = aqy
	Fn3806(m, b+26592, b+11008, 86328, 1555064)
	a = m.M
	N8 = m.ExcPending
	if N8 != 0 {
		goto a
	}
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uP
	aqz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2157]))) = aqz
	aqA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2158]))) = aqA
	Fn3806(m, b+26592, b+10992, 180120, 1555136)
	a = m.M
	N9 = m.ExcPending
	if N9 != 0 {
		goto a
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2159]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2160]))) = uR
	Fn3806(m, b+26592, b+10976, 103168, 1555208)
	a = m.M
	Oa = m.ExcPending
	if Oa != 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uU
	aqB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2161]))) = aqB
	aqC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2162]))) = aqC
	aqD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2163]))) = aqD
	aqE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2164]))) = aqE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2165]))) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2166]))) = uT
	Fn234(m, b+26592, l1, b+10960, b+10944, b+10928)
	a = m.M
	Ob = m.ExcPending
	if Ob != 0 {
		goto a
	}
	aqF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aqF
	aqG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aqG
	goto bM
c5:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aD:
	ara = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2167]))) = ara
	arb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2168]))) = arb
	Fn24(m, b+26592, l1, b+16336)
	a = m.M
	Oo = m.ExcPending
	if Oo != 0 {
		goto a
	}
	goto m
cP:
	if u0 == 0 {
		goto aE
	}
	aq8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2169]))) = aq8
	aq9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2170]))) = aq9
	On = Fn3680(m, b+16352)
	a = m.M
	if On == 0 {
		goto aE
	}
	goto aD
w:
	awS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2171]))) = awS
	awT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2172]))) = awT
	Fn3806(m, b+26592, b+12896, 120352, 1553408)
	a = m.M
	QT = m.ExcPending
	if QT != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d5
	awU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = awU
	if 1 < uint64(d5+-1) {
		goto nV
	}
	CI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	CJ = float64(0)
	G = base.F64_convert_i32_s(base.F64_gt(CI, CJ) | base.F64_lt(CI, CJ))
	goto s
nW:
	Fn3694(m, 42, 85048)
	a = m.M
	QS = m.ExcPending
	if QS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	PN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	switch PN + -11 {
	case 0:
		goto nX
	case 1:
		goto nY
	default:
	}
	auW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2173]))) = auW
	auX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2174]))) = auX
	Fn3806(m, b+26592, b+15312, 90144, 1551032)
	a = m.M
	PQ = m.ExcPending
	if PQ != 0 {
		goto a
	}
	auY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = auY
	auZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = auZ
bR:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d0
	au0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = au0
	if 1 < uint64(d0+-1) {
		goto nZ
	}
	CG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	CH = float64(0)
	if base.F64_gt(CG, CH)|base.F64_lt(CG, CH) == 1 {
		goto bS
	}
al:
	avl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = avl
	avm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = avm
	goto g
bT:
	at9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2175]))) = at9
	aua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2176]))) = aua
	PB = Fn3786(m, b+14432, 215600, 27)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if PB != 0 {
		goto n0
	}
	a6 = float64(1)
n1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a6
	CB = float64(0)
	if base.F64_gt(a6, CB)|base.F64_lt(a6, CB) != 0 {
		goto n2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	wf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wf
	aBg = *(*float64)(unsafe.Add(a, uint32(d)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aBg
	if wf != 6 {
		goto n3
	}
	aub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2177]))) = aub
	auc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2178]))) = auc
	Fn1927(m, b+22736, b+14336)
	a = m.M
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2179])))
	if 1 < uint64(wg+-1) {
		goto n4
	}
	CC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2180])))
	CD = float64(0)
	if base.F64_gt(CC, CD)|base.F64_lt(CC, CD) == 1 {
		goto bU
	}
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	wr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1581]))))
	aBj = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1585])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aBj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2181]))) = ws
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2182]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2183]))) = wr
	aup = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2184]))) = aup
	auq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2185]))) = auq
	aur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2186]))) = aur
	Fn2464(m, b+26592, b+14224, b+14208, b+14192)
	a = m.M
	PH = m.ExcPending
	if PH != 0 {
		goto a
	}
	aus = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aus
	aut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aut
n5:
	auu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = auu
	auv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = auv
n6:
	auw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = auw
	aux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aux
n2:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dV
	auy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = auy
	if 1 < uint64(dV+-1) {
		goto n7
	}
	CE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	CF = float64(0)
	if base.F64_gt(CE, CF)|base.F64_lt(CE, CF) != 1 {
		goto am
	}
bW:
	auM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = auM
	auN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = auN
	goto g
an:
	at3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2187]))) = at3
	at4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2188]))) = at4
	at5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2189]))) = at5
	at6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2190]))) = at6
	Fn2475(m, b+26592, b+14464, b+14448)
	a = m.M
	PA = m.ExcPending
	if PA != 0 {
		goto a
	}
	at7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = at7
	at8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = at8
	goto bT
n8:
	Fn3694(m, 42, 85048)
	a = m.M
	Pz = m.ExcPending
	if Pz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n9:
	Fn3694(m, 42, 85048)
	a = m.M
	Py = m.ExcPending
	if Py != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2191]))) = wd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2192]))) = wc
	Fn3806(m, b+26592, b+16176, 214688, 1549808)
	a = m.M
	Pw = m.ExcPending
	if Pw != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dU
	we = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1667]))))
	aBf = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1656])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aBf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = we
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2193]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2194]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2195]))) = we
	atW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2196]))) = atW
	atX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2197]))) = atX
	atY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2198]))) = atY
	atZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2199]))) = atZ
	at0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2200]))) = at0
	Fn2469(m, b+26592, b+16160, b+16144, b+16128, b+16112)
	a = m.M
	Px = m.ExcPending
	if Px != 0 {
		goto a
	}
	at1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = at1
	at2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = at2
	goto g
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aT|128 != 195 {
		goto k
	}
	aA7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	C = B + base.I32_trunc_sat_f64_u(aA7)
	Oz = *(*int32)(unsafe.Add(a, uint32(C)))
	switch Oz + -3 {
	case 0:
		goto oa
	case 1:
		goto ob
	default:
	case 3:
		goto oc
	}
k:
	asX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2201]))) = asX
	asY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2202]))) = asY
	Fn3806(m, b+26592, b+14976, 121160, 1551248)
	a = m.M
	Pf = m.ExcPending
	if Pf != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vT
	asZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = asZ
	as0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = as0
	as1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = as1
	if vT&4294967167 != 67 {
		goto od
	}
	as2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2203]))) = as2
	as3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2204]))) = as3
	Fn3806(m, b+26592, b+14896, 91008, 1551320)
	a = m.M
	Pg = m.ExcPending
	if Pg != 0 {
		goto a
	}
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vU
	as4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2205]))) = as4
	as5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2206]))) = as5
	Fn3806(m, b+26592, b+14880, 121160, 1551392)
	a = m.M
	Ph = m.ExcPending
	if Ph != 0 {
		goto a
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vW
	Fn1511(m, b+26592, 2)
	a = m.M
	as6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as6
	as7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = as7
	aBd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	aV = B + base.I32_trunc_sat_f64_u(aBd)
	aBe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(aV)+24)) = aBe
	as8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(aV)+16)) = uint8(as8)
	Pi = 1
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(Pi)
	jp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2207])))
	if jp != 0 {
		goto oe
	}
	Pj = Fn3774(m, 215464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2208]))) = base.F64_convert_i32_u(Pj)
	vY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2209]))) = vY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2210]))) = vY
	as9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2211]))) = as9
	ata = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2212]))) = ata
	atb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2213]))) = atb
	Fn2020(m, b+26592, b+14864, 1083464, b+14848)
	a = m.M
	Pk = m.ExcPending
	if Pk != 0 {
		goto a
	}
of:
	atc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2214]))) = atc
	atd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2215]))) = atd
	ate = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2216]))) = ate
	atf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2217]))) = atf
	atg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2218]))) = atg
	ath = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2219]))) = ath
	ati = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2220]))) = ati
	atj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2221]))) = atj
	Fn2469(m, b+26592, b+14832, b+14816, b+14800, b+14784)
	a = m.M
	Pl = m.ExcPending
	if Pl != 0 {
		goto a
	}
	atk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = atk
	atl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = atl
og:
	atu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = atu
	atv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = atv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2222]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2223]))) = -4616189618054758400
	vZ = 4684445100883836928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2224]))) = vZ
	v0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2225]))) = v0
	atw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2226]))) = atw
	atx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2227]))) = atx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2228]))) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2229]))) = v0
	Fn2472(m, b+22816, b+14768, b+14752)
	a = m.M
	Po = m.ExcPending
	if Po != 0 {
		goto a
	}
	aty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2230]))) = aty
	atz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2231]))) = atz
	atA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2233]))) = atA
	atB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2235]))) = atB
	jq = Fn3804(m, b+14736, b+14720)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_s(jq)
	if jq == 0 {
		goto g
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2236]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2237]))) = v1
	Fn2480(m, b+22784, b+14704)
	a = m.M
	Pp = m.ExcPending
	if Pp != 0 {
		goto a
	}
	atC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2238]))) = atC
	atD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2239]))) = atD
	atE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2241]))) = atE
	atF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2243]))) = atF
	jr = Fn3804(m, b+14688, b+14672)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if jr != 0 {
		goto oh
	}
	Cy = float64(1)
oi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Cy
	if jr != 0 {
		goto oj
	}
	atG = *(*int64)(unsafe.Add(a, _consts[2244]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2245]))) = atG
	atH = *(*int64)(unsafe.Add(a, _consts[2246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2247]))) = atH
	Fn3806(m, b+26592, b+14656, 84560, 1551536)
	a = m.M
	Pq = m.ExcPending
	if Pq != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2248]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2249]))) = dP
	Fn3806(m, b+26592, b+14640, 84576, 1551608)
	a = m.M
	Pr = m.ExcPending
	if Pr != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dR
	v3 = 4686644124139388928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2250]))) = v3
	v4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2251]))) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2252]))) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2253]))) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2254]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2255]))) = dR
	atI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2256]))) = atI
	atJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2257]))) = atJ
	atK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2258]))) = atK
	atL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2259]))) = atL
	Fn2469(m, b+26592, b+14624, b+14608, b+14592, b+14576)
	a = m.M
	Ps = m.ExcPending
	if Ps != 0 {
		goto a
	}
	atM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = atM
	atN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = atN
oj:
	v5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = v5
	v6 = 4679905767128563712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2260]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2261]))) = v5
	Fn1927(m, b+22752, b+14560)
	a = m.M
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2262])))
	if 1 < uint64(v7+-1) {
		goto ok
	}
	Cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2263])))
	CA = float64(0)
	if base.F64_gt(Cz, CA)|base.F64_lt(Cz, CA) == 1 {
		goto bX
	}
	goto an
oc:
	if aT != 195 {
		goto ol
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	jn = OK
om:
	if jn != 115 {
		goto k
	}
	vn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2264]))) = vn
	arS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2265]))) = arS
	arT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2266]))) = arT
	vo = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2267]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2268]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2269]))) = vn
	OM = Fn3787(m, b+15984, b+15968)
	a = m.M
	if OM != 0 {
		goto on
	}
	vp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2270]))) = vp
	arU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2271]))) = arU
	arV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2272]))) = arV
	vq = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2273]))) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2274]))) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2275]))) = vp
	ON = Fn3787(m, b+15648, b+15632)
	a = m.M
	if ON == 0 {
		goto k
	}
	arW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2276]))) = arW
	arX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2277]))) = arX
	Fn3806(m, b+26592, b+15616, 121160, 1550600)
	a = m.M
	OO = m.ExcPending
	if OO != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vr
	arY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = arY
	arZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = arZ
	ar0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar0
	if vr&4294967167 != 67 {
		goto oo
	}
	ar1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2278]))) = ar1
	ar2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2279]))) = ar2
	Fn3806(m, b+26592, b+15536, 91008, 1550672)
	a = m.M
	OP = m.ExcPending
	if OP != 0 {
		goto a
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vs
	ar3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2280]))) = ar3
	ar4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2281]))) = ar4
	Fn3806(m, b+26592, b+15520, 121160, 1550744)
	a = m.M
	OQ = m.ExcPending
	if OQ != 0 {
		goto a
	}
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vu
	Fn1511(m, b+24320, 2)
	a = m.M
	aBa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	aU = B + base.I32_trunc_sat_f64_u(aBa)
	aBb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(aU)+24)) = aBb
	ar5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+16)) = uint8(ar5)
	OR = 1
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(OR)
	jo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2282])))
	if jo != 0 {
		goto op
	}
	OS = Fn3774(m, 215440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2283]))) = base.F64_convert_i32_u(OS)
	vw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2284]))) = vw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2285]))) = vw
	ar6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2286]))) = ar6
	ar7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2287]))) = ar7
	ar8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2288]))) = ar8
	Fn2020(m, b+26592, b+15504, 1083392, b+15488)
	a = m.M
	OT = m.ExcPending
	if OT != 0 {
		goto a
	}
oq:
	vL = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2289]))) = vL
	vM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2290]))) = vM
	asA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2291]))) = asA
	asB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2292]))) = asB
	asC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2293]))) = asC
	asD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2294]))) = asD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2295]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2296]))) = vM
	asE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2297]))) = asE
	asF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2298]))) = asF
	Fn2469(m, b+26592, b+15472, b+15456, b+15440, b+15424)
	a = m.M
	O8 = m.ExcPending
	if O8 != 0 {
		goto a
	}
	asG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = asG
	asH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = asH
or:
	asO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = asO
	asP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = asP
	asQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2299]))) = asQ
	asR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2300]))) = asR
	Fn3806(m, b+26592, b+15408, 121432, 1550888)
	a = m.M
	Pb = m.ExcPending
	if Pb != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dM
	asS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = asS
	if 1 < uint64(dM+-1) {
		goto os
	}
	Cw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Cx = float64(0)
	if base.F64_gt(Cw, Cx)|base.F64_lt(Cw, Cx) == 1 {
		goto bY
	}
	goto ak
ob:
	if aT != 195 {
		goto ot
	}
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	jm = OF
ou:
	if jm != 109 {
		goto k
	}
	vi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2301]))) = vi
	arJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2302]))) = arJ
	arK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2303]))) = arK
	vj = 4686617460982415360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2304]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2305]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2306]))) = vi
	OH = Fn3787(m, b+15200, b+15184)
	a = m.M
	if OH == 0 {
		goto k
	}
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2307]))) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2308]))) = vk
	Fn3806(m, b+26592, b+15168, 214688, 1550024)
	a = m.M
	OI = m.ExcPending
	if OI != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dC
	vm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[346]))))
	aA9 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aA9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2309]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2310]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2311]))) = vm
	arL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2312]))) = arL
	arM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2313]))) = arM
	arN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2314]))) = arN
	arO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2315]))) = arO
	arP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2316]))) = arP
	Fn2469(m, b+26592, b+15152, b+15136, b+15120, b+15104)
	a = m.M
	OJ = m.ExcPending
	if OJ != 0 {
		goto a
	}
	arQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = arQ
	arR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = arR
	goto g
oa:
	if aT != 195 {
		goto ov
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	jl = OA
ow:
	if jl != 115 {
		goto k
	}
	vd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2317]))) = vd
	arA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2318]))) = arA
	arB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2319]))) = arB
	ve = 4684992382796562432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2320]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2321]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2322]))) = vd
	OC = Fn3787(m, b+15088, b+15072)
	a = m.M
	if OC == 0 {
		goto k
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2323]))) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2324]))) = vf
	Fn3806(m, b+26592, b+15056, 214688, 1549952)
	a = m.M
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dA
	vh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1667]))))
	aA8 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1656])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aA8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2325]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2326]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2327]))) = vh
	arC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2328]))) = arC
	arD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2329]))) = arD
	arE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2330]))) = arE
	arF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2331]))) = arF
	arG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2332]))) = arG
	Fn2469(m, b+26592, b+15040, b+15024, b+15008, b+14992)
	a = m.M
	OE = m.ExcPending
	if OE != 0 {
		goto a
	}
	arH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = arH
	arI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = arI
	goto g
ov:
	OB = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	jl = OB
	goto ow
ot:
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	jm = OG
	goto ou
ol:
	OL = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	jn = OL
	goto om
oo:
	asI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2333]))) = asI
	asJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2334]))) = asJ
	Fn3806(m, b+26592, b+15600, 91008, 1550816)
	a = m.M
	O9 = m.ExcPending
	if O9 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dK
	vN = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2335]))) = vN
	vO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2336]))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2337]))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2338]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2339]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2340]))) = dK
	asK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2341]))) = asK
	asL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2342]))) = asL
	Fn2464(m, b+26592, b+15584, b+15568, b+15552)
	a = m.M
	Pa = m.ExcPending
	if Pa != 0 {
		goto a
	}
	asM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = asM
	asN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = asN
	goto or
op:
	*(*uint16)(unsafe.Add(a, uint32(aU)+6)) = uint16(jo)
	goto oq
on:
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2343]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2344]))) = vx
	Fn3806(m, b+26592, b+15952, 91008, 1550096)
	a = m.M
	OU = m.ExcPending
	if OU != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dD
	vz = 4684025637197840384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2345]))) = vz
	vA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2346]))) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2347]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2348]))) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2349]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2350]))) = dD
	ar9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2351]))) = ar9
	asa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2352]))) = asa
	Fn2464(m, b+26592, b+15936, b+15920, b+15904)
	a = m.M
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	asb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = asb
	asc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = asc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1584]))))
	aBc = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1586])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aBc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.I64_extend_i32_u(b8) & 255
	if 1 < uint32((b8+-1)&255) {
		goto ox
	}
	Cs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	Ct = float64(0)
	if base.F64_gt(Cs, Ct)|base.F64_lt(Cs, Ct) != 1 {
		goto ao
	}
bZ:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dF
	asj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = asj
	if 1 < uint64(dF+-1) {
		goto oy
	}
	Cu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	Cv = float64(0)
	if base.F64_gt(Cu, Cv)|base.F64_lt(Cu, Cv) != 1 {
		goto ap
	}
b0:
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if O3 == 0 {
		goto n9
	}
	vD = 4686641650238226432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2353]))) = vD
	vE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2354]))) = vE
	asq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2355]))) = asq
	asr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2356]))) = asr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2357]))) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2358]))) = vE
	Fn1559(m, b+26592, b+15760, 121128, b+15744, 1550384, 1)
	a = m.M
	O4 = m.ExcPending
	if O4 != 0 {
		goto a
	}
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2359]))) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2360]))) = vG
	Fn3806(m, b+26592, b+15728, 149192, 1550456)
	a = m.M
	O5 = m.ExcPending
	if O5 != 0 {
		goto a
	}
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vH
	ass = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2361]))) = ass
	ast = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2362]))) = ast
	Fn3806(m, b+26592, b+15712, 150808, 1550528)
	a = m.M
	O6 = m.ExcPending
	if O6 != 0 {
		goto a
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vK
	asu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2363]))) = asu
	asv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2364]))) = asv
	asw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2365]))) = asw
	asx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2366]))) = asx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2367]))) = vK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2368]))) = vJ
	Fn2464(m, b+26592, b+15696, b+15680, b+15664)
	a = m.M
	O7 = m.ExcPending
	if O7 != 0 {
		goto a
	}
	asy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = asy
	asz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = asz
	goto g
ao:
	asf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2369]))) = asf
	asg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2370]))) = asg
	Fn1222(m, b+26592, b+15872)
	a = m.M
	OX = m.ExcPending
	if OX != 0 {
		goto a
	}
	ash = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ash
	asi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = asi
	goto bZ
ox:
	if b8&255 == 0 {
		goto ao
	}
	asd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2371]))) = asd
	ase = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2372]))) = ase
	OW = Fn3680(m, b+15888)
	a = m.M
	if OW != 0 {
		goto bZ
	}
	goto ao
ap:
	asm = *(*int64)(unsafe.Add(a, _consts[2244]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2373]))) = asm
	asn = *(*int64)(unsafe.Add(a, _consts[2246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2374]))) = asn
	Fn3806(m, b+26592, b+15840, 84560, 1550240)
	a = m.M
	OZ = m.ExcPending
	if OZ != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2375]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2376]))) = dG
	Fn3806(m, b+26592, b+15824, 84576, 1550312)
	a = m.M
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dJ
	vB = 4686633129023111168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2377]))) = vB
	vC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2378]))) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2379]))) = vB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2380]))) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2381]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2382]))) = dI
	aso = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2383]))) = aso
	asp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2384]))) = asp
	Fn2464(m, b+26592, b+15808, b+15792, b+15776)
	a = m.M
	O1 = m.ExcPending
	if O1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = f
	O2 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1584]))) = uint8(O2)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[1586]))) = 4607182418800017408
	goto b0
oy:
	if dF == 0 {
		goto ap
	}
	ask = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2385]))) = ask
	asl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2386]))) = asl
	OY = Fn3680(m, b+15856)
	a = m.M
	if OY != 0 {
		goto b0
	}
	goto ap
bY:
	Pd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if Pd == 0 {
		goto n8
	}
	vP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2387]))) = vP
	vQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2388]))) = vQ
	asV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2389]))) = asV
	asW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2390]))) = asW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2391]))) = vP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2392]))) = vQ
	Fn1559(m, b+26592, b+15376, 121432, b+15360, 1550960, 1)
	a = m.M
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vR
	goto g
os:
	if dM == 0 {
		goto ak
	}
	asT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2393]))) = asT
	asU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2394]))) = asU
	Pc = Fn3680(m, b+15392)
	a = m.M
	if Pc == 0 {
		goto ak
	}
	goto bY
od:
	atm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2395]))) = atm
	atn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2396]))) = atn
	Fn3806(m, b+26592, b+14960, 91008, 1551464)
	a = m.M
	Pm = m.ExcPending
	if Pm != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2397]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2398]))) = dN
	ato = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2399]))) = ato
	atp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2400]))) = atp
	atq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2401]))) = atq
	atr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2402]))) = atr
	Fn2464(m, b+26592, b+14944, b+14928, b+14912)
	a = m.M
	Pn = m.ExcPending
	if Pn != 0 {
		goto a
	}
	ats = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ats
	att = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = att
	goto og
oe:
	*(*uint16)(unsafe.Add(a, uint32(aV)+6)) = uint16(jp)
	goto of
oh:
	Cy = float64(0)
	goto oi
bX:
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2403]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2404]))) = v8
	Fn3806(m, b+24304, b+14528, 84024, 1551680)
	a = m.M
	Pu = m.ExcPending
	if Pu != 0 {
		goto a
	}
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2405]))) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2406]))) = wa
	atQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2407]))) = atQ
	atR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2408]))) = atR
	atS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2409]))) = atS
	atT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2410]))) = atT
	Fn2464(m, b+26592, b+14512, b+14496, b+14480)
	a = m.M
	Pv = m.ExcPending
	if Pv != 0 {
		goto a
	}
	atU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = atU
	atV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = atV
	goto bT
ok:
	if v7 == 0 {
		goto an
	}
	atO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2411]))) = atO
	atP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2412]))) = atP
	Pt = Fn3680(m, b+14544)
	a = m.M
	if Pt == 0 {
		goto an
	}
	goto bX
n0:
	a6 = float64(0)
	goto n1
n3:
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = wn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2413]))) = wn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2414]))) = wm
	Fn3806(m, b+24192, b+14416, 84024, 1696904)
	a = m.M
	PF = m.ExcPending
	if PF != 0 {
		goto a
	}
	aBi = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1585])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aBi
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = wp
	wq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1581]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2415]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2416]))) = wo
	auk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2417]))) = auk
	aul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2418]))) = aul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2419]))) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = wq
	aum = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2420]))) = aum
	aun = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2421]))) = aun
	auo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2422]))) = auo
	Fn2469(m, b+24272, b+14400, b+14384, b+14368, b+14352)
	a = m.M
	PG = m.ExcPending
	if PG != 0 {
		goto a
	}
	goto n6
bU:
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2423]))) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2424]))) = wh
	Fn3806(m, b+24224, b+14304, 84024, 1551752)
	a = m.M
	PD = m.ExcPending
	if PD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	aBh = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1585])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aBh
	wl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1581]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2425]))) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2426]))) = wj
	auf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2427]))) = auf
	aug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2428]))) = aug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2429]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = wl
	auh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2430]))) = auh
	aui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2431]))) = aui
	auj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2432]))) = auj
	Fn2469(m, b+24256, b+14288, b+14272, b+14256, b+14240)
	a = m.M
	PE = m.ExcPending
	if PE != 0 {
		goto a
	}
	goto n5
n4:
	if wg == 0 {
		goto bV
	}
	aud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2433]))) = aud
	aue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2434]))) = aue
	PC = Fn3680(m, b+14320)
	a = m.M
	if PC == 0 {
		goto bV
	}
	goto bU
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	wu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1581]))))
	aBk = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1585])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aBk
	wv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2435]))) = wv
	ww = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2436]))) = ww
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2437]))) = wu
	auB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2438]))) = auB
	auC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2439]))) = auC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2440]))) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2441]))) = ww
	auD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2442]))) = auD
	Fn2466(m, b+26592, b+14160, b+14144, b+14128)
	a = m.M
	PJ = m.ExcPending
	if PJ != 0 {
		goto a
	}
	auE = *(*int64)(unsafe.Add(a, _consts[2244]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2443]))) = auE
	auF = *(*int64)(unsafe.Add(a, _consts[2246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2444]))) = auF
	Fn3806(m, b+26592, b+14112, 84560, 1551824)
	a = m.M
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2445]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2446]))) = dW
	Fn3806(m, b+26592, b+14096, 84576, 1551896)
	a = m.M
	PL = m.ExcPending
	if PL != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dY
	wx = 4686649071941713920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2447]))) = wx
	wy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2448]))) = wy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2449]))) = wy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2450]))) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2451]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2452]))) = dY
	auG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2453]))) = auG
	auH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2454]))) = auH
	auI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2455]))) = auI
	auJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2456]))) = auJ
	Fn2469(m, b+26592, b+14080, b+14064, b+14048, b+14032)
	a = m.M
	PM = m.ExcPending
	if PM != 0 {
		goto a
	}
	auK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = auK
	auL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = auL
	goto bW
n7:
	if dV == 0 {
		goto am
	}
	auz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2457]))) = auz
	auA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2458]))) = auA
	PI = Fn3680(m, b+14176)
	a = m.M
	if PI != 0 {
		goto bW
	}
	goto am
nX:
	auS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2459]))) = auS
	auT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2460]))) = auT
	Fn2205(m, b+26592, b+15344)
	a = m.M
	PP = m.ExcPending
	if PP != 0 {
		goto a
	}
	auU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = auU
	auV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = auV
	goto bR
nY:
	auO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2461]))) = auO
	auP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2462]))) = auP
	Fn2129(m, b+26592, b+15328)
	a = m.M
	PO = m.ExcPending
	if PO != 0 {
		goto a
	}
	auQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = auQ
	auR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = auR
	goto bR
bS:
	au3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = au3
	au4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = au4
	PS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	switch PS + -11 {
	case 0:
		goto oz
	case 1:
		goto oA
	default:
	}
	avd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2463]))) = avd
	ave = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2464]))) = ave
	Fn3806(m, b+26592, b+15248, 90144, 1551104)
	a = m.M
	PV = m.ExcPending
	if PV != 0 {
		goto a
	}
	avf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = avf
	avg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = avg
b1:
	PW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if PW == 0 {
		goto nW
	}
	avh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2465]))) = avh
	avi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2466]))) = avi
	avj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2467]))) = avj
	avk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2468]))) = avk
	Fn1559(m, b+26592, b+15232, 90144, b+15216, 1551176, 1)
	a = m.M
	PX = m.ExcPending
	if PX != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wz
	goto al
nZ:
	if d0 == 0 {
		goto al
	}
	au1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2469]))) = au1
	au2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2470]))) = au2
	PR = Fn3680(m, b+15296)
	a = m.M
	if PR == 0 {
		goto al
	}
	goto bS
oz:
	au9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2471]))) = au9
	ava = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2472]))) = ava
	Fn2205(m, b+26592, b+15280)
	a = m.M
	PU = m.ExcPending
	if PU != 0 {
		goto a
	}
	avb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = avb
	avc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = avc
	goto b1
oA:
	au5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2473]))) = au5
	au6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2474]))) = au6
	Fn2129(m, b+26592, b+15264)
	a = m.M
	PT = m.ExcPending
	if PT != 0 {
		goto a
	}
	au7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au7
	au8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = au8
	goto b1
cZ:
	Fn3694(m, 42, 85048)
	a = m.M
	QR = m.ExcPending
	if QR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn3694(m, 42, 85048)
	a = m.M
	QQ = m.ExcPending
	if QQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	avJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2475]))) = avJ
	avK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2476]))) = avK
	Fn3806(m, b+26592, b+13696, 86328, 1552328)
	a = m.M
	P9 = m.ExcPending
	if P9 != 0 {
		goto a
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wU
	wV = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2477]))) = wV
	wW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2478]))) = wW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2479]))) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2480]))) = wW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2481]))) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2482]))) = wT
	Qa = Fn3804(m, b+13680, b+13664)
	a = m.M
	if Qa != 0 {
		goto F
	}
	avL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2483]))) = avL
	avM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2484]))) = avM
	Fn3806(m, b+26592, b+13648, 86328, 1552400)
	a = m.M
	Qb = m.ExcPending
	if Qb != 0 {
		goto a
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wY
	wZ = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2485]))) = wZ
	w0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2486]))) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2487]))) = wZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2488]))) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2489]))) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2490]))) = wX
	Qc = Fn3804(m, b+13632, b+13616)
	a = m.M
	if Qc != 0 {
		goto F
	}
	avN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2491]))) = avN
	avO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2492]))) = avO
	Fn3806(m, b+26592, b+13600, 146088, 1552472)
	a = m.M
	Qd = m.ExcPending
	if Qd != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w2
	w3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2493]))) = w3
	w4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2494]))) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2495]))) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2496]))) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2497]))) = w2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2498]))) = w1
	Qe = Fn3804(m, b+13584, b+13568)
	a = m.M
	if Qe != 0 {
		goto F
	}
	avP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2499]))) = avP
	avQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2500]))) = avQ
	Fn3806(m, b+26592, b+13232, 146088, 1552544)
	a = m.M
	Qf = m.ExcPending
	if Qf != 0 {
		goto a
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w5
	avR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = avR
	if base.I32_wrap_i64(w5) == 0 {
		goto oB
	}
	avS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2501]))) = avS
	avT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2502]))) = avT
	avU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2503]))) = avU
	avV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2504]))) = avV
	Fn1559(m, b+26592, b+13216, 5712, b+13200, 1552616, 1)
	a = m.M
	Qg = m.ExcPending
	if Qg != 0 {
		goto a
	}
	avW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = avW
	avX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = avX
	avY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2505]))) = avY
	avZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2506]))) = avZ
	Fn3806(m, b+26592, b+13184, 146088, 1552688)
	a = m.M
	Qh = m.ExcPending
	if Qh != 0 {
		goto a
	}
	av0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = av0
	av1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = av1
	b9 = b + 24448
	goto cY
oB:
	Fn3694(m, 42, 85048)
	a = m.M
	Qi = m.ExcPending
	if Qi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
oC:
	xy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2507]))) = xy
	awQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2508]))) = awQ
	awR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2509]))) = awR
	xz = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2510]))) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2511]))) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2512]))) = xy
	QP = Fn3787(m, b+12928, b+12912)
	a = m.M
	if QP != 0 {
		goto w
	}
	goto f
oD:
	xw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2513]))) = xw
	awO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2514]))) = awO
	awP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2515]))) = awP
	xx = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2516]))) = xx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2517]))) = xx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2518]))) = xw
	QO = Fn3787(m, b+12960, b+12944)
	a = m.M
	if QO == 0 {
		goto f
	}
	goto w
c0:
	if aL != 195 {
		goto oE
	}
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	jv = QL
oF:
	if jv != 105 {
		goto f
	}
	xu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2519]))) = xu
	awM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2520]))) = awM
	awN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2521]))) = awN
	xv = 4684992657674469376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2522]))) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2523]))) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2524]))) = xu
	QN = Fn3787(m, b+13056, b+13040)
	a = m.M
	if QN == 0 {
		goto f
	}
	G = float64(1)
	goto s
c3:
	if aL != 195 {
		goto oG
	}
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	ju = QI
oH:
	if ju != 116 {
		goto f
	}
	xs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2525]))) = xs
	awK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2526]))) = awK
	awL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2527]))) = awL
	xt = 4684421186505932800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2528]))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2529]))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2530]))) = xs
	QK = Fn3787(m, b+13024, b+13008)
	a = m.M
	if QK != 0 {
		goto w
	}
	goto f
c1:
	if aL != 195 {
		goto oI
	}
	QF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	jt = QF
oJ:
	if jt != 105 {
		goto f
	}
	xq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2531]))) = xq
	awI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2532]))) = awI
	awJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2533]))) = awJ
	xr = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2534]))) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2535]))) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2536]))) = xq
	QH = Fn3787(m, b+12992, b+12976)
	a = m.M
	if QH != 0 {
		goto w
	}
	goto f
c2:
	if aL != 195 {
		goto oK
	}
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	js = QD
oL:
	switch js&65535 + -98 {
	case 0:
		goto oC
	default:
		goto f
	case 17:
		goto oD
	}
oK:
	QE = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	js = QE
	goto oL
oI:
	QG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	jt = QG
	goto oJ
oG:
	QJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	ju = QJ
	goto oH
oE:
	QM = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	jv = QM
	goto oF
nV:
	if base.B2i32(d5 == 0) != 0 {
		G = base.F64_convert_i32_s(int32(0))
		goto s
	}
	awV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2537]))) = awV
	awW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2538]))) = awW
	QU = Fn3680(m, b+12880)
	a = m.M
	G = base.F64_convert_i32_s(QU)
	goto s
cH:
	Fn3694(m, 42, 85048)
	a = m.M
	Q7 = m.ExcPending
	if Q7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(aG)&9223372036854775807 {
		jx = 0
		goto oM
	}
	CL = float64(4.294967296e+09)
	e8 = base.F64_copysign(base.F64_sub(aG, base.F64_mul(base.F64_trunc(base.F64_mul(aG, float64(2.3283064365386963e-10))), CL)), aG)
	if base.F64_lt(e8, float64(0)) != 0 {
		goto oN
	}
	CM = e8
oO:
	jx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CM))
oM:
	jy = jx
	goto cK
oN:
	CM = base.F64_add(e8, CL)
	goto oO
cL:
	axg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2539]))) = axg
	axh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2540]))) = axh
	Fn3806(m, b+26592, b+12704, 159616, 1553624)
	a = m.M
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xJ
	goto cM
cN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
az:
	axE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2541]))) = axE
	axF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2542]))) = axF
	Fn24(m, b+26592, l1, b+17088)
	a = m.M
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	axG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = axG
	axH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = axH
	goto q
cG:
	if xP == 0 {
		goto aA
	}
	axC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2543]))) = axC
	axD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2544]))) = axD
	Ra = Fn3680(m, b+17104)
	a = m.M
	if Ra == 0 {
		goto aA
	}
	goto az
cC:
	if 9218868437227405311 < base.I64_reinterpret_f64(aH)&9223372036854775807 {
		jA = 0
		goto oP
	}
	CP = float64(4.294967296e+09)
	e9 = base.F64_copysign(base.F64_sub(aH, base.F64_mul(base.F64_trunc(base.F64_mul(aH, float64(2.3283064365386963e-10))), CP)), aH)
	if base.F64_lt(e9, float64(0)) != 0 {
		goto oQ
	}
	CQ = e9
oR:
	jA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CQ))
oP:
	jB = jA
	goto cD
oQ:
	CQ = base.F64_add(e9, CP)
	goto oR
cE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cw:
	CR = float64(0)
	goto cx
cu:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
au:
	Rx = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Rx != 9 {
		goto oS
	}
	ayS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2545]))) = ayS
	ayT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2546]))) = ayT
	Fn1996(m, b+26592, b+18224)
	a = m.M
	Ry = m.ExcPending
	if Ry != 0 {
		goto a
	}
	ayU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayU
	ayV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ayV
oT:
	ay0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ay0 == 1 {
		jD = b + 24400
		goto oU
	}
	ay1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2547]))) = ay1
	ay2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2548]))) = ay2
	Fn1523(m, b+26592, b+18208)
	a = m.M
	RA = m.ExcPending
	if RA != 0 {
		goto a
	}
	jD = b + 26592
oU:
	aI = *(*float64)(unsafe.Add(a, uint32(jD)))
	if base.F64_lt(base.F64_abs(aI), float64(9.223372036854776e+18)) == 0 {
		goto oV
	}
	jF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
oW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(int32(uint32(jF^-1)>>8) & 1)
	goto C
cs:
	if a4 == 0 {
		goto C
	}
	ayQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2549]))) = ayQ
	ayR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2550]))) = ayR
	Rw = Fn3680(m, b+18256)
	a = m.M
	if Rw == 0 {
		goto C
	}
	goto au
oS:
	ayW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2551]))) = ayW
	ayX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2552]))) = ayX
	Fn3806(m, b+26592, b+18240, 48512, 1542680)
	a = m.M
	Rz = m.ExcPending
	if Rz != 0 {
		goto a
	}
	ayY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayY
	ayZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ayZ
	goto oT
oV:
	if 9218868437227405311 < base.I64_reinterpret_f64(aI)&9223372036854775807 {
		jE = 0
		goto oX
	}
	CV = float64(4.294967296e+09)
	fb = base.F64_copysign(base.F64_sub(aI, base.F64_mul(base.F64_trunc(base.F64_mul(aI, float64(2.3283064365386963e-10))), CV)), aI)
	if base.F64_lt(fb, float64(0)) != 0 {
		goto oY
	}
	CW = fb
oZ:
	jE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CW))
oX:
	jF = jE
	goto oW
oY:
	CW = base.F64_add(fb, CV)
	goto oZ
D:
	RC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if RC == 0 {
		goto co
	}
	x7 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2553]))) = x7
	x8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2554]))) = x8
	ay8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2555]))) = ay8
	ay9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2556]))) = ay9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2557]))) = x7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2558]))) = x8
	Fn1777(m, b+26592, b+18176, b+18160, -1554927784)
	a = m.M
	RD = m.ExcPending
	if RD != 0 {
		goto a
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = x9
	aza = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aza
	if x9 == 1 {
		jG = b + 24336
		goto o0
	}
	azb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2559]))) = azb
	azc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2560]))) = azc
	Fn1523(m, b+26576, b+18144)
	a = m.M
	RE = m.ExcPending
	if RE != 0 {
		goto a
	}
	jG = b + 26576
o0:
	aJ = *(*float64)(unsafe.Add(a, uint32(jG)))
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) == 0 {
		goto o1
	}
	jI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
o2:
	ya = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2561]))) = ya
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2562]))) = base.F64_convert_i32_s(jI | 1024)
	azd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2563]))) = azd
	aze = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2564]))) = aze
	azf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2565]))) = azf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2566]))) = ya
	Fn1559(m, b+26592, b+18128, 48512, b+18112, 1542752, 1)
	a = m.M
	RF = m.ExcPending
	if RF != 0 {
		goto a
	}
	azg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = azg
	azh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = azh
	Fn688(m, b+26592, l1)
	a = m.M
	RG = m.ExcPending
	if RG != 0 {
		goto a
	}
	azi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = azi
	azj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = azj
	goto av
ct:
	if d6 == 0 {
		goto D
	}
	ay6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2567]))) = ay6
	ay7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2568]))) = ay7
	RB = Fn3680(m, b+18192)
	a = m.M
	if RB != 0 {
		goto av
	}
	goto D
o1:
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		jH = 0
		goto o3
	}
	CZ = float64(4.294967296e+09)
	fc = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), CZ)), aJ)
	if base.F64_lt(fc, float64(0)) != 0 {
		goto o4
	}
	C0 = fc
o5:
	jH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C0))
o3:
	jI = jH
	goto o2
o4:
	C0 = base.F64_add(fc, CZ)
	goto o5
cp:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
