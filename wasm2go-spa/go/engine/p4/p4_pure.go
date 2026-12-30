package p4

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p3"
	"unsafe"
)

func Fn15(m *base.Module) {
	a := m.M
	var g, b, h, i, c, e, j, k, f, d, l, n, o, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if h&1 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if i&1 != 0 {
		goto a
	}
	c = 3
d:
	e = Fn1047(m, c, b+8)
	a = m.M
	if e == 0 {
		goto e
	}
	if e != 8 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(j)
a:
	m.G0 = b + 16
	return
c:
	Fn1631(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1631(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn903(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	l = Fn1048(m, c, d, f)
	a = m.M
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(o)
	p = Fn1633(m, c, d)
	a = m.M
	if p != 0 {
		goto c
	}
	Fn905(m, d)
	a = m.M
f:
	c = c + 1
	goto d
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, hB, hC, ve, vf, hD, hE, vg, vh, hF, hG, vi, vj, hH, hI, vk int64
	var vl, hJ, hK, vm, vn, hL, hM, vo, vp, hN, hO, vq, vr, hP, hQ, vs int64
	var vt, hR, hS, vu, vv, hT, hU, vw, vx, hV, hW, vy, vz, hX, hY, vA int64
	var vB, hZ, h0, vC, vD, h1, h2, vE, vF, h3, h4, vG, vH, h5, h6, vI int64
	var vJ, h7, h8, vK, vL, aV, aW, vM, h9, vN, vO, vP, vQ, l, aX, ia int64
	var ib, vR, vS, vT, vU, vV, vW, ic, vX, vY, vZ, v0, v1, v2, bX, id int64
	var v3, v4, v5, v6, aY, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh int64
	var wi, wj, wk, wl, wm, wn, wo, wp, ie, ig, wq, ih, wr, ws, wt, wu int64
	var wv, ww, wx, wy, wz, wA, wB, wC, wD, ex, ey, wE, wF, wG, wH, ez int64
	var wI, wJ, wK, ii, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW int64
	var ij, ik, wX, wY, wZ, w0, cX, il, w1, w2, T, im, w3, w4, w5, w6 int64
	var w7, w8, w9, xa, xb, xc, xd, xe, n, in, io, xf, xg, xh, xi, xj int64
	var xk, xl, f, aZ, ip, iq, xm, xn, xo, xp, xq, xr, ir, xs, xt, xu int64
	var xv, xw, xx, bY, is, xy, xz, xA, xB, xC, xD, a0, xE, xF, xG, xH int64
	var xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, it int64
	var iu, xX, iv, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, a1, x8, x9 int64
	var ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp int64
	var yq, iw, ix, yr, iy, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC int64
	var eA, eB, yD, yE, yF, yG, eC, yH, yI, yJ, bZ, iz, iA, yK, yL, iB int64
	var yM, yN, yO, yP, iC, yQ, yR, yS, yT, yU, yV, yW, iD, yX, yY, iE int64
	var yZ, y0, y1, y2, iF, y3, y4, y5, y6, y7, y8, y9, iG, za, zb, iH int64
	var zc, zd, ze, zf, iI, zg, zh, zi, zj, zk, zl, zm, iJ, zn, zo, iK int64
	var zp, zq, zr, zs, iL, zt, zu, zv, zw, zx, zy, zz, iM, zA, zB, iN int64
	var iO, zC, zD, iP, iQ, iR, zE, zF, ag, iS, iT, iU, zG, iV, iW, I int64
	var zH, zI, iX, zJ, zK, iY, zL, zM, zN, zO, iZ, zP, zQ, zR, zS, zT int64
	var zU, zV, i0, zW, zX, i1, i2, i3, zY, zZ, z0, z1, ah, z2, z3, z4 int64
	var z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, i4 int64
	var Ak, Al, Am, An, Ao, Ap, Aq, g, Ar, As, At, Au, Av, Aw, Ax, Ay int64
	var Az, AA, AB, AC, AD, AE, AF, AG, i5, i6, AH, AI, i7, i8, AJ, AK int64
	var i9, ja, AL, AM, jb, jc, AN, AO, jd, AP, AQ, AR, AS, AT, AU, AV int64
	var P, a2, je, jf, AW, AX, AY, AZ, A0, A1, jg, A2, A3, A4, A5, A6 int64
	var A7, b0, jh, A8, A9, Ba, Bb, Bc, Bd, a3, Be, Bf, Bg, Bh, Bi, Bj int64
	var Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, ji, jj, Bx int64
	var jk, By, Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, eD, eE int64
	var BL, BM, BN, BO, cY, jl, BP, BQ, jm, eF, BR, BS, BT, BU, BV, BW int64
	var BX, eG, eH, BY, BZ, B0, B1, eI, B2, B3, B4, jn, B5, B6, B7, B8 int64
	var jo, jp, B9, Ca, Cb, Cc, U, jq, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck int64
	var Cl, Cm, Cn, Co, Q, jr, js, Cp, Cq, Cr, Cs, Ct, Cu, Cv, R, a4 int64
	var jt, ju, Cw, Cx, Cy, Cz, CA, CB, jv, CC, CD, CE, CF, CG, CH, b1 int64
	var jw, CI, CJ, CK, CL, CM, CN, a5, CO, CP, CQ, CR, CS, CT, CU, CV int64
	var CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6, jx, jy, C7, jz, C8 int64
	var C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, a6, Di, Dj, Dk, Dl, Dm, Dn int64
	var Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, jA, jB, DB int64
	var jC, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, eJ, eK, DN, DO int64
	var DP, DQ, cZ, jD, DR, DS, jE, jF, DT, DU, DV, DW, eL, DX, DY, DZ int64
	var jG, jH, D0, D1, jI, D2, D3, D4, D5, jJ, jK, D6, D7, D8, D9, Ea int64
	var eM, Eb, Ec, Ed, Ee, Ef, Eg, jL, a7, jM, jN, Eh, Ei, Ej, Ek, El int64
	var jO, Em, eN, En, Eo, Ep, Eq, Er, Es, Et, ai, Eu, Ev, Ew, Ex, Ey int64
	var Ez, EA, EB, EC, ED, EE, EF, EG, EH, V, jP, jQ, EI, EJ, jR, jS int64
	var EK, jT, EL, EM, EN, EO, EP, EQ, J, a8, jU, jV, ER, ES, ET, EU int64
	var EV, EW, jW, EX, EY, EZ, E0, E1, E2, b2, jX, E3, E4, E5, E6, E7 int64
	var E8, a9, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm int64
	var Fn, Fo, Fp, Fq, Fr, jY, jZ, Fs, j0, Ft, Fu, Fv, Fw, Fx, Fy, Fz int64
	var FA, FB, FC, FD, FE, FF, eO, eP, FG, FH, FI, FJ, c0, j1, FK, FL int64
	var j2, eQ, FM, FN, FO, FP, FQ, FR, FS, j3, j4, FT, FU, FV, FW, eR int64
	var FX, FY, FZ, j5, F0, F1, F2, F3, F4, F5, W, j6, F6, F7, F8, F9 int64
	var Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, K, j7, j8, Gi, Gj, Gk, Gl, Gm int64
	var Gn, Go, j, ba, j9, ka, Gp, Gq, Gr, Gs, Gt, Gu, kb, Gv, Gw, Gx int64
	var Gy, Gz, GA, b3, kc, GB, GC, GD, GE, GF, GG, bb, GH, GI, GJ, GK int64
	var GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY, GZ, kd int64
	var ke, G1, kf, G2, G3, G4, G5, G6, G7, G8, G9, Ha, Hb, bc, Hc, Hd int64
	var He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht int64
	var Hu, kg, kh, Hv, ki, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG int64
	var eS, eT, HH, HI, HJ, HK, c1, kj, HL, HM, kk, kl, HN, HO, km, HP int64
	var HQ, kn, HR, HS, ko, HT, HU, HV, HW, kp, HX, HY, HZ, H0, H1, H2 int64
	var H3, kq, H4, H5, kr, H6, H7, H8, H9, ks, Ia, Ib, Ic, Id, Ie, If int64
	var Ig, kt, Ih, Ii, ku, kv, Ij, Ik, kw, kx, ky, kz, aj, kA, kB, kC int64
	var Il, kD, kE, L, Im, In, kF, kG, Io, Ip, Iq, Ir, ak, Is, It, Iu int64
	var Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, k, IG, IH, II, IJ int64
	var IK, IL, kH, kI, IM, IN, c2, c3, IO, kJ, IP, IQ, IR, IS, IT, IU int64
	var s, bd, kK, kL, IV, IW, IX, IY, IZ, I0, kM, I1, I2, I3, I4, I5 int64
	var I6, b4, kN, I7, I8, I9, Ja, Jb, Jc, be, Jd, Je, Jf, Jg, Jh, Ji int64
	var Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, kO, kP, Jw int64
	var kQ, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG, JH, JI, JJ, eU, eV int64
	var JK, JL, JM, JN, c4, kR, JO, JP, kS, kT, JQ, JR, JS, JT, JU, JV int64
	var JW, JX, JY, JZ, J0, J1, kU, kV, J2, J3, J4, J5, c5, kW, J6, J7 int64
	var X, kX, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, t, kY int64
	var kZ, Kk, Kl, Km, Kn, Ko, Kp, Kq, o, bf, k0, k1, Kr, Ks, Kt, Ku int64
	var Kv, Kw, k2, Kx, Ky, Kz, KA, KB, KC, b5, k3, KD, KE, KF, KG, KH int64
	var KI, bg, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, KW int64
	var KX, KY, KZ, K0, K1, k4, k5, K2, k6, K3, K4, K5, K6, K7, K8, K9 int64
	var La, Lb, Lc, bh, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, Lo int64
	var Lp, Lq, Lr, Ls, Lt, Lu, Lv, k7, k8, Lw, k9, Lx, Ly, Lz, LA, LB int64
	var LC, LD, LE, LF, LG, LH, eW, eX, LI, LJ, LK, LL, c6, la, LM, LN int64
	var lb, lc, LO, LP, ld, LQ, LR, LS, LT, LU, LV, LW, LX, le, lf, lg int64
	var lh, LY, LZ, L0, L4, Ma, Mb, li, lj, Mc, Md, Me, Mf, Mg, Mh, Mi int64
	var Mj, Mk, Ml, lk, Mm, Mn, ll, lm, Mo, Mp, Mq, Mr, al, Ms, Mt, Mu int64
	var Mv, Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, r, MG, eY, MH, MI int64
	var MJ, MK, ML, MM, ln, MN, MO, c7, lo, MP, MQ, MR, MS, MT, lp, MU int64
	var MV, lq, MW, MX, lr, MY, MZ, ls, M0, M1, c8, lt, M2, M3, M4, M5 int64
	var M6, M7, M8, M9, Na, lu, Nb, Nc, lv, lw, Nd, Ne, b6, lx, ly, Nf int64
	var Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, lz, lA, No, Np, lB, Nq, Nr, Ns int64
	var Nt, Nu, Nv, Nw, Y, bi, lC, lD, Nx, Ny, Nz, NA, NB, NC, lE, ND int64
	var NE, NF, NG, NH, NI, b7, lF, NJ, NK, NL, NM, NN, NO, bj, NP, NQ int64
	var NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, N1, N2, N3, N4, N5, N6 int64
	var N7, lG, lH, N8, lI, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj int64
	var Ok, Ol, Om, On, Oo, Op, Oq, Or, c9, lJ, Os, Ot, lK, eZ, Ou, Ov int64
	var Ow, Ox, Oy, Oz, OA, lL, lM, OB, OC, OD, OE, e0, OF, OG, OH, e1 int64
	var OI, OJ, OK, OL, OM, Z, lN, ON, OO, OP, OQ, OR, OS, OT, OU, OV int64
	var OW, OX, OY, aa, lO, lP, OZ, O0, O1, O2, O3, O4, O5, N, bk, lQ int64
	var lR, O6, O7, O8, O9, Pa, Pb, lS, Pc, Pd, Pe, Pf, Pg, Ph, b8, lT int64
	var Pi, Pj, Pk, Pl, Pm, Pn, bl, Po, Pp, Pq, Pr, Ps, Pt, Pu, Pv, Pw int64
	var Px, Py, Pz, PA, PB, PC, PD, PE, PF, PG, lU, lV, PH, lW, PI, PJ int64
	var PK, PL, PM, PN, PO, PP, PQ, PR, bm, PS, PT, PU, PV, PW, PX, PY int64
	var PZ, P0, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, lX, lY, Qb, lZ int64
	var Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, l6, l7, Qn, Qo, Qp int64
	var Qq, da, l8, Qr, Qs, l9, ma, Qt, Qu, Qv, Qw, e2, Qx, Qy, Qz, mb int64
	var mc, QA, QB, md, QC, QD, QE, QF, QG, QH, me, mf, mg, QI, QJ, am int64
	var mh, mi, mj, QK, mk, ml, O, QL, QM, an, QN, QO, QP, QQ, QR, QS int64
	var QT, QU, QV, QW, QX, QY, QZ, Q0, S, Q1, Q2, mm, Q3, Q4, mn, Q5 int64
	var Q6, Q7, Q8, Q9, Ra, Rb, bn, mo, mp, Rc, Rd, Re, Rf, Rg, Rh, mq int64
	var Ri, Rj, Rk, Rl, Rm, Rn, b9, mr, Ro, Rp, Rq, Rr, Rs, Rt, bo, Ru int64
	var Rv, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK int64
	var RL, RM, ms, mt, RN, mu, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX int64
	var RY, RZ, R0, mv, mw, R1, R2, R3, R4, db, mx, R5, R6, e3, R7, R8 int64
	var R9, Sa, Sb, Sc, Sd, my, mz, Se, Sf, Sg, Sh, e4, Si, Sj, Sk, e5 int64
	var Sl, Sm, Sn, So, Sp, Sq, Sr, dc, Ss, St, Su, Sv, Sw, Sx, Sy, Sz int64
	var SA, SB, SC, SD, mA, SE, SF, SG, SH, SI, SJ, SK, bp, mB, mC, SL int64
	var SM, SN, SO, SP, SQ, mD, SR, SS, ST, SU, SV, SW, ca, mE, SX, SY int64
	var SZ, S0, S1, S2, bq, S3, S4, S5, S6, S7, S8, S9, Ta, Tb, Tc, Td int64
	var Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, mF, mG, Tm, mH, Tn, To, Tp, Tq int64
	var Tr, Ts, Tt, Tu, Tv, Tw, br, Tx, Ty, Tz, TA, TB, TC, TD, TE, TF int64
	var TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, mI, mJ, TQ, mK, TR, TS int64
	var TT, TU, TV, TW, TX, TY, TZ, T0, T1, mL, mM, T2, T3, T4, T5, e6 int64
	var T6, T7, T8, mN, mO, T9, Ua, Ub, Uc, e7, Ud, Ue, Uf, Ug, Uh, e8 int64
	var Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux int64
	var Uy, mP, Uz, UA, UB, UC, UD, UE, UF, ab, bs, mQ, mR, UG, UH, UI int64
	var UJ, UK, UL, mS, UM, UN, UO, UP, UQ, UR, cb, mT, US, UT, UU, UV int64
	var UW, UX, bt, UY, UZ, U0, U1, U2, U3, U4, U5, U6, U7, U8, U9, Va int64
	var Vb, Vc, Vd, Ve, Vf, Vg, mU, mV, Vh, mW, Vi, Vj, Vk, Vl, Vm, Vn int64
	var Vo, Vp, Vq, Vr, Vs, Vt, Vu, mX, mY, Vv, Vw, Vx, Vy, dd, mZ, Vz int64
	var VA, m0, e9, VB, VC, VD, VE, VF, VG, VH, m1, m2, VI, VJ, VK, VL int64
	var fa, VM, VN, VO, fb, VP, VQ, VR, VS, VT, ac, m3, VU, VV, VW, VX int64
	var VY, VZ, V0, V1, V2, V3, V4, V5, ad, m4, m5, V6, V7, V8, V9, Wa int64
	var Wb, Wc, ae, bu, m6, m7, Wd, We, Wf, Wg, Wh, Wi, m8, Wj, Wk, Wl int64
	var Wm, Wn, Wo, cc, m9, Wp, Wq, Wr, Ws, Wt, Wu, bv, Wv, Ww, Wx, Wy int64
	var Wz, WA, WB, WC, WD, WE, WF, WG, WH, WI, WJ, WK, WL, WM, WN, na int64
	var nb, WO, nc, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, bw, WZ, W0 int64
	var W1, W2, W3, W4, W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg int64
	var Xh, nd, ne, Xi, nf, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt int64
	var ng, nh, Xu, Xv, Xw, Xx, fc, Xy, Xz, XA, ni, nj, XB, XC, XD, XE int64
	var fd, XF, XG, XH, nk, nl, XI, XJ, fe, XK, XL, XM, XN, XO, ao, XP int64
	var XQ, XR, XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, ap, nm int64
	var X3, b, aq, c, p, X4, X5, X6, nn, X7, X8, X9, Ya, no, Yb, Yc int32
	var Yd, Ye, Yf, Yg, Yh, Yi, np, nq, Yj, Yk, nr, Yl, Ym, Yn, Yo, Yp int32
	var ns, Yq, Yr, Ys, Yt, Yu, nt, Yv, Yw, Yx, nu, Yy, Yz, nv, cd, nw int32
	var de, YA, YB, YC, YD, YE, YF, df, YG, nx, YH, YI, YJ, YK, YL, YM int32
	var ny, ff, fg, dg, fh, YN, fi, nz, nA, YO, ar, dh, fj, YP, YQ, YR int32
	var fk, YS, YT, YU, YV, YW, YX, YY, fl, YZ, fm, Y0, Y1, Y2, Y3, Y4 int32
	var u, nB, nC, Y5, fn, Y6, nD, nE, nF, bx, nG, fo, Y7, Y8, Y9, Za int32
	var Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, nH int32
	var nI, nJ, ce, nK, di, Zq, Zr, Zs, Zt, Zu, Zv, dj, Zw, Zx, Zy, Zz int32
	var ZA, ZB, ZC, nL, fp, dk, fq, ZD, bS, nM, ZE, ZF, as, at, fr, fs int32
	var ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ft, ZQ, ZR, ZS, ZT, ZU int32
	var ZV, v, nN, nO, ZW, fu, ZX, nP, nQ, nR, by, nS, fv, ZY, ZZ, Z0 int32
	var Z1, Z2, Z3, Z4, nT, nU, bz, nV, fw, Z5, Z6, Z7, Z8, Z9, aaa, aab int32
	var aac, aad, aae, aaf, au, q, aag, aah, aai, nW, aaj, aak, nX, aal, aam, av int32
	var nY, nZ, aan, cf, aao, aap, aaq, n0, aar, aas, aw, n1, n2, aat, cg, aau int32
	var aav, aaw, n3, aax, aay, ax, n4, n5, aaz, ch, aaA, aaB, aaC, n6, aaD, aaE int32
	var ay, n7, n8, aaF, ci, aaG, aaH, aaI, n9, aaJ, aaK, aaL, oa, aaM, ob, oc int32
	var od, fx, dl, aaN, aaO, aaP, bT, dm, oe, aaQ, aaR, aaS, aaT, aaU, aaV, aaW int32
	var az, of, og, aaX, cj, aaY, aaZ, oh, oi, oj, aa0, ok, aa1, aa2, aa3, aa4 int32
	var aA, ol, om, aa5, ck, aa6, on, aa7, aa8, aa9, aba, abb, oo, cl, op, dn int32
	var abc, abd, abe, abf, abg, abh, do, abi, oq, abj, abk, abl, abm, abn, abo, or int32
	var fy, fz, dp, fA, abp, fB, os, ot, abq, aB, dq, fC, abr, abs, abt, fD int32
	var abu, abv, abw, abx, aby, abz, abA, fE, abB, fF, abC, abD, abE, abF, abG, w int32
	var ou, ov, abH, fG, abI, ow, ox, oy, bA, oz, fH, abJ, abK, abL, abM, abN int32
	var abO, abP, abQ, abR, abS, abT, abU, abV, abW, fI, abX, abY, abZ, ab0, ab1, ab2 int32
	var ab3, oA, oB, oC, cm, oD, dr, ab4, ab5, ab6, ab7, ab8, ab9, ds, aca, acb int32
	var acc, acd, ace, acf, acg, oE, fJ, fK, dt, ach, oF, oG, aci, acj, aC, aD int32
	var fL, fM, ack, acl, acm, acn, aco, acp, acq, acr, acs, act, fN, acu, acv, acw int32
	var acx, acy, acz, x, oH, oI, acA, fO, acB, oJ, oK, oL, bB, oM, fP, acC int32
	var acD, acE, acF, acG, acH, acI, oN, oO, bC, oP, fQ, acJ, acK, acL, acM, acN int32
	var acO, acP, acQ, acR, acS, oQ, oR, acT, du, acU, acV, acW, oS, oT, acX, acY int32
	var acZ, oU, ac0, ac1, h, oV, fR, ac2, ac3, ac4, oW, ac5, oX, ac6, ac7, ac8 int32
	var ac9, ada, adb, adc, oY, add, ade, adf, oZ, cn, o0, dv, adg, adh, adi, adj int32
	var adk, adl, dw, adm, o1, adn, ado, adp, adq, adr, ads, o2, fS, fT, dx, fU int32
	var adt, fV, o3, o4, adu, aE, dy, fW, adv, adw, adx, fX, ady, adz, adA, adB int32
	var adC, adD, adE, fY, adF, fZ, adG, adH, adI, adJ, adK, y, o5, o6, adL, f0 int32
	var adM, o7, o8, o9, bD, pa, f1, adN, adO, adP, adQ, adR, adS, adT, adU, adV int32
	var adW, adX, adY, adZ, ad0, f2, ad1, ad2, ad3, ad4, ad5, ad6, pb, pc, pd, co int32
	var pe, dz, ad7, ad8, ad9, aea, aeb, aec, dA, aed, aee, aef, aeg, aeh, aei, aej int32
	var pf, f3, f4, dB, aek, dC, pg, ael, aem, aF, aG, f5, f6, aen, aeo, aep int32
	var aeq, aer, aes, aet, aeu, aev, aew, f7, aex, aey, aez, aeA, aeB, aeC, z, ph int32
	var pi, aeD, f8, aeE, pj, pk, pl, bE, pm, f9, aeF, aeG, aeH, aeI, aeJ, aeK int32
	var aeL, pn, po, bF, pp, ga, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV int32
	var aeW, cp, af, aeX, aeY, aeZ, pq, ae0, ae1, aH, pr, ps, ae2, cq, ae3, ae4 int32
	var ae5, pt, ae6, ae7, aI, pu, pv, ae8, cr, ae9, afa, afb, pw, afc, afd, afe int32
	var px, aff, py, pz, pA, gb, dD, afg, afh, afi, cs, dE, pB, afj, afk, afl int32
	var afm, pC, pD, pE, afn, pF, afo, afp, afq, pG, afr, afs, pH, ct, pI, dF int32
	var aft, afu, afv, afw, afx, afy, dG, afz, pJ, afA, afB, afC, afD, afE, afF, pK int32
	var gc, gd, dH, ge, afG, gf, pL, pM, afH, aJ, dI, gg, afI, afJ, afK, gh int32
	var afL, afM, afN, afO, afP, afQ, afR, gi, afS, gj, afT, afU, afV, afW, afX, A int32
	var pN, pO, afY, gk, afZ, pP, pQ, pR, bG, pS, gl, af0, af1, af2, af3, af4 int32
	var af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, agg, agh, agi, pT, pU int32
	var pV, cu, pW, dJ, agj, agk, agl, agm, agn, ago, dK, agp, agq, agr, ags, agt int32
	var agu, agv, pX, gm, gn, dL, agw, bU, pY, agx, agy, aK, aL, gp, gq, agz int32
	var agA, agB, agC, agD, agE, agF, agG, agH, agI, gr, agJ, agK, agL, agM, agN, agO int32
	var B, pZ, p0, agP, gs, agQ, p1, p2, p3, bH, p4, gt, agR, agS, agT, agU int32
	var agV, agW, agX, p5, p6, bI, p7, gu, agY, agZ, ag0, ag1, ag2, ag3, ag4, ag5 int32
	var ag6, ag7, ag8, ag9, aha, ahb, p8, p9, qa, qb, ahc, qc, ahd, qd, qe, qf int32
	var ahe, qg, ahf, qh, qi, ahg, qj, ahh, qk, ql, qm, ahi, qn, ahj, ahk, ahl int32
	var qo, ahm, gv, ahn, aho, dM, ahp, dN, ahq, gw, ahr, ahs, gx, aht, qp, qq int32
	var gy, dO, ahu, ahv, ahw, ahx, cv, ahy, qr, dP, qs, ahz, ahA, qt, cw, qu int32
	var dQ, ahB, ahC, ahD, ahE, ahF, ahG, dR, ahH, qv, ahI, ahJ, ahK, ahL, ahM, ahN int32
	var qw, gz, gA, dS, gB, ahO, gC, qx, qy, ahP, aM, dT, gD, ahQ, ahR, ahS int32
	var gE, ahT, ahU, ahV, ahW, ahX, ahY, ahZ, gF, ah0, gG, ah1, ah2, ah3, ah4, ah5 int32
	var C, qz, qA, ah6, gH, ah7, qB, qC, qD, bJ, qE, gI, ah8, ah9, aia, aib int32
	var aic, aid, aie, aif, aig, aih, aii, aij, aik, ail, gJ, aim, ain, aio, aip, qF int32
	var qG, qH, cx, qI, dU, aiq, air, ais, ait, aiu, aiv, dV, aiw, aix, aiy, aiz int32
	var aiA, aiB, aiC, qJ, gK, gL, dW, aiD, qK, aiE, aiF, aN, aO, gM, gN, aiG int32
	var aiH, aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, gO, aiQ, aiR, aiS, aiT, aiU, aiV int32
	var D, qL, qM, aiW, gP, aiX, qN, qO, qP, bK, qQ, gQ, aiY, aiZ, ai0, ai1 int32
	var ai2, ai3, ai4, qR, qS, bL, qT, gR, ai5, ai6, ai7, ai8, ai9, aja, ajb, ajc int32
	var ajd, aje, qU, qV, ajf, dX, ajg, ajh, aji, ajj, qW, qX, qY, gS, dY, ajk int32
	var ajl, ajm, bV, dZ, qZ, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, q0, ajv, q1 int32
	var ajw, ajx, q2, ajy, i, q3, cy, q4, d0, ajz, ajA, ajB, ajC, ajD, ajE, d1 int32
	var ajF, q5, ajG, ajH, ajI, ajJ, ajK, ajL, q6, gT, gU, d2, gV, ajM, gW, q7 int32
	var q8, aP, d3, gX, ajN, ajO, ajP, gY, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, gZ int32
	var ajX, g0, ajY, ajZ, aj0, aj1, aj2, E, q9, ra, aj3, g1, aj4, rb, rc, rd int32
	var bM, re, g2, aj5, aj6, aj7, aj8, aj9, aka, akb, akc, akd, ake, akf, akg, akh int32
	var aki, akj, g3, akk, akl, rf, rg, rh, cz, ri, d4, akm, akn, ako, akp, akq int32
	var akr, d5, aks, akt, aku, akv, akw, akx, aky, rj, g4, d6, g5, akz, rk, aQ int32
	var aR, g6, g7, akA, akB, akC, akD, akE, akF, akG, akH, akI, akJ, g8, akK, akL int32
	var akM, akN, akO, akP, F, rl, rm, akQ, g9, akR, rn, ro, rp, bN, rq, ha int32
	var akS, akT, akU, akV, akW, akX, akY, rr, rs, bO, rt, hb, akZ, ak0, ak1, ak2 int32
	var ak3, ak4, ak5, ak6, ak7, ak8, hc, ru, rv, ak9, d7, ala, alb, rw, alc, ald int32
	var ale, rx, e, ry, cA, rz, d8, alf, alg, alh, ali, alj, alk, d9, all, rA int32
	var alm, aln, alo, alp, alq, alr, rB, hd, he, ea, hf, als, hg, rC, rD, alt int32
	var aS, eb, hh, alu, alv, alw, hi, alx, aly, alz, alA, alB, alC, alD, hj, alE int32
	var hk, alF, alG, alH, alI, alJ, G, rE, rF, alK, hl, alL, rG, rH, rI, bP int32
	var rJ, hm, alM, alN, alO, alP, alQ, alR, alS, alT, alU, alV, alW, alX, alY, alZ int32
	var hn, al0, al1, al2, al3, rK, rL, rM, cB, rN, ec, al4, al5, al6, al7, al8 int32
	var al9, ed, ama, amb, amc, amd, ame, amf, amg, rO, ho, ee, hp, amh, rP, ami int32
	var amj, aT, aU, hq, hr, amk, aml, amm, amn, amo, amp, amq, amr, ams, amt, hs int32
	var amu, amv, amw, amx, amy, amz, H, rQ, rR, amA, ht, amB, rS, rT, rU, bQ int32
	var rV, hu, amC, amD, amE, amF, amG, amH, amI, rW, rX, bR, rY, hv, amJ, amK int32
	var amL, amM, amN, amO, amP, amQ, amR, amS, hw, rZ, r0, amT, ef, amU, r1, amV int32
	var amW, amX, amY, r2 int32
	var amZ, am0, am1, r3, r4, am2, am3, am4, r5, am5, cC, am6, r6, r7, am7, r8 float64
	var r9, am8, am9, bW, ana, sa, sb, anb, anc, and, sc, ane, cD, anf, cE, ang float64
	var sd, se, sf, anh, ani, anj, ank, anl, anm, sg, ann, ano, anp, anq, anr, sh float64
	var ans, ant, anu, anv, anw, si, anx, anz, anA, anB, anC, sj, anD, anE, anF, anG float64
	var anH, sk, anI, eg, eh, sl, sm, anJ, anK, anL, anM, sn, anN, anO, anP, so float64
	var sp, anQ, anR, anS, sq, anT, cF, anU, sr, ss, anV, st, su, sv, sw, sx float64
	var sy, sz, anW, anX, anY, sA, sB, anZ, an0, an1, sC, an2, cG, an3, cH, an4 float64
	var sD, sE, sF, sG, sH, sI, an5, ei, sJ, an6, sK, sL, sM, sN, sO, sP float64
	var sQ, an7, an8, sR, sS, sT, an9, aoa, sU, sV, aob, aoc, aod, sW, aoe, cI float64
	var aof, sX, sY, aog, sZ, s0, s1, s2, s3, s4, s5, aoh, aoi, s6, aoj, s7 float64
	var s8, aok, aol, aom, s9, aon, cJ, aoo, cK, aop, ta, tb, aoq, ej, tc, aor float64
	var td, te, tf, aos, aot, aou, aov, aow, tg, aox, aoy, aoz, aoA, th, aoB, ek float64
	var el, ti, tj, aoC, aoD, tk, tl, aoE, aoF, aoG, tm, aoH, cL, aoI, tn, to float64
	var aoJ, tp, tq, tr, ts, tt, aoK, aoL, hx, aoM, tu, tv, aoN, aoO, aoP, tw float64
	var aoQ, cM, aoR, cN, aoS, tx, ty, aoT, em, tz, aoU, tA, tB, tC, en, eo float64
	var ep, eq, tD, tE, er, es, tF, tG, tH, tI, et, eu, tJ, tK, aoV, tL float64
	var tM, tN, tO, tP, tQ, tR, aoW, tS, tT, tU, tV, hy, tW, tX, ev, aoX float64
	var aoY, tY, tZ, aoZ, ao0, ao1, t0, ao2, cO, ao3, t1, t2, ao4, t3, t4, t5 float64
	var t6, t7, t8, t9, ao5, ao6, ao7, ua, ub, ao8, ao9, apa, uc, apb, cP, apc float64
	var cQ, apd, ud, ue, uf, ug, uh, ui, ape, ew, uj, apf, uk, ul, um, apg float64
	var un, uo, aph, api, up, uq, apj, apk, apl, ur, apm, cR, apn, us, ut, apo float64
	var uu, uv, uw, ux, uy, uz, uA, app, apq, apr, uB, uC, aps, apt, apu, uD float64
	var apv, cS, apw, cT, apx, uE, uF, hz, uG, uH, uI, uJ, uK, apy, uL, apz float64
	var uM, uN, uO, apA, apB, uP, uQ, apC, apD, apE, uR, apF, cU, apG, uS, uT float64
	var apH, uU, uV, uW, uX, uY, uZ, u0, apI, apJ, apK, u1, u2, apL, apM, apN float64
	var u3, apO, cV, apP, cW, apQ, u4, u5, hA, u6, u7, u8, u9, va, apR, apS float64
	var vb, vc, vd float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YC, YJ, Zs, Zz, aaf, aa0, abe, abl, ab6, acd, adi, adp, ad9, aeg, afn, afv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afC, agl, ags, ahc, ahe, ahg, ahi, ahD, ahK, ais, aiz, ajB, ajI, ako, akv, alh
	_, _, _ = alo, al6, amd
	d = 0
	X3 = m.G0
	b = X3 - 13376
	m.G0 = b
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
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	amZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = c + base.I32_trunc_sat_f64_u(amZ)
	X4 = *(*int32)(unsafe.Add(a, uint32(p)))
	switch X4 + -1 {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2:
		goto ew
	case 3:
		goto ex
	case 4:
		goto ey
	case 5:
		goto ez
	default:
	case 7:
		goto eA
	}
b:
	Q1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Q2
	Fn735(m, b+11008, b+2224)
	a = m.M
	ajv = m.ExcPending
	if ajv != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if 1 < uint64(mm+-1) {
		goto eB
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[57]))
	un = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	uo = float64(0)
	if base.F64_gt(un, uo)|base.F64_lt(un, uo) == 1 {
		i = q1
		goto cK
	}
	e = q1
p:
	mP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mP
	Uz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Uz
	ry = 0
	if base.I32_wrap_i64(mP) != 7 {
		d9 = ry
		goto aI
	}
	apA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cA = base.I32_trunc_sat_f64_u(apA)
	rz = e + cA
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(rz)+6)))
	if d8 == 0 {
		d9 = cA
		goto aI
	}
	UA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = UB
	alf = Fn1158(m, b+1136)
	a = m.M
	alg = m.ExcPending
	if alg != 0 {
		goto a
	}
	if alf != 0 {
		d9 = cA
		goto aI
	}
	alh = 0
	ali = *(*int32)(unsafe.Add(a, _consts[57]))
	alj = *(*int32)(unsafe.Add(a, _consts[60]))
	alk = int32(*(*uint8)(unsafe.Add(a, uint32(ali+alj+d8*24)+22)))
	if alk == 0 {
		goto eC
	}
	d9 = cA
aI:
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = UC
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = UD
	Fn1005(m, b+12528, b+1120)
	a = m.M
	all = m.ExcPending
	if all != 0 {
		goto a
	}
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = UF
	apB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	rA = base.I32_trunc_sat_f64_u(apB)
	alm = *(*int32)(unsafe.Add(a, uint32(e+rA)))
	rB = rA
	hd = ry
	he = d9
	ea = 65536
	hf = alm
eD:
	als = *(*int32)(unsafe.Add(a, _consts[63]))
	if hf != 0 {
		goto eE
	}
	rM = hd
	m4 = 0
eF:
	m5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m5
	V6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = V6
	if base.I32_wrap_i64(m5) != 7 {
		ed = 0
		goto aJ
	}
	apI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cB = base.I32_trunc_sat_f64_u(apI)
	rN = e + cB
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(rN)+6)))
	if ec == 0 {
		ed = cB
		goto aJ
	}
	V7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V8
	al4 = Fn1158(m, b+592)
	a = m.M
	al5 = m.ExcPending
	if al5 != 0 {
		goto a
	}
	if al4 != 0 {
		ed = cB
		goto aJ
	}
	al6 = 0
	al7 = *(*int32)(unsafe.Add(a, _consts[57]))
	al8 = *(*int32)(unsafe.Add(a, _consts[60]))
	al9 = int32(*(*uint8)(unsafe.Add(a, uint32(al7+al8+ec*24)+22)))
	if al9 == 0 {
		goto eG
	}
	ed = cB
aJ:
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Wa
	Fn1005(m, b+12528, b+576)
	a = m.M
	ama = m.ExcPending
	if ama != 0 {
		goto a
	}
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Wc
	apJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	amb = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(apJ))))
	rO = rM
	ho = amb
	ee = 65536
	hp = ed
eH:
	amh = *(*int32)(unsafe.Add(a, _consts[63]))
	if ho == 0 {
		goto i
	}
	rP = e + hp
	ami = 0
	amj = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = rO + e + 9
	aU = ami
	hq = e
	ae = m4
eI:
	if ee != 65536 {
		goto eJ
	}
	apK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	hr = e + base.I32_trunc_sat_f64_u(apK)
	amk = *(*int32)(unsafe.Add(a, uint32(hr)))
	if uint32(amk) <= uint32(aU) {
		goto aK
	}
	aml = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	if uint32(aml) <= uint32(aU) {
		goto aK
	}
	amm = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(hq+amm)))
	if bu == 0 {
		goto aK
	}
	if 18444492273895866367 < uint64(bu) {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bu
aL:
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = We
eL:
	amp = int32(*(*uint16)(unsafe.Add(a, uint32(rP)+6)))
	if ee == amp {
		goto K
	}
	amq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if amq != 7 {
		goto eM
	}
	amr = *(*int32)(unsafe.Add(a, _consts[63]))
	if amr == amh {
		goto K
	}
eM:
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Wi
	Fn1523(m, b+10816, b+560, b+544)
	a = m.M
	ams = m.ExcPending
	if ams != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if 1 < uint64(m8+-1) {
		goto eN
	}
	u1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	u2 = float64(0)
	if base.F64_gt(u1, u2)|base.F64_lt(u1, u2) == 1 {
		goto K
	}
	ap = ae
H:
	r2 = aU + 1
	if ho != r2 {
		aT = aT + 12
		aU = r2
		hq = hq + 8
		ae = ap
		goto eI
	}
i:
	nm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nm
	*(*int64)(unsafe.Add(a, uint32(l0))) = nm
	m.G0 = b + 13376
	return
f:
	lB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lB
	Nq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Nq
	qt = 0
	if base.I32_wrap_i64(lB) != 7 {
		dR = qt
		goto aM
	}
	aoX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cw = base.I32_trunc_sat_f64_u(aoX)
	qu = c + cw
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(qu)+6)))
	if dQ == 0 {
		dR = cw
		goto aM
	}
	Nr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Ns
	ahB = Fn1158(m, b+3648)
	a = m.M
	ahC = m.ExcPending
	if ahC != 0 {
		goto a
	}
	if ahB != 0 {
		dR = cw
		goto aM
	}
	ahD = 0
	ahE = *(*int32)(unsafe.Add(a, _consts[57]))
	ahF = *(*int32)(unsafe.Add(a, _consts[60]))
	ahG = int32(*(*uint8)(unsafe.Add(a, uint32(ahE+ahF+dQ*24)+22)))
	if ahG == 0 {
		goto eO
	}
	dR = cw
aM:
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Nu
	Fn1005(m, b+12528, b+3632)
	a = m.M
	ahH = m.ExcPending
	if ahH != 0 {
		goto a
	}
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Nw
	aoY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	qv = base.I32_trunc_sat_f64_u(aoY)
	ahI = *(*int32)(unsafe.Add(a, uint32(c+qv)))
	qw = qv
	gz = qt
	gA = dR
	dS = 65536
	gB = ahI
eP:
	ahO = *(*int32)(unsafe.Add(a, _consts[63]))
	if gB != 0 {
		goto eQ
	}
	qH = gz
	lO = 0
eR:
	lP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lP
	OZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = OZ
	if base.I32_wrap_i64(lP) != 7 {
		dV = 0
		goto aN
	}
	ao5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cx = base.I32_trunc_sat_f64_u(ao5)
	qI = c + cx
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+6)))
	if dU == 0 {
		dV = cx
		goto aN
	}
	O0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = O1
	aiq = Fn1158(m, b+3104)
	a = m.M
	air = m.ExcPending
	if air != 0 {
		goto a
	}
	if aiq != 0 {
		dV = cx
		goto aN
	}
	ais = 0
	ait = *(*int32)(unsafe.Add(a, _consts[57]))
	aiu = *(*int32)(unsafe.Add(a, _consts[60]))
	aiv = int32(*(*uint8)(unsafe.Add(a, uint32(ait+aiu+dU*24)+22)))
	if aiv == 0 {
		goto eS
	}
	dV = cx
aN:
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = O3
	Fn1005(m, b+12528, b+3088)
	a = m.M
	aiw = m.ExcPending
	if aiw != 0 {
		goto a
	}
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O5
	ao6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	aix = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ao6))))
	qJ = qH
	gK = dV
	gL = aix
	dW = 65536
eT:
	aiD = *(*int32)(unsafe.Add(a, _consts[63]))
	if gL == 0 {
		goto i
	}
	qK = c + gK
	aiE = 0
	aiF = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = qJ + c + 9
	aO = aiE
	N = lO
	gM = c
eU:
	if dW != 65536 {
		goto eV
	}
	ao7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gN = c + base.I32_trunc_sat_f64_u(ao7)
	aiG = *(*int32)(unsafe.Add(a, uint32(gN)))
	if uint32(aiG) <= uint32(aO) {
		goto aO
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if uint32(aiH) <= uint32(aO) {
		goto aO
	}
	aiI = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(gM+aiI)))
	if bk == 0 {
		goto aO
	}
	if 18444492273895866367 < uint64(bk) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bk
aP:
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = O7
eX:
	aiL = int32(*(*uint16)(unsafe.Add(a, uint32(qK)+6)))
	if dW == aiL {
		goto L
	}
	aiM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aiM != 7 {
		goto eY
	}
	aiN = *(*int32)(unsafe.Add(a, _consts[63]))
	if aiN == aiD {
		goto L
	}
eY:
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Pb
	Fn1523(m, b+11232, b+3072, b+3056)
	a = m.M
	aiO = m.ExcPending
	if aiO != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if 1 < uint64(lS+-1) {
		goto eZ
	}
	ua = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	ub = float64(0)
	if base.F64_gt(ua, ub)|base.F64_lt(ua, ub) == 1 {
		goto L
	}
	S = N
k:
	q0 = aO + 1
	if gL != q0 {
		aN = aN + 12
		aO = q0
		N = S
		gM = gM + 8
		goto eU
	}
	goto i
e0:
	kH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = kH
	kI = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = kI
	IM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = IN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = kH
	afs = Fn2594(m, b+7696, b+7680)
	a = m.M
	if afs == 0 {
		goto e1
	}
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c2
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c2
	IO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = IO
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kJ
	pH = 0
	if base.I32_wrap_i64(kJ) != 7 {
		dG = pH
		goto aQ
	}
	aoC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ct = base.I32_trunc_sat_f64_u(aoC)
	pI = c + ct
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(pI)+6)))
	if dF == 0 {
		dG = ct
		goto aQ
	}
	IP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = IQ
	aft = Fn1158(m, b+7664)
	a = m.M
	afu = m.ExcPending
	if afu != 0 {
		goto a
	}
	if aft != 0 {
		dG = ct
		goto aQ
	}
	afv = 0
	afw = *(*int32)(unsafe.Add(a, _consts[57]))
	afx = *(*int32)(unsafe.Add(a, _consts[60]))
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(afw+afx+dF*24)+22)))
	if afy == 0 {
		goto e2
	}
	dG = ct
aQ:
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = IS
	Fn1005(m, b+12528, b+7648)
	a = m.M
	afz = m.ExcPending
	if afz != 0 {
		goto a
	}
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = IU
	aoD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	pJ = base.I32_trunc_sat_f64_u(aoD)
	afA = *(*int32)(unsafe.Add(a, uint32(c+pJ)))
	pK = pJ
	gc = pH
	gd = dG
	dH = 65536
	ge = afA
e3:
	afG = *(*int32)(unsafe.Add(a, _consts[63]))
	if ge != 0 {
		goto e4
	}
	pV = gc
	kY = 0
e5:
	kZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kZ
	Kk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Kk
	if base.I32_wrap_i64(kZ) != 7 {
		dK = 0
		goto aR
	}
	aoK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cu = base.I32_trunc_sat_f64_u(aoK)
	pW = c + cu
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(pW)+6)))
	if dJ == 0 {
		dK = cu
		goto aR
	}
	Kl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Km
	agj = Fn1158(m, b+7104)
	a = m.M
	agk = m.ExcPending
	if agk != 0 {
		goto a
	}
	if agj != 0 {
		dK = cu
		goto aR
	}
	agl = 0
	agm = *(*int32)(unsafe.Add(a, _consts[57]))
	agn = *(*int32)(unsafe.Add(a, _consts[60]))
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(agm+agn+dJ*24)+22)))
	if ago == 0 {
		goto e6
	}
	dK = cu
aR:
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Ko
	Fn1005(m, b+12528, b+7088)
	a = m.M
	agp = m.ExcPending
	if agp != 0 {
		goto a
	}
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Kq
	aoL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	agq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aoL))))
	pX = pV
	gm = dK
	gn = agq
	dL = 65536
e7:
	agw = *(*int32)(unsafe.Add(a, _consts[63]))
	if gn != 0 {
		goto e8
	}
	eY = 7
e9:
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = MM
	if eY == 0 {
		goto cL
	}
	if eY != 7 {
		goto fa
	}
	aoV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(aoV) == 0 {
		goto cL
	}
fa:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(ln+-1) {
		goto fb
	}
	tL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	tM = float64(0)
	gv = base.F64_gt(tL, tM) | base.F64_lt(tL, tM)
cM:
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c7
	lo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_s(gv)
	MP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = MR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = c7
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = MT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c7
	Fn156(m, b+13248, l1, b+6352, b+6336, b+6320, b+6304)
	a = m.M
	ahn = m.ExcPending
	if ahn != 0 {
		goto a
	}
	goto i
fc:
	jP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = jP
	jQ = 4681147115756322816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = jQ
	EI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = EJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = jP
	adf = Fn2594(m, b+10704, b+10688)
	a = m.M
	if adf == 0 {
		goto b
	}
	jR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jR
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jR
	EK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = EK
	jT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = jT
	oZ = 0
	if base.I32_wrap_i64(jT) != 7 {
		dw = oZ
		goto aS
	}
	an9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cn = base.I32_trunc_sat_f64_u(an9)
	o0 = c + cn
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(o0)+6)))
	if dv == 0 {
		dw = cn
		goto aS
	}
	EL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = EM
	adg = Fn1158(m, b+10672)
	a = m.M
	adh = m.ExcPending
	if adh != 0 {
		goto a
	}
	if adg != 0 {
		dw = cn
		goto aS
	}
	adi = 0
	adj = *(*int32)(unsafe.Add(a, _consts[57]))
	adk = *(*int32)(unsafe.Add(a, _consts[60]))
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(adj+adk+dv*24)+22)))
	if adl == 0 {
		goto fd
	}
	dw = cn
aS:
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = EO
	Fn1005(m, b+12528, b+10656)
	a = m.M
	adm = m.ExcPending
	if adm != 0 {
		goto a
	}
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = EQ
	aoa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	o1 = base.I32_trunc_sat_f64_u(aoa)
	adn = *(*int32)(unsafe.Add(a, uint32(c+o1)))
	o2 = o1
	fS = oZ
	fT = dw
	dx = 65536
	fU = adn
fe:
	adt = *(*int32)(unsafe.Add(a, _consts[63]))
	if fU != 0 {
		goto ff
	}
	pd = fS
	j7 = 0
fg:
	j8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = j8
	Gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Gi
	if base.I32_wrap_i64(j8) != 7 {
		dA = 0
		goto aT
	}
	aoh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	co = base.I32_trunc_sat_f64_u(aoh)
	pe = c + co
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(pe)+6)))
	if dz == 0 {
		dA = co
		goto aT
	}
	Gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Gj
	Gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = Gk
	ad7 = Fn1158(m, b+10096)
	a = m.M
	ad8 = m.ExcPending
	if ad8 != 0 {
		goto a
	}
	if ad7 != 0 {
		dA = co
		goto aT
	}
	ad9 = 0
	aea = *(*int32)(unsafe.Add(a, _consts[57]))
	aeb = *(*int32)(unsafe.Add(a, _consts[60]))
	aec = int32(*(*uint8)(unsafe.Add(a, uint32(aea+aeb+dz*24)+22)))
	if aec == 0 {
		goto fh
	}
	dA = co
aT:
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Gm
	Fn1005(m, b+12528, b+10080)
	a = m.M
	aed = m.ExcPending
	if aed != 0 {
		goto a
	}
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Go
	aoi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	aee = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aoi))))
	pf = pd
	f3 = dA
	f4 = aee
	dB = 65536
fi:
	aek = *(*int32)(unsafe.Add(a, _consts[63]))
	if f4 == 0 {
		goto fj
	}
	dC = c + l1
	pg = c + f3
	ael = 0
	aem = *(*int32)(unsafe.Add(a, _consts[64]))
	s6 = base.F64_convert_i32_u(l1)
	aF = pf + c + 9
	aG = ael
	j = j7
	f5 = c
fk:
	if dB != 65536 {
		goto fl
	}
	aoj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	f6 = c + base.I32_trunc_sat_f64_u(aoj)
	aen = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(aen) <= uint32(aG) {
		goto aU
	}
	aeo = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if uint32(aeo) <= uint32(aG) {
		goto aU
	}
	aep = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	ba = *(*int64)(unsafe.Add(a, uint32(f5+aep)))
	if ba == 0 {
		goto aU
	}
	if 18444492273895866367 < uint64(ba) {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ba
aV:
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Gq
fn:
	aes = int32(*(*uint16)(unsafe.Add(a, uint32(pg)+6)))
	if dB == aes {
		goto M
	}
	aet = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aet != 7 {
		goto fo
	}
	aeu = *(*int32)(unsafe.Add(a, _consts[63]))
	if aeu == aek {
		goto M
	}
fo:
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = Gr
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Gu
	Fn1523(m, b+11792, b+10064, b+10048)
	a = m.M
	aev = m.ExcPending
	if aev != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if 1 < uint64(kb+-1) {
		goto fp
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	s8 = float64(0)
	if base.F64_gt(s7, s8)|base.F64_lt(s7, s8) == 1 {
		goto M
	}
	k = j
d:
	pG = aG + 1
	if f4 != pG {
		aF = aF + 12
		aG = pG
		j = k
		f5 = f5 + 8
		goto fk
	}
fj:
	IG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = IH
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = IL
	Fn733(m, b+12528, l1, b+9152, b+9136, b+9120)
	a = m.M
	afr = m.ExcPending
	if afr != 0 {
		goto a
	}
	goto i
fq:
	jb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = jb
	jc = 4681440685360939008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = jc
	AN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = AO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = jb
	abb = Fn2594(m, b+9072, b+9056)
	a = m.M
	if abb == 0 {
		goto b
	}
	jd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = jd
	AP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = AP
	oo = 0
	if base.I32_wrap_i64(jd) != 7 {
		do = oo
		goto aW
	}
	anO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cl = base.I32_trunc_sat_f64_u(anO)
	op = c + cl
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(op)+6)))
	if dn == 0 {
		do = cl
		goto aW
	}
	AQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = AR
	abc = Fn1158(m, b+9040)
	a = m.M
	abd = m.ExcPending
	if abd != 0 {
		goto a
	}
	if abc != 0 {
		do = cl
		goto aW
	}
	abe = 0
	abf = *(*int32)(unsafe.Add(a, _consts[57]))
	abg = *(*int32)(unsafe.Add(a, _consts[60]))
	abh = int32(*(*uint8)(unsafe.Add(a, uint32(abf+abg+dn*24)+22)))
	if abh == 0 {
		goto fr
	}
	do = cl
aW:
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = AT
	Fn1005(m, b+12528, b+9024)
	a = m.M
	abi = m.ExcPending
	if abi != 0 {
		goto a
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = AV
	anP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	oq = base.I32_trunc_sat_f64_u(anP)
	abj = *(*int32)(unsafe.Add(a, uint32(c+oq)))
	or = oq
	fy = oo
	fz = do
	dp = 65536
	fA = abj
fs:
	abp = *(*int32)(unsafe.Add(a, _consts[63]))
	if fA != 0 {
		goto ft
	}
	oC = fy
	jr = 0
fu:
	js = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = js
	Cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Cp
	if base.I32_wrap_i64(js) != 7 {
		ds = 0
		goto aX
	}
	anW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cm = base.I32_trunc_sat_f64_u(anW)
	oD = c + cm
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(oD)+6)))
	if dr == 0 {
		ds = cm
		goto aX
	}
	Cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Cr
	ab4 = Fn1158(m, b+8448)
	a = m.M
	ab5 = m.ExcPending
	if ab5 != 0 {
		goto a
	}
	if ab4 != 0 {
		ds = cm
		goto aX
	}
	ab6 = 0
	ab7 = *(*int32)(unsafe.Add(a, _consts[57]))
	ab8 = *(*int32)(unsafe.Add(a, _consts[60]))
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab7+ab8+dr*24)+22)))
	if ab9 == 0 {
		goto fv
	}
	ds = cm
aX:
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Ct
	Fn1005(m, b+12528, b+8432)
	a = m.M
	aca = m.ExcPending
	if aca != 0 {
		goto a
	}
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Cv
	anX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	acb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anX))))
	oE = oC
	fJ = ds
	fK = acb
	dt = 65536
fw:
	ach = *(*int32)(unsafe.Add(a, _consts[63]))
	if fK == 0 {
		goto i
	}
	oF = c + l1
	oG = c + fJ
	aci = 0
	acj = *(*int32)(unsafe.Add(a, _consts[64]))
	aC = oE + c + 9
	aD = aci
	R = jr
	fL = c
fx:
	if dt != 65536 {
		goto fy
	}
	anY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fM = c + base.I32_trunc_sat_f64_u(anY)
	ack = *(*int32)(unsafe.Add(a, uint32(fM)))
	if uint32(ack) <= uint32(aD) {
		goto aY
	}
	acl = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	if uint32(acl) <= uint32(aD) {
		goto aY
	}
	acm = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	a4 = *(*int64)(unsafe.Add(a, uint32(fL+acm)))
	if a4 == 0 {
		goto aY
	}
	if 18444492273895866367 < uint64(a4) {
		goto fz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a4
aZ:
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Cx
fA:
	acp = int32(*(*uint16)(unsafe.Add(a, uint32(oG)+6)))
	if dt == acp {
		goto N
	}
	acq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if acq != 7 {
		goto fB
	}
	acr = *(*int32)(unsafe.Add(a, _consts[63]))
	if acr == ach {
		goto N
	}
fB:
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = CB
	Fn1523(m, b+11408, b+8416, b+8400)
	a = m.M
	acs = m.ExcPending
	if acs != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if 1 < uint64(jv+-1) {
		goto fC
	}
	sA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	sB = float64(0)
	if base.F64_gt(sA, sB)|base.F64_lt(sA, sB) == 1 {
		goto N
	}
	V = R
m:
	oY = aD + 1
	if fK != oY {
		aC = aC + 12
		aD = oY
		R = V
		fL = fL + 8
		goto fx
	}
	goto i
fD:
	i9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = i9
	ja = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ja
	AL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = AM
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = i9
	aba = Fn2594(m, b+3680, b+3664)
	a = m.M
	if aba == 0 {
		goto b
	}
	goto f
fE:
	i7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = i7
	i8 = 4681428590733033472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = i8
	AJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = AK
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = i7
	aa9 = Fn2594(m, b+2288, b+2272)
	a = m.M
	if aa9 != 0 {
		e = c
		goto p
	}
	goto b
fF:
	i5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = i5
	i6 = 4680659482349404160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = i6
	AH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = AI
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i5
	aa8 = Fn2594(m, b+2256, b+2240)
	a = m.M
	if aa8 == 0 {
		goto b
	}
	e = c
	goto p
fG:
	h7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h7
	h8 = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = h8
	vK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = h7
	Yz = Fn2594(m, b+5952, b+5936)
	a = m.M
	if Yz == 0 {
		goto b
	}
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aW
	vM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = vM
	h9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h9
	nv = 0
	if base.I32_wrap_i64(h9) != 7 {
		df = nv
		goto a0
	}
	am0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cd = base.I32_trunc_sat_f64_u(am0)
	nw = c + cd
	de = int32(*(*uint16)(unsafe.Add(a, uint32(nw)+6)))
	if de == 0 {
		df = cd
		goto a0
	}
	vN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = vO
	YA = Fn1158(m, b+5920)
	a = m.M
	YB = m.ExcPending
	if YB != 0 {
		goto a
	}
	if YA != 0 {
		df = cd
		goto a0
	}
	YC = 0
	YD = *(*int32)(unsafe.Add(a, _consts[57]))
	YE = *(*int32)(unsafe.Add(a, _consts[60]))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(YD+YE+de*24)+22)))
	if YF == 0 {
		goto fH
	}
	df = cd
a0:
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = vQ
	Fn1005(m, b+13216, b+5904)
	a = m.M
	YG = m.ExcPending
	if YG != 0 {
		goto a
	}
	am1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	nx = base.I32_trunc_sat_f64_u(am1)
	YH = *(*int32)(unsafe.Add(a, uint32(c+nx)))
	ny = nx
	ff = nv
	fg = df
	dg = 65536
	fh = YH
fI:
	YN = *(*int32)(unsafe.Add(a, _consts[63]))
	if fh != 0 {
		goto fJ
	}
	nJ = ff
	in = 0
fK:
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = io
	xf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = xf
	if base.I32_wrap_i64(io) != 7 {
		dj = 0
		goto a1
	}
	am8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ce = base.I32_trunc_sat_f64_u(am8)
	nK = c + ce
	di = int32(*(*uint16)(unsafe.Add(a, uint32(nK)+6)))
	if di == 0 {
		dj = ce
		goto a1
	}
	xg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xh
	Zq = Fn1158(m, b+5360)
	a = m.M
	Zr = m.ExcPending
	if Zr != 0 {
		goto a
	}
	if Zq != 0 {
		dj = ce
		goto a1
	}
	Zs = 0
	Zt = *(*int32)(unsafe.Add(a, _consts[57]))
	Zu = *(*int32)(unsafe.Add(a, _consts[60]))
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(Zt+Zu+di*24)+22)))
	if Zv == 0 {
		goto fL
	}
	dj = ce
a1:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xj
	Fn1005(m, b+12528, b+5344)
	a = m.M
	Zw = m.ExcPending
	if Zw != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xl
	am9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Zx = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am9))))
	nL = nJ
	fp = Zx
	dk = 65536
	fq = dj
fM:
	ZD = *(*int32)(unsafe.Add(a, _consts[63]))
	if fp == 0 {
		goto fN
	}
	bS = c + l1
	nM = c + fq
	ZE = 0
	ZF = *(*int32)(unsafe.Add(a, _consts[64]))
	bW = base.F64_convert_i32_u(l1)
	as = nL + c + 9
	at = ZE
	f = in
	fr = c
fO:
	if dk != 65536 {
		goto fP
	}
	ana = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fs = c + base.I32_trunc_sat_f64_u(ana)
	ZG = *(*int32)(unsafe.Add(a, uint32(fs)))
	if uint32(ZG) <= uint32(at) {
		goto a2
	}
	ZH = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	if uint32(ZH) <= uint32(at) {
		goto a2
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	aZ = *(*int64)(unsafe.Add(a, uint32(fr+ZI)))
	if aZ == 0 {
		goto a2
	}
	if 18444492273895866367 < uint64(aZ) {
		goto fQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aZ
a3:
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xn
fR:
	ZL = int32(*(*uint16)(unsafe.Add(a, uint32(nM)+6)))
	if dk == ZL {
		goto O
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ZM != 7 {
		goto fS
	}
	ZN = *(*int32)(unsafe.Add(a, _consts[63]))
	if ZN == ZD {
		goto O
	}
fS:
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = xr
	Fn1523(m, b+12432, b+5328, b+5312)
	a = m.M
	ZO = m.ExcPending
	if ZO != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if 1 < uint64(ir+-1) {
		goto fT
	}
	sa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	sb = float64(0)
	if base.F64_gt(sa, sb)|base.F64_lt(sa, sb) == 1 {
		goto O
	}
	g = f
c:
	on = at + 1
	if fp != on {
		as = as + 12
		at = on
		f = g
		fr = fr + 8
		goto fO
	}
fN:
	Ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = As
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = AG
	Fn730(m, b+12528, l1, b+4160, b+4144, b+4128, b+4112, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	aa7 = m.ExcPending
	if aa7 != 0 {
		goto a
	}
	goto i
eA:
	if aq != 195 {
		goto fU
	}
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	nu = Yw
fV:
	switch nu&65535 + -109 {
	case 0:
		goto fW
	default:
		goto b
	case 7:
		goto fc
	}
ez:
	if aq != 195 {
		goto fX
	}
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	nt = Yt
fY:
	switch nt&65535 + -107 {
	case 0:
		goto fZ
	default:
		goto b
	case 4:
		goto fq
	case 8:
		goto e0
	}
ey:
	if aq != 195 {
		goto f0
	}
	Yo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	ns = Yo
f1:
	switch ns&65535 + -101 {
	case 0:
		goto f2
	default:
		goto b
	case 4:
		goto fG
	case 11:
		goto f3
	case 15:
		goto f4
	}
ev:
	if aq != 195 {
		goto f5
	}
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	nr = Yj
f6:
	switch nr&65535 + -98 {
	case 0:
		goto f7
	default:
		goto b
	case 6:
		goto f8
	case 10:
		goto f9
	}
eu:
	if aq != 195 {
		goto ga
	}
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	np = Yh
gb:
	nq = np&65535 + -97
	if 15 < uint32(nq) {
		goto b
	}
	if int32(1)<<(uint(nq)%32)&32833 == 0 {
		goto b
	}
	e = c
	goto p
ex:
	if aq != 195 {
		goto gc
	}
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	no = X9
gd:
	switch no&65535 + -97 {
	case 0:
		goto ge
	case 1:
		goto gf
	default:
		goto b
	case 11:
		goto gg
	case 12:
		goto gh
	case 15:
		goto gi
	case 18:
		goto gj
	}
ew:
	if aq != 195 {
		goto gk
	}
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	nn = X5
gl:
	switch nn&65535 + -99 {
	case 0:
		goto gm
	case 1:
		goto fF
	default:
		goto b
	case 6:
		goto fD
	case 16:
		goto fE
	case 20:
		goto gn
	}
gk:
	X6 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	nn = X6
	goto gl
gn:
	hD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = hD
	hE = 4681430240000475136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = hE
	vg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = hD
	X8 = Fn2594(m, b+3744, b+3728)
	a = m.M
	if X8 != 0 {
		goto f
	}
	goto b
gm:
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = hB
	hC = 4681429690244661248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = hC
	ve = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = vf
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hB
	X7 = Fn2594(m, b+3712, b+3696)
	a = m.M
	if X7 != 0 {
		goto f
	}
	goto b
gc:
	Ya = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	no = Ya
	goto gd
gh:
	hP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = hP
	hQ = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = hQ
	vs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hP
	Yg = Fn2594(m, b+3936, b+3920)
	a = m.M
	if Yg != 0 {
		goto f
	}
	goto b
gf:
	hN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = hN
	hO = 4681431889267916800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = hO
	vq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = hN
	Yf = Fn2594(m, b+3904, b+3888)
	a = m.M
	if Yf != 0 {
		goto f
	}
	goto b
ge:
	hL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = hL
	hM = 4681431339512102912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = hM
	vo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hL
	Ye = Fn2594(m, b+3872, b+3856)
	a = m.M
	if Ye != 0 {
		goto f
	}
	goto b
gg:
	hJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = hJ
	hK = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = hK
	vm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = hJ
	Yd = Fn2594(m, b+3840, b+3824)
	a = m.M
	if Yd != 0 {
		goto f
	}
	goto b
gi:
	hH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = hH
	hI = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = hI
	vk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hH
	Yc = Fn2594(m, b+3808, b+3792)
	a = m.M
	if Yc == 0 {
		goto b
	}
	e = c
	goto p
gj:
	hF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = hF
	hG = 4681097087977259008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = hG
	vi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = hF
	Yb = Fn2594(m, b+3776, b+3760)
	a = m.M
	if Yb == 0 {
		goto b
	}
	e = c
	goto p
ga:
	Yi = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	np = Yi
	goto gb
f5:
	Yk = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	nr = Yk
	goto f6
f8:
	hV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = hV
	hW = 4681433538535358464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = hW
	vy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hV
	Yn = Fn2594(m, b+4032, b+4016)
	a = m.M
	if Yn != 0 {
		goto f
	}
	goto b
f7:
	hT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = hT
	hU = 4681432988779544576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = hU
	vw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hT
	Ym = Fn2594(m, b+4000, b+3984)
	a = m.M
	if Ym != 0 {
		goto f
	}
	goto b
f9:
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = hR
	hS = 4681432439023730688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = hS
	vu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = hR
	Yl = Fn2594(m, b+3968, b+3952)
	a = m.M
	if Yl == 0 {
		goto b
	}
	e = c
	goto p
f0:
	Yp = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	ns = Yp
	goto f1
f4:
	h1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = h1
	h2 = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = h2
	vE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = h1
	Ys = Fn2594(m, b+6048, b+6032)
	a = m.M
	if Ys != 0 {
		goto f
	}
	goto b
f3:
	hZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = hZ
	h0 = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = h0
	vC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = hZ
	Yr = Fn2594(m, b+6016, b+6000)
	a = m.M
	if Yr != 0 {
		goto f
	}
	goto b
f2:
	hX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = hX
	hY = 4681437386826055680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = hY
	vA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = vB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = hX
	Yq = Fn2594(m, b+5984, b+5968)
	a = m.M
	if Yq != 0 {
		goto f
	}
	goto b
fX:
	Yu = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	nt = Yu
	goto fY
fZ:
	h3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = h3
	h4 = 4681443983895822336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = h4
	vG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = h3
	Yv = Fn2594(m, b+9104, b+9088)
	a = m.M
	if Yv != 0 {
		goto f
	}
	goto b
fU:
	Yx = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	nu = Yx
	goto fV
fW:
	h5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = h5
	h6 = 4681445083407450112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = h6
	vI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = vJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = h5
	Yy = Fn2594(m, b+10736, b+10720)
	a = m.M
	if Yy != 0 {
		goto f
	}
	goto b
fH:
	YI = int32(*(*uint16)(unsafe.Add(a, uint32(nw))))
	YJ = 0
	YK = *(*int32)(unsafe.Add(a, _consts[57]))
	YL = *(*int32)(unsafe.Add(a, _consts[60]))
	YM = *(*int32)(unsafe.Add(a, uint32(YK+YL+de*24)+8))
	ny = 0
	ff = YM + 8
	fg = cd
	dg = de
	fh = YI
	goto fI
a:
	return
fJ:
	fi = c + ny
	nz = c + fg
	nA = 0
	YO = *(*int32)(unsafe.Add(a, _consts[64]))
	ar = nA
	dh = ff
	l = 0
	fj = nA
gp:
	if dg != 65536 {
		goto gq
	}
	YP = *(*int32)(unsafe.Add(a, uint32(fi)))
	if uint32(YP) <= uint32(ar) {
		goto a4
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if uint32(YQ) <= uint32(ar) {
		goto a4
	}
	YR = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	aX = *(*int64)(unsafe.Add(a, uint32(c+(fj+YR))))
	if aX == 0 {
		goto a4
	}
	if 18444492273895866367 < uint64(aX) {
		goto gr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aX
a5:
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vS
gs:
	YU = int32(*(*uint16)(unsafe.Add(a, uint32(nz)+6)))
	if dg == YU {
		goto P
	}
	YV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if YV != 7 {
		goto gt
	}
	YW = *(*int32)(unsafe.Add(a, _consts[63]))
	if YW == YN {
		goto P
	}
gt:
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = vW
	Fn1523(m, b+12512, b+5888, b+5872)
	a = m.M
	YX = m.ExcPending
	if YX != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if 1 < uint64(ic+-1) {
		goto gu
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	r4 = float64(0)
	if base.F64_gt(r3, r4)|base.F64_lt(r3, r4) == 1 {
		goto P
	}
	n = l
g:
	nH = dh + 12
	nI = ar + 1
	if fh != nI {
		ar = nI
		dh = nH
		l = n
		fj = fj + 8
		goto gp
	}
	nJ = nH
	in = n
	goto fK
a4:
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ib
	goto a5
gq:
	fk = c + dh
	YS = int32(*(*uint8)(unsafe.Add(a, uint32(fk+8))))
	if YS&4 == 0 {
		n = l
		goto g
	}
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(fk+9))))
	if ia == 5 {
		n = l
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ia
	YT = *(*int32)(unsafe.Add(a, uint32(fk+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(YT)
	goto gs
gr:
	if aX&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(aX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aX))
	goto a5
P:
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = v0
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fl == 72 {
		goto gv
	}
	if fl != 7 {
		goto gw
	}
	am2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fg != base.I32_trunc_sat_f64_u(am2) {
		goto q
	}
	YZ = int32(*(*uint16)(unsafe.Add(a, uint32(nz)+6)))
	if dg != YZ {
		goto q
	}
	fm = c + dh
	Y0 = *(*int32)(unsafe.Add(a, uint32(fm+4)))
	am3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if Y0 != base.I32_trunc_sat_f64_u(am3) {
		goto q
	}
	Y1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(fm+9))))
	if Y1 != Y2 {
		goto q
	}
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(fm+8))))
	if Y3&1 != 0 {
		goto q
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = v2
	Y4 = m.G0
	u = Y4 - 48
	m.G0 = u
	nB = *(*int32)(unsafe.Add(a, _consts[57]))
	am4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	nC = nB + base.I32_trunc_sat_f64_u(am4)
	Y5 = *(*int32)(unsafe.Add(a, uint32(nC)+12))
	fn = nB + Y5
	Y6 = int32(*(*uint16)(unsafe.Add(a, uint32(nC)+6)))
	if Y6 != 0 {
		goto gx
	}
	nD = fn + ar*20
	r5 = *(*float64)(unsafe.Add(a, uint32(nD)+8))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(nD)+17)))
	if bX != 58 {
		goto gy
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bX
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = r5
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = bX
	id = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = id
	*(*int64)(unsafe.Add(a, uint32(u))) = id
	Fn2591(m, u+32, u)
	a = m.M
	v3 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v4
cN:
	m.G0 = u + 48
gz:
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = wD
	Fn2612(m, b+12528, b+5712, 67016, 1472552)
	a = m.M
	Ze = m.ExcPending
	if Ze != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ex
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = wH
	Fn1682(m, b+12528, b+5696, b+5680, b+5664)
	a = m.M
	Zf = m.ExcPending
	if Zf != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ez
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = wI
	if 1 < uint64(ez+-1) {
		goto gA
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	r7 = float64(0)
	if base.F64_gt(r6, r7)|base.F64_lt(r6, r7) == 1 {
		goto cO
	}
	n = l
	goto g
gu:
	if ic == 0 {
		n = l
		goto g
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = vY
	YY = Fn2487(m, b+5856)
	a = m.M
	if YY == 0 {
		n = l
		goto g
	}
	goto P
Q:
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = wx
	goto gz
R:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ig
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wq
	if base.I32_wrap_i64(ig) != 0 {
		goto gB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = base.F64_convert_i32_u(nG)
	ih = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = ih
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = wr
	Fn1583(m, b+12528, b+5808, bx)
	a = m.M
	Zd = m.ExcPending
	if Zd != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wt
gB:
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wv
	goto Q
a6:
	ie = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ie
	goto R
q:
	wk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = wn
	Fn1683(m, b+12528, b+5776, b+5760)
	a = m.M
	Zc = m.ExcPending
	if Zc != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wp
	goto Q
gw:
	if fl&-129 != 67 {
		goto q
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if wd != 1 {
		goto q
	}
	we = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = we
	wf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = wh
	Fn1086(m, b+12528, b+5744, b+5728)
	a = m.M
	Zb = m.ExcPending
	if Zb != 0 {
		goto a
	}
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wj
	goto Q
gv:
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if v6 != 1 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.F64_gt(cC, float64(-1)) == 0 {
		goto cP
	}
	if base.F64_lt(cC, float64(4.294967296e+09)) == 0 {
		goto cP
	}
	bx = base.I32_trunc_sat_f64_u(cC)
gC:
	if 2147483646 < uint32(bx) {
		goto cQ
	}
	if base.F64_ne(cC, base.F64_convert_i32_u(bx)) != 0 {
		goto cQ
	}
	am6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	nG = base.I32_trunc_sat_f64_u(am6)
	fo = c + nG
	Y7 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(Y7) <= uint32(bx) {
		goto a6
	}
	Y8 = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if uint32(Y8) <= uint32(bx) {
		goto a6
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	aY = *(*int64)(unsafe.Add(a, uint32(c+Y9+bx<<3)))
	if aY == 0 {
		goto a6
	}
	if 18444492273895866367 < uint64(aY) {
		goto gD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aY
	goto R
gx:
	nE = ar << 3
	v5 = int64(*(*uint8)(unsafe.Add(a, uint32(fn+ar+nE&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v5
	am5 = *(*float64)(unsafe.Add(a, uint32(fn+nE+ar&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = am5
	goto cN
gy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = r5
	goto cN
cP:
	if base.F64_gt(cC, float64(0)) != 0 {
		goto gE
	}
	nF = 0
gF:
	bx = nF
	goto gC
gE:
	nF = -1
	goto gF
cQ:
	v7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = wa
	Fn1683(m, b+12528, b+5840, b+5824)
	a = m.M
	Za = m.ExcPending
	if Za != 0 {
		goto a
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wc
	goto Q
gD:
	if aY&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(aY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aY))
	goto R
cO:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if ii == 0 {
		n = l
		goto g
	}
	if ii != 7 {
		goto gG
	}
	am7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(am7) == 0 {
		n = l
		goto g
	}
gG:
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = wM
	Zh = Fn2593(m, b+5632, 94136, 7)
	a = m.M
	if Zh != 0 {
		n = l
		goto g
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = wO
	Zi = Fn2593(m, b+5616, 4392, 5)
	a = m.M
	if Zi != 0 {
		n = l
		goto g
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = wQ
	Zj = Fn2593(m, b+5600, 93024, 12)
	a = m.M
	if Zj == 0 {
		goto gH
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wS
gH:
	wT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = wW
	Fn2612(m, b+13088, b+5584, 67016, 1472624)
	a = m.M
	Zk = m.ExcPending
	if Zk != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = ij
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = w0
	Fn1682(m, b+12528, b+5568, b+5552, b+5536)
	a = m.M
	Zl = m.ExcPending
	if Zl != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cX
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cX
	if 1 < uint64(cX+-1) {
		goto gI
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	r9 = float64(0)
	if base.F64_gt(r8, r9)|base.F64_lt(r8, r9) != 1 {
		goto a7
	}
	n = l
	goto g
gA:
	if ez == 0 {
		n = l
		goto g
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = wK
	Zg = Fn2487(m, b+5648)
	a = m.M
	if Zg == 0 {
		n = l
		goto g
	}
	goto cO
a7:
	if l == 6 {
		goto gJ
	}
	Zn = Fn2579(m, YO+701, l1)
	a = m.M
	Zo = m.ExcPending
	if Zo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(Zn)
gJ:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = T
	im = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = T
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = T
	w5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = xa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = T
	xb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = xe
	Fn846(m, b+12528, b+5504, l1, b+5488, b+5472, b+5456, b+5440, b+5424, b+5408, b+5392, b+5376)
	a = m.M
	Zp = m.ExcPending
	if Zp != 0 {
		goto a
	}
	n = 6
	goto g
gI:
	if cX == 0 {
		goto a7
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = w2
	Zm = Fn2487(m, b+5520)
	a = m.M
	if Zm != 0 {
		n = l
		goto g
	}
	goto a7
fL:
	Zy = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	Zz = 0
	ZA = *(*int32)(unsafe.Add(a, _consts[57]))
	ZB = *(*int32)(unsafe.Add(a, _consts[60]))
	ZC = *(*int32)(unsafe.Add(a, uint32(ZA+ZB+di*24)+8))
	nL = ZC + 8
	fp = Zy
	dk = di
	fq = ce
	goto fM
a2:
	iq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iq
	goto a3
fP:
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint32(as+-1))))
	if ZJ&4 == 0 {
		g = f
		goto c
	}
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ip == 5 {
		g = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ip
	ZK = *(*int32)(unsafe.Add(a, uint32(as+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(ZK)
	goto fR
fQ:
	if aZ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aZ)), float64(2.251799813685248e+15))
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(aZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aZ))
	goto a3
O:
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = xv
	ft = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ft == 72 {
		goto gK
	}
	if ft != 7 {
		goto gL
	}
	anb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fq != base.I32_trunc_sat_f64_u(anb) {
		goto r
	}
	ZQ = int32(*(*uint16)(unsafe.Add(a, uint32(nM)+6)))
	if dk != ZQ {
		goto r
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(as+-5)))
	anc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if ZR != base.I32_trunc_sat_f64_u(anc) {
		goto r
	}
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ZS != ZT {
		goto r
	}
	ZU = int32(*(*uint8)(unsafe.Add(a, uint32(as+-1))))
	if ZU&1 != 0 {
		goto r
	}
	xw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = xx
	ZV = m.G0
	v = ZV - 48
	m.G0 = v
	nN = *(*int32)(unsafe.Add(a, _consts[57]))
	and = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	nO = nN + base.I32_trunc_sat_f64_u(and)
	ZW = *(*int32)(unsafe.Add(a, uint32(nO)+12))
	fu = nN + ZW
	ZX = int32(*(*uint16)(unsafe.Add(a, uint32(nO)+6)))
	if ZX != 0 {
		goto gM
	}
	nP = fu + at*20
	sc = *(*float64)(unsafe.Add(a, uint32(nP)+8))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(nP)+17)))
	if bY != 58 {
		goto gN
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bY
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = sc
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = bY
	is = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = is
	*(*int64)(unsafe.Add(a, uint32(v))) = is
	Fn2591(m, v+32, v)
	a = m.M
	xy = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xz
cR:
	m.G0 = v + 48
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = xC
gO:
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = x6
	nT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if nT != 72 {
		goto gP
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if x7 != 1 {
		goto a8
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.F64_gt(cE, float64(-1)) == 0 {
		goto cS
	}
	if base.F64_lt(cE, float64(4.294967296e+09)) == 0 {
		goto cS
	}
	bz = base.I32_trunc_sat_f64_u(cE)
gQ:
	if 2147483646 < uint32(bz) {
		goto cT
	}
	if base.F64_ne(cE, base.F64_convert_i32_u(bz)) != 0 {
		goto cT
	}
	ang = *(*float64)(unsafe.Add(a, uint32(l4)))
	nV = base.I32_trunc_sat_f64_u(ang)
	fw = c + nV
	Z5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(Z5) <= uint32(bz) {
		goto a9
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	if uint32(Z6) <= uint32(bz) {
		goto a9
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	a1 = *(*int64)(unsafe.Add(a, uint32(c+Z7+bz<<3)))
	if a1 == 0 {
		goto a9
	}
	if 18444492273895866367 < uint64(a1) {
		goto gR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a1
ba:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ix
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yr
	if base.I32_wrap_i64(ix) != 0 {
		goto gS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.F64_convert_i32_u(nV)
	iy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = iy
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = ys
	Fn1583(m, b+12528, b+5056, bz)
	a = m.M
	aab = m.ExcPending
	if aab != 0 {
		goto a
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yu
gS:
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yw
bb:
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = yC
	Fn2612(m, b+12528, b+5040, 67016, 1472696)
	a = m.M
	aac = m.ExcPending
	if aac != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = eA
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = yG
	Fn1682(m, b+12528, b+5024, b+5008, b+4992)
	a = m.M
	aad = m.ExcPending
	if aad != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eC
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yH
	if 1 < uint64(eC+-1) {
		goto gT
	}
	sd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	se = float64(0)
	if base.F64_gt(sd, se)|base.F64_lt(sd, se) == 1 {
		goto cU
	}
	g = f
	goto c
fT:
	if ir == 0 {
		g = f
		goto c
	}
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = xt
	ZP = Fn2487(m, b+5296)
	a = m.M
	if ZP == 0 {
		g = f
		goto c
	}
	goto O
S:
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = x4
	goto gO
T:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iu
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = xX
	if base.I32_wrap_i64(iu) != 0 {
		goto gU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = base.F64_convert_i32_u(nS)
	iv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = iv
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = xY
	Fn1583(m, b+12528, b+5248, by)
	a = m.M
	Z4 = m.ExcPending
	if Z4 != 0 {
		goto a
	}
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = x0
gU:
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = x2
	goto S
bc:
	it = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = it
	goto T
r:
	xR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = xU
	Fn1683(m, b+12528, b+5216, b+5200)
	a = m.M
	Z3 = m.ExcPending
	if Z3 != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xW
	goto S
gL:
	if ft&-129 != 67 {
		goto r
	}
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if xK != 1 {
		goto r
	}
	xL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = xO
	Fn1086(m, b+12528, b+5184, b+5168)
	a = m.M
	Z2 = m.ExcPending
	if Z2 != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xQ
	goto S
gK:
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if xD != 1 {
		goto r
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.F64_gt(cD, float64(-1)) == 0 {
		goto cV
	}
	if base.F64_lt(cD, float64(4.294967296e+09)) == 0 {
		goto cV
	}
	by = base.I32_trunc_sat_f64_u(cD)
gV:
	if 2147483646 < uint32(by) {
		goto cW
	}
	if base.F64_ne(cD, base.F64_convert_i32_u(by)) != 0 {
		goto cW
	}
	anf = *(*float64)(unsafe.Add(a, uint32(l5)))
	nS = base.I32_trunc_sat_f64_u(anf)
	fv = c + nS
	ZY = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(ZY) <= uint32(by) {
		goto bc
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if uint32(ZZ) <= uint32(by) {
		goto bc
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	a0 = *(*int64)(unsafe.Add(a, uint32(c+Z0+by<<3)))
	if a0 == 0 {
		goto bc
	}
	if 18444492273895866367 < uint64(a0) {
		goto gW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a0
	goto T
gM:
	nQ = at << 3
	xA = int64(*(*uint8)(unsafe.Add(a, uint32(fu+at+nQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = xA
	ane = *(*float64)(unsafe.Add(a, uint32(fu+nQ+at&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ane
	goto cR
gN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sc
	goto cR
cV:
	if base.F64_gt(cD, float64(0)) != 0 {
		goto gX
	}
	nR = 0
gY:
	by = nR
	goto gV
gX:
	nR = -1
	goto gY
cW:
	xE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = xH
	Fn1683(m, b+12528, b+5280, b+5264)
	a = m.M
	Z1 = m.ExcPending
	if Z1 != 0 {
		goto a
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xJ
	goto S
gW:
	if a0&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto T
a9:
	iw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iw
	goto ba
a8:
	yl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = yo
	Fn1683(m, b+12528, b+5120, b+5104)
	a = m.M
	aaa = m.ExcPending
	if aaa != 0 {
		goto a
	}
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yq
	goto bb
gP:
	if nT&-129 != 67 {
		goto a8
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if ye != 1 {
		goto a8
	}
	yf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = yi
	Fn1086(m, b+12528, b+5152, b+5136)
	a = m.M
	Z9 = m.ExcPending
	if Z9 != 0 {
		goto a
	}
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yk
	goto bb
cS:
	if base.F64_gt(cE, float64(0)) != 0 {
		goto gZ
	}
	nU = 0
g0:
	bz = nU
	goto gQ
gZ:
	nU = -1
	goto g0
cT:
	x8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = yb
	Fn1683(m, b+12528, b+5088, b+5072)
	a = m.M
	Z8 = m.ExcPending
	if Z8 != 0 {
		goto a
	}
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = yd
	goto bb
gR:
	if a1&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto ba
cU:
	sf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	aaf = base.B2i32(bZ == 0)
	if bZ == 0 {
		goto g1
	}
	if bZ != 7 {
		goto bd
	}
	if base.I32_trunc_sat_f64_u(sf) != 0 {
		goto bd
	}
g1:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if iz == 0 {
		g = f
		goto c
	}
	if iz != 7 {
		goto bd
	}
	anh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(anh) == 0 {
		g = f
		goto c
	}
bd:
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if au|128 != 195 {
		goto e
	}
	ani = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	q = c + base.I32_trunc_sat_f64_u(ani)
	aag = *(*int32)(unsafe.Add(a, uint32(q)))
	switch aag + -4 {
	case 0:
		goto g2
	case 1:
		goto g3
	default:
	case 3:
		goto g4
	case 4:
		goto g5
	case 8:
		goto g6
	case 10:
		goto g7
	case 19:
		goto g8
	}
e:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if i3 != 1 {
		goto g9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	oh = base.B2i32(i2 != 1) | base.F64_ne(eg, eh)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(oh)
	if oh != 0 {
		goto U
	}
	g = f
	goto c
gT:
	if eC == 0 {
		g = f
		goto c
	}
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = yJ
	aae = Fn2487(m, b+4976)
	a = m.M
	if aae == 0 {
		g = f
		goto c
	}
	goto cU
ha:
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = Aj
	aa4 = m.G0
	aA = aa4 - 32
	m.G0 = aA
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	if i4 != 1 {
		goto hb
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	anJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	anK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	ck = base.B2i32(Ak == 1) & base.F64_eq(anJ, anK)
be:
	m.G0 = aA + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if ck != 0 {
		goto hc
	}
	sn = float64(1)
hd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sn
	if ck != 0 {
		goto he
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	anN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aa6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anN))+912)) = uint8(aa6)
he:
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Aq
	g = f
	goto c
hf:
	i0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = i0
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = zX
	i1 = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = i0
	aaZ = Fn2594(m, b+4400, b+4384)
	a = m.M
	if aaZ != 0 {
		goto ha
	}
	goto e
hg:
	iX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = iX
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = zK
	iY = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = iX
	aaV = Fn2594(m, b+4464, b+4448)
	a = m.M
	if aaV == 0 {
		goto e
	}
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = zO
	aaW = m.G0
	az = aaW - 32
	m.G0 = az
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	if iZ != 1 {
		goto hh
	}
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	anE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	anF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	cj = base.B2i32(zP == 1) & base.F64_eq(anE, anF)
bf:
	m.G0 = az + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if cj != 0 {
		goto hi
	}
	sk = float64(1)
hj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sk
	if cj != 0 {
		goto hk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	anI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aaY = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anI))+912)) = uint8(aaY)
hk:
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zV
	g = f
	goto c
cX:
	if bZ == 0 {
		g = f
		goto c
	}
	if bZ != 7 {
		goto hl
	}
	if base.I32_trunc_sat_f64_u(sf) == 0 {
		g = f
		goto c
	}
hl:
	ob = 72
	oc = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	od = int32(*(*uint16)(unsafe.Add(a, uint32(oc<<1)+uint32(_consts[370]))))
	fx = oc * 12
	dl = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[371])))
	aaN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[372])))
	if uint32(aaN) <= uint32(dl) {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[371]))) = dl + od
	aaO = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(aaO+int32(uint32(dl)>>4)))) = uint8(ob)
	bT = dl
hn:
	dm = c + bT
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bT + 16
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(dm))) = oe
	iQ = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = iQ
	iR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = iQ
	Fn2574(m, bT, oe, b+4896)
	a = m.M
	aaQ = m.ExcPending
	if aaQ != 0 {
		goto a
	}
	zE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = zF
	Fn2575(m, bT, 1, b+4880)
	a = m.M
	aaR = m.ExcPending
	if aaR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 2
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = ag
	iS = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = iS
	iT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = iT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = base.F64_convert_i32_u(bT)
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = iU
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = zG
	Fn776(m, b+12528, b+4864, b+4848, b+4832, b+4816)
	a = m.M
	aaS = m.ExcPending
	if aaS != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iW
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = I
	Fn984(m, b+12176, b+4800, b+4784, b+4768, b+4752)
	a = m.M
	aaT = m.ExcPending
	if aaT != 0 {
		goto a
	}
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = zI
	Fn2499(m, b+4736)
	a = m.M
	aaU = m.ExcPending
	if aaU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	if au != 195 {
		goto ho
	}
	aaK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	oa = aaK
hp:
	if oa != 100 {
		goto e
	}
	iO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = iO
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = zD
	iP = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = iO
	aaM = Fn2594(m, b+4960, b+4944)
	a = m.M
	if aaM == 0 {
		goto e
	}
	goto cX
g5:
	if au != 195 {
		goto hq
	}
	aaH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	n9 = aaH
hr:
	if n9 != 99 {
		goto e
	}
	iM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = iM
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = zB
	iN = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = iM
	aaJ = Fn2594(m, b+4928, b+4912)
	a = m.M
	if aaJ != 0 {
		goto cX
	}
	goto e
g6:
	if au != 195 {
		goto hs
	}
	aaB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	n6 = aaB
ht:
	if n6 != 100 {
		goto e
	}
	iJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = iJ
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = zo
	iK = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = iJ
	aaD = Fn2594(m, b+4720, b+4704)
	a = m.M
	if aaD == 0 {
		goto e
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = zs
	aaE = m.G0
	ay = aaE - 32
	m.G0 = ay
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	if iL != 1 {
		goto hu
	}
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	anz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	anA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	ci = base.B2i32(zt == 1) & base.F64_eq(anz, anA)
bg:
	m.G0 = ay + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if ci != 0 {
		goto hv
	}
	sj = float64(1)
hw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sj
	if ci != 0 {
		goto hx
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	anD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aaG = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anD))+912)) = uint8(aaG)
hx:
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zz
	g = f
	goto c
g3:
	if au != 195 {
		goto hy
	}
	aav = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	n3 = aav
hz:
	if n3 != 118 {
		goto e
	}
	iG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = iG
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = zb
	iH = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = iG
	aax = Fn2594(m, b+4656, b+4640)
	a = m.M
	if aax == 0 {
		goto e
	}
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = zf
	aay = m.G0
	ax = aay - 32
	m.G0 = ax
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	if iI != 1 {
		goto hA
	}
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	ant = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	anu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	ch = base.B2i32(zg == 1) & base.F64_eq(ant, anu)
bh:
	m.G0 = ax + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if ch != 0 {
		goto hB
	}
	si = float64(1)
hC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = si
	if ch != 0 {
		goto hD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	anx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aaA = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anx))+912)) = uint8(aaA)
hD:
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = zm
	g = f
	goto c
g7:
	if au != 195 {
		goto hE
	}
	aap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	n0 = aap
hF:
	if n0 != 100 {
		goto e
	}
	iD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = iD
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = yY
	iE = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = iD
	aar = Fn2594(m, b+4592, b+4576)
	a = m.M
	if aar == 0 {
		goto e
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = y2
	aas = m.G0
	aw = aas - 32
	m.G0 = aw
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	if iF != 1 {
		goto hG
	}
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	ano = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	anp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	cg = base.B2i32(y3 == 1) & base.F64_eq(ano, anp)
bi:
	m.G0 = aw + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if cg != 0 {
		goto hH
	}
	sh = float64(1)
hI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sh
	if cg != 0 {
		goto hJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	ans = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aau = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ans))+912)) = uint8(aau)
hJ:
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = y9
	g = f
	goto c
g4:
	if au != 195 {
		goto hK
	}
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	nX = aaj
hL:
	if nX != 99 {
		goto e
	}
	iA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = iA
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = yL
	iB = 4681205389872594944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = iA
	aal = Fn2594(m, b+4528, b+4512)
	a = m.M
	if aal == 0 {
		goto e
	}
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = yP
	aam = m.G0
	av = aam - 32
	m.G0 = av
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	if iC != 1 {
		goto hM
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	anj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	ank = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	cf = base.B2i32(yQ == 1) & base.F64_eq(anj, ank)
bj:
	m.G0 = av + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if cf != 0 {
		goto hN
	}
	sg = float64(1)
hO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sg
	if cf != 0 {
		goto hP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	*(*int64)(unsafe.Add(a, uint32(bS)+904)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	ann = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aao = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ann))+912)) = uint8(aao)
hP:
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yW
	g = f
	goto c
g2:
	if au != 195 {
		goto hQ
	}
	aah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	nW = aah
hR:
	switch nW&65535 + -110 {
	case 0:
		goto hg
	default:
		goto e
	case 6:
		goto hf
	}
hQ:
	aai = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	nW = aai
	goto hR
hK:
	aak = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	nX = aak
	goto hL
hM:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	nZ = base.I32_wrap_i64(iC)
	if nZ&-129 != 67 {
		goto hS
	}
	if nY&-129 == 67 {
		yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = yR
		yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = yS
		yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
		*(*int64)(unsafe.Add(a, uint32(av))) = yT
		yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = yU
		aan = Fn2594(m, av+16, av)
		a = m.M
		cf = aan
		goto bj
	}
hS:
	if nZ != nY {
		cf = 0
		goto bj
	}
	anl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	anm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	cf = base.B2i32(base.I32_trunc_sat_f64_u(anl) == base.I32_trunc_sat_f64_u(anm))
	goto bj
hN:
	sg = float64(0)
	goto hO
hE:
	aaq = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	n0 = aaq
	goto hF
hG:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	n2 = base.I32_wrap_i64(iF)
	if n2&-129 != 67 {
		goto hT
	}
	if n1&-129 == 67 {
		y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
		*(*int64)(unsafe.Add(a, uint32(aw)+24)) = y4
		y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
		*(*int64)(unsafe.Add(a, uint32(aw)+16)) = y5
		y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
		*(*int64)(unsafe.Add(a, uint32(aw))) = y6
		y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = y7
		aat = Fn2594(m, aw+16, aw)
		a = m.M
		cg = aat
		goto bi
	}
hT:
	if n2 != n1 {
		cg = 0
		goto bi
	}
	anq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	anr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	cg = base.B2i32(base.I32_trunc_sat_f64_u(anq) == base.I32_trunc_sat_f64_u(anr))
	goto bi
hH:
	sh = float64(0)
	goto hI
hy:
	aaw = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	n3 = aaw
	goto hz
hA:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
	n5 = base.I32_wrap_i64(iI)
	if n5&-129 != 67 {
		goto hU
	}
	if n4&-129 == 67 {
		zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
		*(*int64)(unsafe.Add(a, uint32(ax)+24)) = zh
		zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
		*(*int64)(unsafe.Add(a, uint32(ax)+16)) = zi
		zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
		*(*int64)(unsafe.Add(a, uint32(ax))) = zj
		zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445])))
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = zk
		aaz = Fn2594(m, ax+16, ax)
		a = m.M
		ch = aaz
		goto bh
	}
hU:
	if n5 != n4 {
		ch = 0
		goto bh
	}
	anv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	anw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	ch = base.B2i32(base.I32_trunc_sat_f64_u(anv) == base.I32_trunc_sat_f64_u(anw))
	goto bh
hB:
	si = float64(0)
	goto hC
hs:
	aaC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	n6 = aaC
	goto ht
hu:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	n8 = base.I32_wrap_i64(iL)
	if n8&-129 != 67 {
		goto hV
	}
	if n7&-129 == 67 {
		zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
		*(*int64)(unsafe.Add(a, uint32(ay)+24)) = zu
		zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
		*(*int64)(unsafe.Add(a, uint32(ay)+16)) = zv
		zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
		*(*int64)(unsafe.Add(a, uint32(ay))) = zw
		zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = zx
		aaF = Fn2594(m, ay+16, ay)
		a = m.M
		ci = aaF
		goto bg
	}
hV:
	if n8 != n7 {
		ci = 0
		goto bg
	}
	anB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	anC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	ci = base.B2i32(base.I32_trunc_sat_f64_u(anB) == base.I32_trunc_sat_f64_u(anC))
	goto bg
hv:
	sj = float64(0)
	goto hw
hq:
	aaI = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	n9 = aaI
	goto hr
ho:
	aaL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	oa = aaL
	goto hp
hm:
	aaP = Fn2503(m, od, ob)
	a = m.M
	bT = aaP
	goto hn
hh:
	of = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	og = base.I32_wrap_i64(iZ)
	if og&-129 != 67 {
		goto hW
	}
	if of&-129 == 67 {
		zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
		*(*int64)(unsafe.Add(a, uint32(az)+24)) = zQ
		zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
		*(*int64)(unsafe.Add(a, uint32(az)+16)) = zR
		zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
		*(*int64)(unsafe.Add(a, uint32(az))) = zS
		zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = zT
		aaX = Fn2594(m, az+16, az)
		a = m.M
		cj = aaX
		goto bf
	}
hW:
	if og != of {
		cj = 0
		goto bf
	}
	anG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	anH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	cj = base.B2i32(base.I32_trunc_sat_f64_u(anG) == base.I32_trunc_sat_f64_u(anH))
	goto bf
hi:
	sk = float64(0)
	goto hj
U:
	if f == 6 {
		goto hX
	}
	aa1 = Fn2579(m, ZF+701, l1)
	a = m.M
	aa2 = m.ExcPending
	if aa2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(aa1)
hX:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = ah
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = z3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = ah
	z4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Af
	Fn846(m, b+12528, b+4304, l1, b+4288, b+4272, b+4256, b+4240, b+4224, b+4208, b+4192, b+4176)
	a = m.M
	aa3 = m.ExcPending
	if aa3 != 0 {
		goto a
	}
	g = 6
	goto c
g9:
	oi = base.I32_wrap_i64(i2)
	oj = base.I32_wrap_i64(i3)
	if oj&-129 != 67 {
		goto hY
	}
	if oi&-129 == 67 {
		goto hZ
	}
hY:
	if oj == oi {
		goto h0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4607182418800017408
	goto U
hZ:
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = z1
	ok = Fn2594(m, b+4336, b+4320)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	if ok != 0 {
		goto h1
	}
	sm = float64(1)
h2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sm
	if ok != 0 {
		g = f
		goto c
	}
	goto U
h0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	aa0 = base.B2i32(base.I32_trunc_sat_f64_u(eg) != base.I32_trunc_sat_f64_u(eh))
	if base.I32_trunc_sat_f64_u(eg) != base.I32_trunc_sat_f64_u(eh) {
		goto h3
	}
	sl = float64(0)
h4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sl
	if base.I32_trunc_sat_f64_u(eg) != base.I32_trunc_sat_f64_u(eh) {
		goto U
	}
	g = f
	goto c
h3:
	sl = float64(1)
	goto h4
h1:
	sm = float64(0)
	goto h2
hb:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	om = base.I32_wrap_i64(i4)
	if om&-129 != 67 {
		goto h5
	}
	if ol&-129 == 67 {
		Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
		*(*int64)(unsafe.Add(a, uint32(aA)+24)) = Al
		Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
		*(*int64)(unsafe.Add(a, uint32(aA)+16)) = Am
		An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
		*(*int64)(unsafe.Add(a, uint32(aA))) = An
		Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = Ao
		aa5 = Fn2594(m, aA+16, aA)
		a = m.M
		ck = aa5
		goto be
	}
h5:
	if om != ol {
		ck = 0
		goto be
	}
	anL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	anM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	ck = base.B2i32(base.I32_trunc_sat_f64_u(anL) == base.I32_trunc_sat_f64_u(anM))
	goto be
hc:
	sn = float64(0)
	goto hd
fr:
	abk = int32(*(*uint16)(unsafe.Add(a, uint32(op))))
	abl = 0
	abm = *(*int32)(unsafe.Add(a, _consts[57]))
	abn = *(*int32)(unsafe.Add(a, _consts[60]))
	abo = *(*int32)(unsafe.Add(a, uint32(abm+abn+dn*24)+8))
	or = 0
	fy = abo + 8
	fz = cl
	dp = dn
	fA = abk
	goto fs
h6:
	Fn2501(m, 42, 67560)
	a = m.M
	ade = m.ExcPending
	if ade != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	fB = c + or
	os = c + fz
	ot = 0
	abq = *(*int32)(unsafe.Add(a, _consts[64]))
	aB = ot
	dq = fy
	P = 0
	fC = ot
h7:
	if dp != 65536 {
		goto h8
	}
	abr = *(*int32)(unsafe.Add(a, uint32(fB)))
	if uint32(abr) <= uint32(aB) {
		goto bk
	}
	abs = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if uint32(abs) <= uint32(aB) {
		goto bk
	}
	abt = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	a2 = *(*int64)(unsafe.Add(a, uint32(c+(fC+abt))))
	if a2 == 0 {
		goto bk
	}
	if 18444492273895866367 < uint64(a2) {
		goto h9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a2
bl:
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = AX
ia:
	abw = int32(*(*uint16)(unsafe.Add(a, uint32(os)+6)))
	if dp == abw {
		goto V
	}
	abx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if abx != 7 {
		goto ib
	}
	aby = *(*int32)(unsafe.Add(a, _consts[63]))
	if aby == abp {
		goto V
	}
ib:
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = A1
	Fn1523(m, b+11504, b+9008, b+8992)
	a = m.M
	abz = m.ExcPending
	if abz != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	if 1 < uint64(jg+-1) {
		goto ic
	}
	so = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	sp = float64(0)
	if base.F64_gt(so, sp)|base.F64_lt(so, sp) == 1 {
		goto V
	}
	Q = P
n:
	oA = dq + 12
	oB = aB + 1
	if fA != oB {
		aB = oB
		dq = oA
		P = Q
		fC = fC + 8
		goto h7
	}
	oC = oA
	jr = Q
	goto fu
bk:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jf
	goto bl
h8:
	fD = c + dq
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(fD+8))))
	if abu&4 == 0 {
		Q = P
		goto n
	}
	je = int64(*(*uint8)(unsafe.Add(a, uint32(fD+9))))
	if je == 5 {
		Q = P
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = je
	abv = *(*int32)(unsafe.Add(a, uint32(fD+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(abv)
	goto ia
h9:
	if a2&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a2))
	goto bl
V:
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = A5
	fE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fE == 72 {
		goto id
	}
	if fE != 7 {
		goto ie
	}
	anQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fz != base.I32_trunc_sat_f64_u(anQ) {
		goto s
	}
	abB = int32(*(*uint16)(unsafe.Add(a, uint32(os)+6)))
	if dp != abB {
		goto s
	}
	fF = c + dq
	abC = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	anR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if abC != base.I32_trunc_sat_f64_u(anR) {
		goto s
	}
	abD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	abE = int32(*(*uint8)(unsafe.Add(a, uint32(fF+9))))
	if abD != abE {
		goto s
	}
	abF = int32(*(*uint8)(unsafe.Add(a, uint32(fF+8))))
	if abF&1 != 0 {
		goto s
	}
	A6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = A7
	abG = m.G0
	w = abG - 48
	m.G0 = w
	ou = *(*int32)(unsafe.Add(a, _consts[57]))
	anS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	ov = ou + base.I32_trunc_sat_f64_u(anS)
	abH = *(*int32)(unsafe.Add(a, uint32(ov)+12))
	fG = ou + abH
	abI = int32(*(*uint16)(unsafe.Add(a, uint32(ov)+6)))
	if abI != 0 {
		goto ig
	}
	ow = fG + aB*20
	sq = *(*float64)(unsafe.Add(a, uint32(ow)+8))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(ow)+17)))
	if b0 != 58 {
		goto ih
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = b0
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = sq
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = b0
	jh = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = jh
	*(*int64)(unsafe.Add(a, uint32(w))) = jh
	Fn2591(m, w+32, w)
	a = m.M
	A8 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A9
cY:
	m.G0 = w + 48
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Bc
ii:
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = BK
	Fn2612(m, b+12528, b+8832, 67016, 1473200)
	a = m.M
	abQ = m.ExcPending
	if abQ != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = eD
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = BO
	Fn1682(m, b+12528, b+8816, b+8800, b+8784)
	a = m.M
	abR = m.ExcPending
	if abR != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cY
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cY
	if 1 < uint64(cY+-1) {
		goto ij
	}
	sr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	ss = float64(0)
	if base.F64_gt(sr, ss)|base.F64_lt(sr, ss) == 1 {
		goto cZ
	}
bm:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eF
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = BR
	if 1 < uint64(eF+-1) {
		goto ik
	}
	su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	sv = float64(0)
	if base.F64_gt(su, sv)|base.F64_lt(su, sv) == 1 {
		goto c0
	}
bn:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(jn+-1) {
		goto il
	}
	sy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	sz = float64(0)
	if base.F64_gt(sy, sz)|base.F64_lt(sy, sz) == 1 {
		goto c1
	}
	Q = P
	goto n
ic:
	if jg == 0 {
		Q = P
		goto n
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = A3
	abA = Fn2487(m, b+8976)
	a = m.M
	if abA == 0 {
		Q = P
		goto n
	}
	goto V
W:
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = BE
	goto ii
X:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = jj
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Bx
	if base.I32_wrap_i64(jj) != 0 {
		goto im
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = base.F64_convert_i32_u(oz)
	jk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = jk
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = By
	Fn1583(m, b+12528, b+8928, bA)
	a = m.M
	abP = m.ExcPending
	if abP != 0 {
		goto a
	}
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = BA
im:
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = BC
	goto W
bo:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ji
	goto X
s:
	Br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = Bu
	Fn1683(m, b+12528, b+8896, b+8880)
	a = m.M
	abO = m.ExcPending
	if abO != 0 {
		goto a
	}
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Bw
	goto W
ie:
	if fE&-129 != 67 {
		goto s
	}
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if Bk != 1 {
		goto s
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = Bo
	Fn1086(m, b+12528, b+8864, b+8848)
	a = m.M
	abN = m.ExcPending
	if abN != 0 {
		goto a
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Bq
	goto W
id:
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if Bd != 1 {
		goto s
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.F64_gt(cF, float64(-1)) == 0 {
		goto c2
	}
	if base.F64_lt(cF, float64(4.294967296e+09)) == 0 {
		goto c2
	}
	bA = base.I32_trunc_sat_f64_u(cF)
in:
	if 2147483646 < uint32(bA) {
		goto c3
	}
	if base.F64_ne(cF, base.F64_convert_i32_u(bA)) != 0 {
		goto c3
	}
	anU = *(*float64)(unsafe.Add(a, uint32(l4)))
	oz = base.I32_trunc_sat_f64_u(anU)
	fH = c + oz
	abJ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if uint32(abJ) <= uint32(bA) {
		goto bo
	}
	abK = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	if uint32(abK) <= uint32(bA) {
		goto bo
	}
	abL = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(c+abL+bA<<3)))
	if a3 == 0 {
		goto bo
	}
	if 18444492273895866367 < uint64(a3) {
		goto io
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a3
	goto X
ig:
	ox = aB << 3
	Ba = int64(*(*uint8)(unsafe.Add(a, uint32(fG+aB+ox&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Ba
	anT = *(*float64)(unsafe.Add(a, uint32(fG+ox+aB&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = anT
	goto cY
ih:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sq
	goto cY
c2:
	if base.F64_gt(cF, float64(0)) != 0 {
		goto ip
	}
	oy = 0
iq:
	bA = oy
	goto in
ip:
	oy = -1
	goto iq
c3:
	Be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = Bh
	Fn1683(m, b+12528, b+8960, b+8944)
	a = m.M
	abM = m.ExcPending
	if abM != 0 {
		goto a
	}
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Bj
	goto W
io:
	if a3&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a3))
	goto X
cZ:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(jm == 0) == 0 {
		goto ir
	}
	st = float64(0)
is:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = st
	goto bm
ij:
	if cY == 0 {
		goto bm
	}
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = BQ
	abS = Fn2487(m, b+8768)
	a = m.M
	if abS == 0 {
		goto bm
	}
	goto cZ
ir:
	anV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	st = base.F64_convert_i32_u(base.B2i32(jm != 7) | base.B2i32(base.I32_trunc_sat_f64_u(anV) != 0))
	goto is
c0:
	BU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = BX
	Fn2612(m, b+12528, b+8736, 67016, 1473272)
	a = m.M
	abU = m.ExcPending
	if abU != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = eG
	BY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = B1
	Fn1682(m, b+12528, b+8720, b+8704, b+8688)
	a = m.M
	abV = m.ExcPending
	if abV != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eI
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = B2
	if 1 < uint64(eI+-1) {
		goto it
	}
	sw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	sx = float64(0)
	fI = base.F64_gt(sw, sx) | base.F64_lt(sw, sx) ^ 1
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(fI)
	goto bn
ik:
	if eF == 0 {
		goto bn
	}
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = BT
	abT = Fn2487(m, b+8752)
	a = m.M
	if abT == 0 {
		goto bn
	}
	goto c0
it:
	if base.B2i32(eI == 0) != 0 {
		fI = 1
		goto c4
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = B4
	abW = Fn2487(m, b+8672)
	a = m.M
	fI = base.B2i32(abW == 0)
	goto c4
c1:
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = B8
	abY = Fn2593(m, b+8640, 94352, 8)
	a = m.M
	if abY == 0 {
		goto iu
	}
	abZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if abZ == 0 {
		goto h6
	}
	jo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = jo
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = jp
	B9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = Ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = B9
	Fn1531(m, b+12528, b+8624, 94352, b+8608, 1214072, 1)
	a = m.M
	ab0 = m.ExcPending
	if ab0 != 0 {
		goto a
	}
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Cc
	Q = P
	goto n
il:
	if jn == 0 {
		Q = P
		goto n
	}
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = B6
	abX = Fn2487(m, b+8656)
	a = m.M
	if abX == 0 {
		Q = P
		goto n
	}
	goto c1
iu:
	if P == 6 {
		goto iv
	}
	ab1 = Fn2579(m, abq+701, l1)
	a = m.M
	ab2 = m.ExcPending
	if ab2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ab1)
iv:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = U
	jq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = U
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = U
	Cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = Ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = U
	Cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = Co
	Fn846(m, b+12528, b+8592, l1, b+8576, b+8560, b+8544, b+8528, b+8512, b+8496, b+8480, b+8464)
	a = m.M
	ab3 = m.ExcPending
	if ab3 != 0 {
		goto a
	}
	Q = 6
	goto n
fv:
	acc = int32(*(*uint16)(unsafe.Add(a, uint32(oD))))
	acd = 0
	ace = *(*int32)(unsafe.Add(a, _consts[57]))
	acf = *(*int32)(unsafe.Add(a, _consts[60]))
	acg = *(*int32)(unsafe.Add(a, uint32(ace+acf+dr*24)+8))
	oE = acg + 8
	fJ = cm
	fK = acc
	dt = dr
	goto fw
iw:
	Fn2501(m, 42, 67560)
	a = m.M
	add = m.ExcPending
	if add != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ju
	goto aZ
fy:
	acn = int32(*(*uint8)(unsafe.Add(a, uint32(aC+-1))))
	if acn&4 == 0 {
		V = R
		goto m
	}
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if jt == 5 {
		V = R
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jt
	aco = *(*int32)(unsafe.Add(a, uint32(aC+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(aco)
	goto fA
fz:
	if a4&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a4))
	goto aZ
N:
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CF
	fN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fN == 72 {
		goto ix
	}
	if fN != 7 {
		goto iy
	}
	anZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fJ != base.I32_trunc_sat_f64_u(anZ) {
		goto t
	}
	acu = int32(*(*uint16)(unsafe.Add(a, uint32(oG)+6)))
	if dt != acu {
		goto t
	}
	acv = *(*int32)(unsafe.Add(a, uint32(aC+-5)))
	an0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if acv != base.I32_trunc_sat_f64_u(an0) {
		goto t
	}
	acw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	acx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if acw != acx {
		goto t
	}
	acy = int32(*(*uint8)(unsafe.Add(a, uint32(aC+-1))))
	if acy&1 != 0 {
		goto t
	}
	CG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = CH
	acz = m.G0
	x = acz - 48
	m.G0 = x
	oH = *(*int32)(unsafe.Add(a, _consts[57]))
	an1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	oI = oH + base.I32_trunc_sat_f64_u(an1)
	acA = *(*int32)(unsafe.Add(a, uint32(oI)+12))
	fO = oH + acA
	acB = int32(*(*uint16)(unsafe.Add(a, uint32(oI)+6)))
	if acB != 0 {
		goto iz
	}
	oJ = fO + aD*20
	sC = *(*float64)(unsafe.Add(a, uint32(oJ)+8))
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(oJ)+17)))
	if b1 != 58 {
		goto iA
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b1
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = sC
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = b1
	jw = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = jw
	*(*int64)(unsafe.Add(a, uint32(x))) = jw
	Fn2591(m, x+32, x)
	a = m.M
	CI = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = CJ
c5:
	m.G0 = x + 48
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = CM
iB:
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Dg
	oN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if oN != 72 {
		goto iC
	}
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if Dh != 1 {
		goto bp
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_gt(cH, float64(-1)) == 0 {
		goto c6
	}
	if base.F64_lt(cH, float64(4.294967296e+09)) == 0 {
		goto c6
	}
	bC = base.I32_trunc_sat_f64_u(cH)
iD:
	if 2147483646 < uint32(bC) {
		goto c7
	}
	if base.F64_ne(cH, base.F64_convert_i32_u(bC)) != 0 {
		goto c7
	}
	an4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	oP = base.I32_trunc_sat_f64_u(an4)
	fQ = c + oP
	acJ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if uint32(acJ) <= uint32(bC) {
		goto bq
	}
	acK = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if uint32(acK) <= uint32(bC) {
		goto bq
	}
	acL = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	a6 = *(*int64)(unsafe.Add(a, uint32(c+acL+bC<<3)))
	if a6 == 0 {
		goto bq
	}
	if 18444492273895866367 < uint64(a6) {
		goto iE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a6
br:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = jB
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = DB
	if base.I32_wrap_i64(jB) != 0 {
		goto iF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = base.F64_convert_i32_u(oP)
	jC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = jC
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = DC
	Fn1583(m, b+12528, b+8144, bC)
	a = m.M
	acP = m.ExcPending
	if acP != 0 {
		goto a
	}
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = DE
iF:
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = DG
bs:
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = DM
	Fn2612(m, b+12528, b+8128, 67016, 1473344)
	a = m.M
	acQ = m.ExcPending
	if acQ != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = eJ
	DN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = DQ
	Fn1682(m, b+12528, b+8112, b+8096, b+8080)
	a = m.M
	acR = m.ExcPending
	if acR != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cZ
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cZ
	if 1 < uint64(cZ+-1) {
		goto iG
	}
	sD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	sE = float64(0)
	if base.F64_gt(sD, sE)|base.F64_lt(sD, sE) == 1 {
		goto c8
	}
bt:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eL
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = DX
	if 1 < uint64(eL+-1) {
		goto iH
	}
	sH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	sI = float64(0)
	if base.F64_gt(sH, sI)|base.F64_lt(sH, sI) == 1 {
		goto c9
	}
bu:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if 1 < uint64(jI+-1) {
		goto iI
	}
	sL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	sM = float64(0)
	if base.F64_gt(sL, sM)|base.F64_lt(sL, sM) == 1 {
		goto da
	}
	V = R
	goto m
fC:
	if jv == 0 {
		V = R
		goto m
	}
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = CD
	act = Fn2487(m, b+8384)
	a = m.M
	if act == 0 {
		V = R
		goto m
	}
	goto N
Y:
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = De
	goto iB
Z:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = jy
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = C7
	if base.I32_wrap_i64(jy) != 0 {
		goto iJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = base.F64_convert_i32_u(oM)
	jz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = jz
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = C8
	Fn1583(m, b+12528, b+8336, bB)
	a = m.M
	acI = m.ExcPending
	if acI != 0 {
		goto a
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Da
iJ:
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Dc
	goto Y
bv:
	jx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jx
	goto Z
t:
	C1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = C4
	Fn1683(m, b+12528, b+8304, b+8288)
	a = m.M
	acH = m.ExcPending
	if acH != 0 {
		goto a
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = C6
	goto Y
iy:
	if fN&-129 != 67 {
		goto t
	}
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if CU != 1 {
		goto t
	}
	CV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = CY
	Fn1086(m, b+12528, b+8272, b+8256)
	a = m.M
	acG = m.ExcPending
	if acG != 0 {
		goto a
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = C0
	goto Y
ix:
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if CN != 1 {
		goto t
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_gt(cG, float64(-1)) == 0 {
		goto db
	}
	if base.F64_lt(cG, float64(4.294967296e+09)) == 0 {
		goto db
	}
	bB = base.I32_trunc_sat_f64_u(cG)
iK:
	if 2147483646 < uint32(bB) {
		goto dc
	}
	if base.F64_ne(cG, base.F64_convert_i32_u(bB)) != 0 {
		goto dc
	}
	an3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	oM = base.I32_trunc_sat_f64_u(an3)
	fP = c + oM
	acC = *(*int32)(unsafe.Add(a, uint32(fP)))
	if uint32(acC) <= uint32(bB) {
		goto bv
	}
	acD = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	if uint32(acD) <= uint32(bB) {
		goto bv
	}
	acE = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	a5 = *(*int64)(unsafe.Add(a, uint32(c+acE+bB<<3)))
	if a5 == 0 {
		goto bv
	}
	if 18444492273895866367 < uint64(a5) {
		goto iL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a5
	goto Z
iz:
	oK = aD << 3
	CK = int64(*(*uint8)(unsafe.Add(a, uint32(fO+aD+oK&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = CK
	an2 = *(*float64)(unsafe.Add(a, uint32(fO+oK+aD&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = an2
	goto c5
iA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sC
	goto c5
db:
	if base.F64_gt(cG, float64(0)) != 0 {
		goto iM
	}
	oL = 0
iN:
	bB = oL
	goto iK
iM:
	oL = -1
	goto iN
dc:
	CO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = CR
	Fn1683(m, b+12528, b+8368, b+8352)
	a = m.M
	acF = m.ExcPending
	if acF != 0 {
		goto a
	}
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = CT
	goto Y
iL:
	if a5&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a5))
	goto Z
bq:
	jA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jA
	goto br
bp:
	Dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = Dy
	Fn1683(m, b+12528, b+8208, b+8192)
	a = m.M
	acO = m.ExcPending
	if acO != 0 {
		goto a
	}
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = DA
	goto bs
iC:
	if oN&-129 != 67 {
		goto bp
	}
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if Do != 1 {
		goto bp
	}
	Dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = Ds
	Fn1086(m, b+12528, b+8240, b+8224)
	a = m.M
	acN = m.ExcPending
	if acN != 0 {
		goto a
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Du
	goto bs
c6:
	if base.F64_gt(cH, float64(0)) != 0 {
		goto iO
	}
	oO = 0
iP:
	bC = oO
	goto iD
iO:
	oO = -1
	goto iP
c7:
	Di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = Dl
	Fn1683(m, b+12528, b+8176, b+8160)
	a = m.M
	acM = m.ExcPending
	if acM != 0 {
		goto a
	}
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Dn
	goto bs
iE:
	if a6&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a6))
	goto br
c8:
	sF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	sG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if jF != 1 {
		goto iQ
	}
	du = base.B2i32(jE != 1) | base.F64_ne(sF, sG)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(du)
	goto bt
iG:
	if cZ == 0 {
		goto bt
	}
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = DS
	acS = Fn2487(m, b+8064)
	a = m.M
	if acS == 0 {
		goto bt
	}
	goto c8
iQ:
	oQ = base.I32_wrap_i64(jE)
	oR = base.I32_wrap_i64(jF)
	if oR&-129 != 67 {
		goto iR
	}
	if oQ&-129 == 67 {
		DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = DT
		DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = DU
		DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = DV
		DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = DW
		acT = Fn2594(m, b+8048, b+8032)
		a = m.M
		du = base.B2i32(acT == 0)
		goto bw
	}
iR:
	if oR != oQ {
		du = 1
		goto bw
	}
	du = base.B2i32(base.I32_trunc_sat_f64_u(sF) != base.I32_trunc_sat_f64_u(sG))
	goto bw
c9:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(jG == 0) == 0 {
		goto iS
	}
	ei = float64(0)
iT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ei
	sJ = float64(0)
	if base.F64_gt(ei, sJ)|base.F64_lt(ei, sJ) != 0 {
		goto iU
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(jH == 0) == 0 {
		goto iV
	}
	sK = float64(0)
iW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = sK
iU:
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = D1
	goto bu
iH:
	if eL == 0 {
		goto bu
	}
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = DZ
	acU = Fn2487(m, b+8016)
	a = m.M
	if acU == 0 {
		goto bu
	}
	goto c9
iS:
	an5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ei = base.F64_convert_i32_u(base.B2i32(jG != 7) | base.B2i32(base.I32_trunc_sat_f64_u(an5) != 0))
	goto iT
iV:
	an6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	sK = base.F64_convert_i32_u(base.B2i32(jH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(an6) != 0))
	goto iW
da:
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = D5
	acW = Fn2593(m, b+7984, 94352, 8)
	a = m.M
	if acW == 0 {
		goto iX
	}
	sN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	sO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if jK != 1 {
		goto iY
	}
	if jJ != 1 {
		goto J
	}
	if base.F64_ne(sN, sO) != 0 {
		goto J
	}
bx:
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Ea
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eM
	Eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Ec
	if 1 < uint64(eM+-1) {
		goto iZ
	}
	sP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	sQ = float64(0)
	if base.F64_gt(sP, sQ)|base.F64_lt(sP, sQ) == 1 {
		goto dd
	}
by:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eN
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = En
	if 1 < uint64(eN+-1) {
		goto i0
	}
	sR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	sS = float64(0)
	if base.F64_gt(sR, sS)|base.F64_lt(sR, sS) == 1 {
		goto de
	}
bz:
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if ac8 == 0 {
		goto iw
	}
	Eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Et
	Fn1531(m, b+12528, b+7872, 94352, b+7856, 1214144, 1)
	a = m.M
	ac9 = m.ExcPending
	if ac9 != 0 {
		goto a
	}
	V = R
	goto m
iI:
	if jI == 0 {
		V = R
		goto m
	}
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = D3
	acV = Fn2487(m, b+8000)
	a = m.M
	if acV == 0 {
		V = R
		goto m
	}
	goto da
iX:
	if R == 6 {
		goto i1
	}
	ada = Fn2579(m, acj+701, l1)
	a = m.M
	adb = m.ExcPending
	if adb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ada)
i1:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = ai
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = ai
	Ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = EH
	Fn846(m, b+12528, b+7840, l1, b+7824, b+7808, b+7792, b+7776, b+7760, b+7744, b+7728, b+7712)
	a = m.M
	adc = m.ExcPending
	if adc != 0 {
		goto a
	}
	V = 6
	goto m
J:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(l1)
	acY = 2
	*(*uint8)(unsafe.Add(a, uint32(oF)+912)) = uint8(acY)
	*(*int64)(unsafe.Add(a, uint32(oF)+904)) = 4607182418800017408
	goto bx
iY:
	oS = base.I32_wrap_i64(jJ)
	oT = base.I32_wrap_i64(jK)
	if oT&-129 != 67 {
		goto i2
	}
	if oS&-129 == 67 {
		goto i3
	}
i2:
	if oT != oS {
		goto J
	}
	if base.I32_trunc_sat_f64_u(sN) != base.I32_trunc_sat_f64_u(sO) {
		goto J
	}
	goto bx
i3:
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = D9
	acX = Fn2594(m, b+7968, b+7952)
	a = m.M
	if acX != 0 {
		goto bx
	}
	goto J
dd:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if oU != 33 {
		goto i4
	}
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = Eg
	ac0 = 0
	ac1 = m.G0
	h = ac1 - 48
	m.G0 = h
	oV = *(*int32)(unsafe.Add(a, _consts[57]))
	an7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	fR = oV + base.I32_trunc_sat_f64_u(an7)
	ac2 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if ac2 == ac0 {
		goto i5
	}
	ac3 = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if ac3 != 0 {
		goto i6
	}
i5:
	jL = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = jL
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = jL
aa:
	jN = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jN
	Eh = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Eh
	oW = base.I32_wrap_i64(jN)
	if oW == 33 {
		goto i7
	}
	if oW != 6 {
		goto i8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = 4665034322607079424
df:
	m.G0 = h + 48
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = El
	ac5 = Fn2593(m, b+7904, 7560, 8)
	a = m.M
	oX = base.B2i32(ac5 == 0)
i9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(oX)
	jO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = jO
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Em
	goto by
iZ:
	if eM == 0 {
		goto by
	}
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = Ee
	acZ = Fn2487(m, b+7936)
	a = m.M
	if acZ == 0 {
		goto by
	}
	goto dd
i4:
	oX = base.B2i32(oU != 6)
	goto i9
i6:
	ac4 = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(oV+ac4)))
	if a7 == 0 {
		jM = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = jM
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = jM
		goto aa
	}
	if !(18444492273895866367 < uint64(a7)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = a7
		goto aa
	}
	if a7&4398046511104 != 0 {
		Fn2482(m, h+32, a7)
		a = m.M
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(a7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a7))
	goto aa
i8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = 4665051914793123840
	goto df
i7:
	Ei = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Ej
	Fn1283(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = 195
	an8 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an8))
	goto df
de:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	ac7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if ac7 != 5 {
		goto ja
	}
	sT = float64(0)
jb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = sT
	goto bz
i0:
	if eN == 0 {
		goto bz
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = Ep
	ac6 = Fn2487(m, b+7888)
	a = m.M
	if ac6 == 0 {
		goto bz
	}
	goto de
ja:
	sT = float64(1)
	goto jb
fd:
	ado = int32(*(*uint16)(unsafe.Add(a, uint32(o0))))
	adp = 0
	adq = *(*int32)(unsafe.Add(a, _consts[57]))
	adr = *(*int32)(unsafe.Add(a, _consts[60]))
	ads = *(*int32)(unsafe.Add(a, uint32(adq+adr+dv*24)+8))
	o2 = 0
	fS = ads + 8
	fT = cn
	dx = dv
	fU = ado
	goto fe
ff:
	fV = c + o2
	o3 = c + fT
	o4 = 0
	adu = *(*int32)(unsafe.Add(a, _consts[64]))
	aE = o4
	dy = fS
	J = 0
	fW = o4
jc:
	if dx != 65536 {
		goto jd
	}
	adv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if uint32(adv) <= uint32(aE) {
		goto bA
	}
	adw = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	if uint32(adw) <= uint32(aE) {
		goto bA
	}
	adx = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	a8 = *(*int64)(unsafe.Add(a, uint32(c+(fW+adx))))
	if a8 == 0 {
		goto bA
	}
	if 18444492273895866367 < uint64(a8) {
		goto je
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a8
bB:
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ES
jf:
	adA = int32(*(*uint16)(unsafe.Add(a, uint32(o3)+6)))
	if dx == adA {
		goto ab
	}
	adB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if adB != 7 {
		goto jg
	}
	adC = *(*int32)(unsafe.Add(a, _consts[63]))
	if adC == adt {
		goto ab
	}
jg:
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = EW
	Fn1523(m, b+11872, b+10640, b+10624)
	a = m.M
	adD = m.ExcPending
	if adD != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	if 1 < uint64(jW+-1) {
		goto jh
	}
	sU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	sV = float64(0)
	if base.F64_gt(sU, sV)|base.F64_lt(sU, sV) == 1 {
		goto ab
	}
	K = J
l:
	pb = dy + 12
	pc = aE + 1
	if fU != pc {
		aE = pc
		dy = pb
		J = K
		fW = fW + 8
		goto jc
	}
	pd = pb
	j7 = K
	goto fg
bA:
	jV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jV
	goto bB
jd:
	fX = c + dy
	ady = int32(*(*uint8)(unsafe.Add(a, uint32(fX+8))))
	if ady&4 == 0 {
		K = J
		goto l
	}
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(fX+9))))
	if jU == 5 {
		K = J
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jU
	adz = *(*int32)(unsafe.Add(a, uint32(fX+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(adz)
	goto jf
je:
	if a8&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a8))
	goto bB
ab:
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E0
	fY = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fY == 72 {
		goto ji
	}
	if fY != 7 {
		goto jj
	}
	aob = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fT != base.I32_trunc_sat_f64_u(aob) {
		goto u
	}
	adF = int32(*(*uint16)(unsafe.Add(a, uint32(o3)+6)))
	if dx != adF {
		goto u
	}
	fZ = c + dy
	adG = *(*int32)(unsafe.Add(a, uint32(fZ+4)))
	aoc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if adG != base.I32_trunc_sat_f64_u(aoc) {
		goto u
	}
	adH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+9))))
	if adH != adI {
		goto u
	}
	adJ = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+8))))
	if adJ&1 != 0 {
		goto u
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = E2
	adK = m.G0
	y = adK - 48
	m.G0 = y
	o5 = *(*int32)(unsafe.Add(a, _consts[57]))
	aod = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	o6 = o5 + base.I32_trunc_sat_f64_u(aod)
	adL = *(*int32)(unsafe.Add(a, uint32(o6)+12))
	f0 = o5 + adL
	adM = int32(*(*uint16)(unsafe.Add(a, uint32(o6)+6)))
	if adM != 0 {
		goto jk
	}
	o7 = f0 + aE*20
	sW = *(*float64)(unsafe.Add(a, uint32(o7)+8))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(o7)+17)))
	if b2 != 58 {
		goto jl
	}
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b2
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = sW
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = b2
	jX = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = jX
	*(*int64)(unsafe.Add(a, uint32(y))) = jX
	Fn2591(m, y+32, y)
	a = m.M
	E3 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = E4
dg:
	m.G0 = y + 48
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = E7
jm:
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = FF
	Fn2612(m, b+12528, b+10464, 67016, 1472984)
	a = m.M
	adU = m.ExcPending
	if adU != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = eO
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = FJ
	Fn1682(m, b+12528, b+10448, b+10432, b+10416)
	a = m.M
	adV = m.ExcPending
	if adV != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c0
	if 1 < uint64(c0+-1) {
		goto jn
	}
	sX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	sY = float64(0)
	if base.F64_gt(sX, sY)|base.F64_lt(sX, sY) == 1 {
		goto dh
	}
bC:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eQ
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = FM
	if 1 < uint64(eQ+-1) {
		goto jo
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	s1 = float64(0)
	if base.F64_gt(s0, s1)|base.F64_lt(s0, s1) == 1 {
		goto di
	}
bD:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(j5+-1) {
		goto jp
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	s5 = float64(0)
	if base.F64_gt(s4, s5)|base.F64_lt(s4, s5) == 1 {
		goto dj
	}
	K = J
	goto l
jh:
	if jW == 0 {
		K = J
		goto l
	}
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = EY
	adE = Fn2487(m, b+10608)
	a = m.M
	if adE == 0 {
		K = J
		goto l
	}
	goto ab
ac:
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Fz
	goto jm
ad:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = jZ
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Fs
	if base.I32_wrap_i64(jZ) != 0 {
		goto jq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = base.F64_convert_i32_u(pa)
	j0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = j0
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = Ft
	Fn1583(m, b+12528, b+10560, bD)
	a = m.M
	adT = m.ExcPending
	if adT != 0 {
		goto a
	}
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Fv
jq:
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fx
	goto ac
bE:
	jY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jY
	goto ad
u:
	Fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = Fp
	Fn1683(m, b+12528, b+10528, b+10512)
	a = m.M
	adS = m.ExcPending
	if adS != 0 {
		goto a
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fr
	goto ac
jj:
	if fY&-129 != 67 {
		goto u
	}
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if Ff != 1 {
		goto u
	}
	Fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = Fj
	Fn1086(m, b+12528, b+10496, b+10480)
	a = m.M
	adR = m.ExcPending
	if adR != 0 {
		goto a
	}
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fl
	goto ac
ji:
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if E8 != 1 {
		goto u
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_gt(cI, float64(-1)) == 0 {
		goto dk
	}
	if base.F64_lt(cI, float64(4.294967296e+09)) == 0 {
		goto dk
	}
	bD = base.I32_trunc_sat_f64_u(cI)
jr:
	if 2147483646 < uint32(bD) {
		goto dl
	}
	if base.F64_ne(cI, base.F64_convert_i32_u(bD)) != 0 {
		goto dl
	}
	aof = *(*float64)(unsafe.Add(a, uint32(l4)))
	pa = base.I32_trunc_sat_f64_u(aof)
	f1 = c + pa
	adN = *(*int32)(unsafe.Add(a, uint32(f1)))
	if uint32(adN) <= uint32(bD) {
		goto bE
	}
	adO = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	if uint32(adO) <= uint32(bD) {
		goto bE
	}
	adP = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	a9 = *(*int64)(unsafe.Add(a, uint32(c+adP+bD<<3)))
	if a9 == 0 {
		goto bE
	}
	if 18444492273895866367 < uint64(a9) {
		goto js
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a9
	goto ad
jk:
	o8 = aE << 3
	E5 = int64(*(*uint8)(unsafe.Add(a, uint32(f0+aE+o8&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = E5
	aoe = *(*float64)(unsafe.Add(a, uint32(f0+o8+aE&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aoe
	goto dg
jl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sW
	goto dg
dk:
	if base.F64_gt(cI, float64(0)) != 0 {
		goto jt
	}
	o9 = 0
ju:
	bD = o9
	goto jr
jt:
	o9 = -1
	goto ju
dl:
	E9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = Fc
	Fn1683(m, b+12528, b+10592, b+10576)
	a = m.M
	adQ = m.ExcPending
	if adQ != 0 {
		goto a
	}
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fe
	goto ac
js:
	if a9&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(a9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a9))
	goto ad
dh:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.B2i32(j2 == 0) == 0 {
		goto jv
	}
	sZ = float64(0)
jw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sZ
	goto bC
jn:
	if c0 == 0 {
		goto bC
	}
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = FL
	adW = Fn2487(m, b+10400)
	a = m.M
	if adW == 0 {
		goto bC
	}
	goto dh
jv:
	aog = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	sZ = base.F64_convert_i32_u(base.B2i32(j2 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aog) != 0))
	goto jw
di:
	FP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = FS
	Fn2612(m, b+13024, b+10368, 67016, 1473056)
	a = m.M
	adY = m.ExcPending
	if adY != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = j3
	FT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	FU = *(*int64)(unsafe.Add(a, uint32(l5)))
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = FW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = FU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = FT
	Fn1682(m, b+12528, b+10352, b+10336, b+10320)
	a = m.M
	adZ = m.ExcPending
	if adZ != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eR
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = FX
	if 1 < uint64(eR+-1) {
		goto jx
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	s3 = float64(0)
	f2 = base.F64_gt(s2, s3) | base.F64_lt(s2, s3) ^ 1
dm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(f2)
	goto bD
jo:
	if eQ == 0 {
		goto bD
	}
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = FO
	adX = Fn2487(m, b+10384)
	a = m.M
	if adX == 0 {
		goto bD
	}
	goto di
jx:
	if base.B2i32(eR == 0) != 0 {
		f2 = 1
		goto dm
	}
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = FZ
	ad0 = Fn2487(m, b+10304)
	a = m.M
	f2 = base.B2i32(ad0 == 0)
	goto dm
dj:
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = F3
	ad2 = Fn2593(m, b+10272, 4392, 5)
	a = m.M
	if ad2 != 0 {
		K = J
		goto l
	}
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = F5
	ad3 = Fn2593(m, b+10256, 69488, 8)
	a = m.M
	if ad3 != 0 {
		K = J
		goto l
	}
	if J == 6 {
		goto jy
	}
	ad4 = Fn2579(m, adu+701, l1)
	a = m.M
	ad5 = m.ExcPending
	if ad5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ad4)
jy:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = W
	j6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = W
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = F7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = W
	F8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = Gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = W
	Ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = Gh
	Fn846(m, b+12528, b+10240, l1, b+10224, b+10208, b+10192, b+10176, b+10160, b+10144, b+10128, b+10112)
	a = m.M
	ad6 = m.ExcPending
	if ad6 != 0 {
		goto a
	}
	K = 6
	goto l
jp:
	if j5 == 0 {
		K = J
		goto l
	}
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = F1
	ad1 = Fn2487(m, b+10288)
	a = m.M
	if ad1 == 0 {
		K = J
		goto l
	}
	goto dj
fh:
	aef = int32(*(*uint16)(unsafe.Add(a, uint32(pe))))
	aeg = 0
	aeh = *(*int32)(unsafe.Add(a, _consts[57]))
	aei = *(*int32)(unsafe.Add(a, _consts[60]))
	aej = *(*int32)(unsafe.Add(a, uint32(aeh+aei+dz*24)+8))
	pf = aej + 8
	f3 = co
	f4 = aef
	dB = dz
	goto fi
aU:
	ka = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ka
	goto aV
fl:
	aeq = int32(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
	if aeq&4 == 0 {
		k = j
		goto d
	}
	j9 = int64(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if j9 == 5 {
		k = j
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j9
	aer = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(aer)
	goto fn
fm:
	if ba&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ba)), float64(2.251799813685248e+15))
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(ba)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ba))
	goto aV
M:
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Gy
	f7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if f7 == 72 {
		goto jz
	}
	if f7 != 7 {
		goto jA
	}
	aok = *(*float64)(unsafe.Add(a, uint32(l5)))
	if f3 != base.I32_trunc_sat_f64_u(aok) {
		goto v
	}
	aex = int32(*(*uint16)(unsafe.Add(a, uint32(pg)+6)))
	if dB != aex {
		goto v
	}
	aey = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	aol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aey != base.I32_trunc_sat_f64_u(aol) {
		goto v
	}
	aez = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	aeA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aez != aeA {
		goto v
	}
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
	if aeB&1 != 0 {
		goto v
	}
	Gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = Gz
	GA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = GA
	aeC = m.G0
	z = aeC - 48
	m.G0 = z
	ph = *(*int32)(unsafe.Add(a, _consts[57]))
	aom = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	pi = ph + base.I32_trunc_sat_f64_u(aom)
	aeD = *(*int32)(unsafe.Add(a, uint32(pi)+12))
	f8 = ph + aeD
	aeE = int32(*(*uint16)(unsafe.Add(a, uint32(pi)+6)))
	if aeE != 0 {
		goto jB
	}
	pj = f8 + aG*20
	s9 = *(*float64)(unsafe.Add(a, uint32(pj)+8))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(pj)+17)))
	if b3 != 58 {
		goto jC
	}
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b3
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = s9
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = b3
	kc = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = kc
	*(*int64)(unsafe.Add(a, uint32(z))) = kc
	Fn2591(m, z+32, z)
	a = m.M
	GB = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = GC
dn:
	m.G0 = z + 48
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = GF
jD:
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Ha
	pn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if pn != 72 {
		goto jE
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Hb != 1 {
		goto bF
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_gt(cK, float64(-1)) == 0 {
		goto do
	}
	if base.F64_lt(cK, float64(4.294967296e+09)) == 0 {
		goto do
	}
	bF = base.I32_trunc_sat_f64_u(cK)
jF:
	if 2147483646 < uint32(bF) {
		goto dp
	}
	if base.F64_ne(cK, base.F64_convert_i32_u(bF)) != 0 {
		goto dp
	}
	aop = *(*float64)(unsafe.Add(a, uint32(l4)))
	pp = base.I32_trunc_sat_f64_u(aop)
	ga = c + pp
	aeM = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(aeM) <= uint32(bF) {
		goto bG
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(aeN) <= uint32(bF) {
		goto bG
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bc = *(*int64)(unsafe.Add(a, uint32(c+aeO+bF<<3)))
	if bc == 0 {
		goto bG
	}
	if 18444492273895866367 < uint64(bc) {
		goto jG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bc
bH:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kh
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Hv
	if base.I32_wrap_i64(kh) != 0 {
		goto jH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = base.F64_convert_i32_u(pp)
	ki = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = ki
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = Hw
	Fn1583(m, b+12528, b+9792, bF)
	a = m.M
	aeS = m.ExcPending
	if aeS != 0 {
		goto a
	}
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Hy
jH:
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hz
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = HA
bI:
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = HB
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = HG
	Fn2612(m, b+12528, b+9776, 67016, 1473128)
	a = m.M
	aeT = m.ExcPending
	if aeT != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = eS
	HH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = HK
	Fn1682(m, b+12528, b+9760, b+9744, b+9728)
	a = m.M
	aeU = m.ExcPending
	if aeU != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c1
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c1
	if 1 < uint64(c1+-1) {
		goto jI
	}
	ta = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	tb = float64(0)
	if base.F64_gt(ta, tb)|base.F64_lt(ta, tb) == 1 {
		goto dq
	}
bJ:
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(km+-1) {
		goto jJ
	}
	te = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	tf = float64(0)
	if base.F64_gt(te, tf)|base.F64_lt(te, tf) == 1 {
		goto dr
	}
	k = j
	goto d
fp:
	if kb == 0 {
		k = j
		goto d
	}
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = Gv
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = Gw
	aew = Fn2487(m, b+10032)
	a = m.M
	if aew == 0 {
		k = j
		goto d
	}
	goto M
ae:
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = G8
	goto jD
af:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ke
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G1
	if base.I32_wrap_i64(ke) != 0 {
		goto jK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = base.F64_convert_i32_u(pm)
	kf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = kf
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = G2
	Fn1583(m, b+12528, b+9984, bE)
	a = m.M
	aeL = m.ExcPending
	if aeL != 0 {
		goto a
	}
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G4
jK:
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = G6
	goto ae
bK:
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kd
	goto af
v:
	GU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = GX
	Fn1683(m, b+12528, b+9952, b+9936)
	a = m.M
	aeK = m.ExcPending
	if aeK != 0 {
		goto a
	}
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = GZ
	goto ae
jA:
	if f7&-129 != 67 {
		goto v
	}
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if GN != 1 {
		goto v
	}
	GO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = GR
	Fn1086(m, b+12528, b+9920, b+9904)
	a = m.M
	aeJ = m.ExcPending
	if aeJ != 0 {
		goto a
	}
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = GT
	goto ae
jz:
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if GG != 1 {
		goto v
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_gt(cJ, float64(-1)) == 0 {
		goto ds
	}
	if base.F64_lt(cJ, float64(4.294967296e+09)) == 0 {
		goto ds
	}
	bE = base.I32_trunc_sat_f64_u(cJ)
jL:
	if 2147483646 < uint32(bE) {
		goto dt
	}
	if base.F64_ne(cJ, base.F64_convert_i32_u(bE)) != 0 {
		goto dt
	}
	aoo = *(*float64)(unsafe.Add(a, uint32(l5)))
	pm = base.I32_trunc_sat_f64_u(aoo)
	f9 = c + pm
	aeF = *(*int32)(unsafe.Add(a, uint32(f9)))
	if uint32(aeF) <= uint32(bE) {
		goto bK
	}
	aeG = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	if uint32(aeG) <= uint32(bE) {
		goto bK
	}
	aeH = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(c+aeH+bE<<3)))
	if bb == 0 {
		goto bK
	}
	if 18444492273895866367 < uint64(bb) {
		goto jM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bb
	goto af
jB:
	pk = aG << 3
	GD = int64(*(*uint8)(unsafe.Add(a, uint32(f8+aG+pk&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = GD
	aon = *(*float64)(unsafe.Add(a, uint32(f8+pk+aG&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aon
	goto dn
jC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = s9
	goto dn
ds:
	if base.F64_gt(cJ, float64(0)) != 0 {
		goto jN
	}
	pl = 0
jO:
	bE = pl
	goto jL
jN:
	pl = -1
	goto jO
dt:
	GH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = GH
	GI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = GK
	Fn1683(m, b+12528, b+10016, b+10000)
	a = m.M
	aeI = m.ExcPending
	if aeI != 0 {
		goto a
	}
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = GM
	goto ae
jM:
	if bb&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bb)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bb))
	goto af
bG:
	kg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kg
	goto bH
bF:
	Hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = Hs
	Fn1683(m, b+12528, b+9856, b+9840)
	a = m.M
	aeR = m.ExcPending
	if aeR != 0 {
		goto a
	}
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Hu
	goto bI
jE:
	if pn&-129 != 67 {
		goto bF
	}
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Hi != 1 {
		goto bF
	}
	Hj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = Hm
	Fn1086(m, b+12528, b+9888, b+9872)
	a = m.M
	aeQ = m.ExcPending
	if aeQ != 0 {
		goto a
	}
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hn
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ho
	goto bI
do:
	if base.F64_gt(cK, float64(0)) != 0 {
		goto jP
	}
	po = 0
jQ:
	bF = po
	goto jF
jP:
	po = -1
	goto jQ
dp:
	Hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = Hf
	Fn1683(m, b+12528, b+9824, b+9808)
	a = m.M
	aeP = m.ExcPending
	if aeP != 0 {
		goto a
	}
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Hh
	goto bI
jG:
	if bc&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bc)), float64(2.251799813685248e+15))
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bc))
	goto bH
dq:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.B2i32(kk == 0) == 0 {
		goto jR
	}
	ej = float64(0)
jS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ej
	tc = float64(0)
	if base.F64_gt(ej, tc)|base.F64_lt(ej, tc) != 0 {
		goto jT
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.B2i32(kl == 0) == 0 {
		goto jU
	}
	td = float64(0)
jV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = td
jT:
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = HO
	goto bJ
jI:
	if c1 == 0 {
		goto bJ
	}
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = HM
	aeV = Fn2487(m, b+9712)
	a = m.M
	if aeV == 0 {
		goto bJ
	}
	goto dq
jR:
	aoq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ej = base.F64_convert_i32_u(base.B2i32(kk != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoq) != 0))
	goto jS
jU:
	aor = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	td = base.F64_convert_i32_u(base.B2i32(kl != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aor) != 0))
	goto jV
dr:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if cp|128 != 195 {
		goto o
	}
	aos = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	af = c + base.I32_trunc_sat_f64_u(aos)
	aeX = *(*int32)(unsafe.Add(a, uint32(af)))
	switch aeX + -5 {
	case 0:
		goto jW
	default:
	case 3:
		goto jX
	case 7:
		goto jY
	case 18:
		goto jZ
	}
o:
	ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	el = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if kG != 1 {
		goto j0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	pC = base.B2i32(kF != 1) | base.F64_ne(ek, el)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(pC)
	if pC != 0 {
		goto ag
	}
	k = j
	goto d
jJ:
	if km == 0 {
		k = j
		goto d
	}
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = HQ
	aeW = Fn2487(m, b+9696)
	a = m.M
	if aeW == 0 {
		k = j
		goto d
	}
	goto dr
jZ:
	if cp != 195 {
		goto j1
	}
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	px = afd
j2:
	if px != 100 {
		goto o
	}
	kv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = kv
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Ik
	kw = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = kv
	aff = Fn2594(m, b+9680, b+9664)
	a = m.M
	if aff == 0 {
		goto o
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if kx == 0 {
		k = j
		goto d
	}
	if kx != 7 {
		goto j3
	}
	aoB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(aoB) == 0 {
		k = j
		goto d
	}
j3:
	py = 72
	pz = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(pz<<1)+uint32(_consts[370]))))
	gb = pz * 12
	dD = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[371])))
	afg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[372])))
	if uint32(afg) <= uint32(dD) {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[371]))) = dD + pA
	afh = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(afh+int32(uint32(dD)>>4)))) = uint8(py)
	cs = dD
j5:
	dE = c + cs
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = cs + 16
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(dE))) = pB
	ky = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = ky
	kz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = ky
	Fn2574(m, cs, pB, b+9648)
	a = m.M
	afj = m.ExcPending
	if afj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = 1
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = aj
	kA = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = kA
	kB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = kB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = base.F64_convert_i32_u(cs)
	kC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = kC
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = Il
	Fn776(m, b+12528, b+9632, b+9616, b+9600, b+9584)
	a = m.M
	afk = m.ExcPending
	if afk != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = kE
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = L
	Fn984(m, b+11600, b+9568, b+9552, b+9536, b+9520)
	a = m.M
	afl = m.ExcPending
	if afl != 0 {
		goto a
	}
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = Im
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = In
	Fn2499(m, b+9504)
	a = m.M
	afm = m.ExcPending
	if afm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	if cp != 195 {
		goto j6
	}
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	pw = afa
j7:
	if pw != 99 {
		goto o
	}
	kt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = kt
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = Ii
	ku = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = kt
	afc = Fn2594(m, b+9488, b+9472)
	a = m.M
	if afc != 0 {
		k = j
		goto d
	}
	goto o
jY:
	if cp != 195 {
		goto j8
	}
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	pt = ae4
j9:
	if pt != 100 {
		goto o
	}
	kq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = kq
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = H5
	kr = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = kq
	ae6 = Fn2594(m, b+9456, b+9440)
	a = m.M
	if ae6 == 0 {
		goto o
	}
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = H9
	ae7 = m.G0
	aI = ae7 - 32
	m.G0 = aI
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	if ks != 1 {
		goto ka
	}
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	aox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	aoy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	cr = base.B2i32(Ia == 1) & base.F64_eq(aox, aoy)
bL:
	m.G0 = aI + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if cr != 0 {
		goto kb
	}
	th = float64(1)
kc:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = th
	if cr != 0 {
		goto kd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s6
	ae9 = 2
	*(*uint8)(unsafe.Add(a, uint32(dC)+912)) = uint8(ae9)
	*(*int64)(unsafe.Add(a, uint32(dC)+904)) = 4607182418800017408
kd:
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ig
	k = j
	goto d
jW:
	if cp != 195 {
		goto ke
	}
	aeY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	pq = aeY
kf:
	if pq != 118 {
		goto o
	}
	kn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = kn
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = HS
	ko = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = kn
	ae0 = Fn2594(m, b+9392, b+9376)
	a = m.M
	if ae0 == 0 {
		goto o
	}
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = HW
	ae1 = m.G0
	aH = ae1 - 32
	m.G0 = aH
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862])))
	if kp != 1 {
		goto kg
	}
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	aot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	aou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	cq = base.B2i32(HX == 1) & base.F64_eq(aot, aou)
bM:
	m.G0 = aH + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if cq != 0 {
		goto kh
	}
	tg = float64(1)
ki:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tg
	if cq != 0 {
		goto kj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s6
	ae3 = 2
	*(*uint8)(unsafe.Add(a, uint32(dC)+912)) = uint8(ae3)
	*(*int64)(unsafe.Add(a, uint32(dC)+904)) = 4607182418800017408
kj:
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = H3
	k = j
	goto d
ke:
	aeZ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	pq = aeZ
	goto kf
kg:
	pr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	ps = base.I32_wrap_i64(kp)
	if ps&-129 != 67 {
		goto kk
	}
	if pr&-129 == 67 {
		HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862])))
		*(*int64)(unsafe.Add(a, uint32(aH)+24)) = HY
		HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
		*(*int64)(unsafe.Add(a, uint32(aH)+16)) = HZ
		H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
		*(*int64)(unsafe.Add(a, uint32(aH))) = H0
		H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = H1
		ae2 = Fn2594(m, aH+16, aH)
		a = m.M
		cq = ae2
		goto bM
	}
kk:
	if ps != pr {
		cq = 0
		goto bM
	}
	aov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	aow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	cq = base.B2i32(base.I32_trunc_sat_f64_u(aov) == base.I32_trunc_sat_f64_u(aow))
	goto bM
kh:
	tg = float64(0)
	goto ki
j8:
	ae5 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	pt = ae5
	goto j9
ka:
	pu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	pv = base.I32_wrap_i64(ks)
	if pv&-129 != 67 {
		goto kl
	}
	if pu&-129 == 67 {
		Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
		*(*int64)(unsafe.Add(a, uint32(aI)+24)) = Ib
		Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
		*(*int64)(unsafe.Add(a, uint32(aI)+16)) = Ic
		Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
		*(*int64)(unsafe.Add(a, uint32(aI))) = Id
		Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = Ie
		ae8 = Fn2594(m, aI+16, aI)
		a = m.M
		cr = ae8
		goto bL
	}
kl:
	if pv != pu {
		cr = 0
		goto bL
	}
	aoz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	aoA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	cr = base.B2i32(base.I32_trunc_sat_f64_u(aoz) == base.I32_trunc_sat_f64_u(aoA))
	goto bL
kb:
	th = float64(0)
	goto kc
j6:
	afb = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	pw = afb
	goto j7
j1:
	afe = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	px = afe
	goto j2
j4:
	afi = Fn2503(m, pA, py)
	a = m.M
	cs = afi
	goto j5
ag:
	if j == 6 {
		goto km
	}
	afo = Fn2579(m, aem+701, l1)
	a = m.M
	afp = m.ExcPending
	if afp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(afo)
km:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = ak
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = Is
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = It
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = ak
	Iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = IF
	Fn846(m, b+12528, b+9296, l1, b+9280, b+9264, b+9248, b+9232, b+9216, b+9200, b+9184, b+9168)
	a = m.M
	afq = m.ExcPending
	if afq != 0 {
		goto a
	}
	k = 6
	goto d
j0:
	pD = base.I32_wrap_i64(kF)
	pE = base.I32_wrap_i64(kG)
	if pE&-129 != 67 {
		goto kn
	}
	if pD&-129 == 67 {
		goto ko
	}
kn:
	if pE == pD {
		goto kp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ag
ko:
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = Ir
	pF = Fn2594(m, b+9328, b+9312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if pF != 0 {
		goto kq
	}
	tj = float64(1)
kr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tj
	if pF != 0 {
		k = j
		goto d
	}
	goto ag
kp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	afn = base.B2i32(base.I32_trunc_sat_f64_u(ek) != base.I32_trunc_sat_f64_u(el))
	if base.I32_trunc_sat_f64_u(ek) != base.I32_trunc_sat_f64_u(el) {
		goto ks
	}
	ti = float64(0)
kt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ti
	if base.I32_trunc_sat_f64_u(ek) != base.I32_trunc_sat_f64_u(el) {
		goto ag
	}
	k = j
	goto d
ks:
	ti = float64(1)
	goto kt
kq:
	tj = float64(0)
	goto kr
e1:
	lz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = lz
	lA = 4674738612233830400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = lA
	No = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = No
	Np = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = Np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = lz
	ahA = Fn2594(m, b+6080, b+6064)
	a = m.M
	if ahA == 0 {
		goto b
	}
	goto f
e2:
	afB = int32(*(*uint16)(unsafe.Add(a, uint32(pI))))
	afC = 0
	afD = *(*int32)(unsafe.Add(a, _consts[57]))
	afE = *(*int32)(unsafe.Add(a, _consts[60]))
	afF = *(*int32)(unsafe.Add(a, uint32(afD+afE+dF*24)+8))
	pK = 0
	gc = afF + 8
	gd = ct
	dH = dF
	ge = afB
	goto e3
e4:
	gf = c + pK
	pL = c + gd
	pM = 0
	afH = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = pM
	dI = gc
	s = 0
	gg = pM
ku:
	if dH != 65536 {
		goto kv
	}
	afI = *(*int32)(unsafe.Add(a, uint32(gf)))
	if uint32(afI) <= uint32(aJ) {
		goto bN
	}
	afJ = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	if uint32(afJ) <= uint32(aJ) {
		goto bN
	}
	afK = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	bd = *(*int64)(unsafe.Add(a, uint32(c+(gg+afK))))
	if bd == 0 {
		goto bN
	}
	if 18444492273895866367 < uint64(bd) {
		goto kw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bd
bO:
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = IW
kx:
	afN = int32(*(*uint16)(unsafe.Add(a, uint32(pL)+6)))
	if dH == afN {
		goto ah
	}
	afO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if afO != 7 {
		goto ky
	}
	afP = *(*int32)(unsafe.Add(a, _consts[63]))
	if afP == afG {
		goto ah
	}
ky:
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = I0
	Fn1523(m, b+12080, b+7632, b+7616)
	a = m.M
	afQ = m.ExcPending
	if afQ != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	if 1 < uint64(kM+-1) {
		goto kz
	}
	tk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	tl = float64(0)
	if base.F64_gt(tk, tl)|base.F64_lt(tk, tl) == 1 {
		goto ah
	}
	t = s
j:
	pT = dI + 12
	pU = aJ + 1
	if ge != pU {
		aJ = pU
		dI = pT
		s = t
		gg = gg + 8
		goto ku
	}
	pV = pT
	kY = t
	goto e5
bN:
	kL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kL
	goto bO
kv:
	gh = c + dI
	afL = int32(*(*uint8)(unsafe.Add(a, uint32(gh+8))))
	if afL&4 == 0 {
		t = s
		goto j
	}
	kK = int64(*(*uint8)(unsafe.Add(a, uint32(gh+9))))
	if kK == 5 {
		t = s
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kK
	afM = *(*int32)(unsafe.Add(a, uint32(gh+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(afM)
	goto kx
kw:
	if bd&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bd)), float64(2.251799813685248e+15))
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bd))
	goto bO
ah:
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = I4
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gi == 72 {
		goto kA
	}
	if gi != 7 {
		goto kB
	}
	aoE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if gd != base.I32_trunc_sat_f64_u(aoE) {
		goto w
	}
	afS = int32(*(*uint16)(unsafe.Add(a, uint32(pL)+6)))
	if dH != afS {
		goto w
	}
	gj = c + dI
	afT = *(*int32)(unsafe.Add(a, uint32(gj+4)))
	aoF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if afT != base.I32_trunc_sat_f64_u(aoF) {
		goto w
	}
	afU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(gj+9))))
	if afU != afV {
		goto w
	}
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(gj+8))))
	if afW&1 != 0 {
		goto w
	}
	I5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = I6
	afX = m.G0
	A = afX - 48
	m.G0 = A
	pN = *(*int32)(unsafe.Add(a, _consts[57]))
	aoG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	pO = pN + base.I32_trunc_sat_f64_u(aoG)
	afY = *(*int32)(unsafe.Add(a, uint32(pO)+12))
	gk = pN + afY
	afZ = int32(*(*uint16)(unsafe.Add(a, uint32(pO)+6)))
	if afZ != 0 {
		goto kC
	}
	pP = gk + aJ*20
	tm = *(*float64)(unsafe.Add(a, uint32(pP)+8))
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(pP)+17)))
	if b4 != 58 {
		goto kD
	}
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = b4
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = tm
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = b4
	kN = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = kN
	*(*int64)(unsafe.Add(a, uint32(A))) = kN
	Fn2591(m, A+32, A)
	a = m.M
	I7 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = I8
du:
	m.G0 = A + 48
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ja
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Jb
kE:
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = JJ
	Fn2612(m, b+12528, b+7456, 67016, 1472768)
	a = m.M
	af7 = m.ExcPending
	if af7 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = eU
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = JK
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = JM
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = JN
	Fn1682(m, b+12528, b+7440, b+7424, b+7408)
	a = m.M
	af8 = m.ExcPending
	if af8 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c4
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c4
	if 1 < uint64(c4+-1) {
		goto kF
	}
	tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	to = float64(0)
	if base.F64_gt(tn, to)|base.F64_lt(tn, to) == 1 {
		goto dv
	}
bP:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if 1 < uint64(kT+-1) {
		goto kG
	}
	tq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	tr = float64(0)
	if base.F64_gt(tq, tr)|base.F64_lt(tq, tr) == 1 {
		goto dw
	}
	t = s
	goto j
kz:
	if kM == 0 {
		t = s
		goto j
	}
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = I2
	afR = Fn2487(m, b+7600)
	a = m.M
	if afR == 0 {
		t = s
		goto j
	}
	goto ah
ai:
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = JD
	goto kE
aj:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kP
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Jw
	if base.I32_wrap_i64(kP) != 0 {
		goto kH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = base.F64_convert_i32_u(pS)
	kQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = kQ
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = Jx
	Fn1583(m, b+12528, b+7552, bG)
	a = m.M
	af6 = m.ExcPending
	if af6 != 0 {
		goto a
	}
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Jz
kH:
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = JB
	goto ai
bQ:
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kO
	goto aj
w:
	Jq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = Jr
	Js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = Jt
	Fn1683(m, b+12528, b+7520, b+7504)
	a = m.M
	af5 = m.ExcPending
	if af5 != 0 {
		goto a
	}
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Jv
	goto ai
kB:
	if gi&-129 != 67 {
		goto w
	}
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Jj != 1 {
		goto w
	}
	Jk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = Jn
	Fn1086(m, b+12528, b+7488, b+7472)
	a = m.M
	af4 = m.ExcPending
	if af4 != 0 {
		goto a
	}
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Jp
	goto ai
kA:
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Jc != 1 {
		goto w
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_gt(cL, float64(-1)) == 0 {
		goto dx
	}
	if base.F64_lt(cL, float64(4.294967296e+09)) == 0 {
		goto dx
	}
	bG = base.I32_trunc_sat_f64_u(cL)
kI:
	if 2147483646 < uint32(bG) {
		goto dy
	}
	if base.F64_ne(cL, base.F64_convert_i32_u(bG)) != 0 {
		goto dy
	}
	aoI = *(*float64)(unsafe.Add(a, uint32(l4)))
	pS = base.I32_trunc_sat_f64_u(aoI)
	gl = c + pS
	af0 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if uint32(af0) <= uint32(bG) {
		goto bQ
	}
	af1 = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	if uint32(af1) <= uint32(bG) {
		goto bQ
	}
	af2 = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	be = *(*int64)(unsafe.Add(a, uint32(c+af2+bG<<3)))
	if be == 0 {
		goto bQ
	}
	if 18444492273895866367 < uint64(be) {
		goto kJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = be
	goto aj
kC:
	pQ = aJ << 3
	I9 = int64(*(*uint8)(unsafe.Add(a, uint32(gk+aJ+pQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = I9
	aoH = *(*float64)(unsafe.Add(a, uint32(gk+pQ+aJ&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aoH
	goto du
kD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tm
	goto du
dx:
	if base.F64_gt(cL, float64(0)) != 0 {
		goto kK
	}
	pR = 0
kL:
	bG = pR
	goto kI
kK:
	pR = -1
	goto kL
dy:
	Jd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = Jg
	Fn1683(m, b+12528, b+7584, b+7568)
	a = m.M
	af3 = m.ExcPending
	if af3 != 0 {
		goto a
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ji
	goto ai
kJ:
	if be&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(be)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(be)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(be))
	goto aj
dv:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.B2i32(kS == 0) == 0 {
		goto kM
	}
	tp = float64(0)
kN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tp
	goto bP
kF:
	if c4 == 0 {
		goto bP
	}
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = JP
	af9 = Fn2487(m, b+7392)
	a = m.M
	if af9 == 0 {
		goto bP
	}
	goto dv
kM:
	aoJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	tp = base.F64_convert_i32_u(base.B2i32(kS != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoJ) != 0))
	goto kN
dw:
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = JT
	agb = Fn2593(m, b+7360, 4392, 5)
	a = m.M
	if agb != 0 {
		t = s
		goto j
	}
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = JV
	agc = Fn2593(m, b+7344, 92168, 8)
	a = m.M
	if agc == 0 {
		goto kO
	}
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = JX
kO:
	JY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = J1
	Fn2612(m, b+13056, b+7328, 67016, 1472840)
	a = m.M
	agd = m.ExcPending
	if agd != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = kU
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = J5
	Fn1682(m, b+12528, b+7312, b+7296, b+7280)
	a = m.M
	age = m.ExcPending
	if age != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c5
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c5
	if 1 < uint64(c5+-1) {
		goto kP
	}
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	tt = float64(0)
	if base.F64_gt(ts, tt)|base.F64_lt(ts, tt) != 1 {
		goto bR
	}
	t = s
	goto j
kG:
	if kT == 0 {
		t = s
		goto j
	}
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = JR
	aga = Fn2487(m, b+7376)
	a = m.M
	if aga == 0 {
		t = s
		goto j
	}
	goto dw
bR:
	if s == 6 {
		goto kQ
	}
	agg = Fn2579(m, afH+701, l1)
	a = m.M
	agh = m.ExcPending
	if agh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(agg)
kQ:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = X
	kX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = X
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = J9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = X
	Ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = Ka
	Kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = Ke
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = Kf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = X
	Kg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = Kj
	Fn846(m, b+12528, b+7248, l1, b+7232, b+7216, b+7200, b+7184, b+7168, b+7152, b+7136, b+7120)
	a = m.M
	agi = m.ExcPending
	if agi != 0 {
		goto a
	}
	t = 6
	goto j
kP:
	if c5 == 0 {
		goto bR
	}
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = J7
	agf = Fn2487(m, b+7264)
	a = m.M
	if agf != 0 {
		t = s
		goto j
	}
	goto bR
e6:
	agr = int32(*(*uint16)(unsafe.Add(a, uint32(pW))))
	ags = 0
	agt = *(*int32)(unsafe.Add(a, _consts[57]))
	agu = *(*int32)(unsafe.Add(a, _consts[60]))
	agv = *(*int32)(unsafe.Add(a, uint32(agt+agu+dJ*24)+8))
	pX = agv + 8
	gm = cu
	gn = agr
	dL = dJ
	goto e7
e8:
	bU = c + l1
	pY = c + gm
	agx = 0
	agy = *(*int32)(unsafe.Add(a, _consts[64]))
	hx = base.F64_convert_i32_u(l1)
	aK = pX + c + 9
	aL = agx
	o = kY
	gp = c
kR:
	if dL != 65536 {
		goto kS
	}
	aoM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	gq = c + base.I32_trunc_sat_f64_u(aoM)
	agz = *(*int32)(unsafe.Add(a, uint32(gq)))
	if uint32(agz) <= uint32(aL) {
		goto bS
	}
	agA = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if uint32(agA) <= uint32(aL) {
		goto bS
	}
	agB = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	bf = *(*int64)(unsafe.Add(a, uint32(gp+agB)))
	if bf == 0 {
		goto bS
	}
	if 18444492273895866367 < uint64(bf) {
		goto kT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bf
bT:
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ks
kU:
	agE = int32(*(*uint16)(unsafe.Add(a, uint32(pY)+6)))
	if dL == agE {
		goto ak
	}
	agF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if agF != 7 {
		goto kV
	}
	agG = *(*int32)(unsafe.Add(a, _consts[63]))
	if agG == agw {
		goto ak
	}
kV:
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = Kw
	Fn1523(m, b+12000, b+7072, b+7056)
	a = m.M
	agH = m.ExcPending
	if agH != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	if 1 < uint64(k2+-1) {
		goto kW
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	tv = float64(0)
	if base.F64_gt(tu, tv)|base.F64_lt(tu, tv) == 1 {
		goto ak
	}
	r = o
h:
	qo = aL + 1
	if gn != qo {
		aK = aK + 12
		aL = qo
		o = r
		gp = gp + 8
		goto kR
	}
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	eY = MG
	goto e9
bS:
	k1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = k1
	goto bT
kS:
	agC = int32(*(*uint8)(unsafe.Add(a, uint32(aK+-1))))
	if agC&4 == 0 {
		r = o
		goto h
	}
	k0 = int64(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if k0 == 5 {
		r = o
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k0
	agD = *(*int32)(unsafe.Add(a, uint32(aK+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(agD)
	goto kU
kT:
	if bf&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bf)), float64(2.251799813685248e+15))
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bf)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bf))
	goto bT
ak:
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = KA
	gr = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gr == 72 {
		goto kX
	}
	if gr != 7 {
		goto kY
	}
	aoN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if gm != base.I32_trunc_sat_f64_u(aoN) {
		goto x
	}
	agJ = int32(*(*uint16)(unsafe.Add(a, uint32(pY)+6)))
	if dL != agJ {
		goto x
	}
	agK = *(*int32)(unsafe.Add(a, uint32(aK+-5)))
	aoO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if agK != base.I32_trunc_sat_f64_u(aoO) {
		goto x
	}
	agL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	agM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if agL != agM {
		goto x
	}
	agN = int32(*(*uint8)(unsafe.Add(a, uint32(aK+-1))))
	if agN&1 != 0 {
		goto x
	}
	KB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = KC
	agO = m.G0
	B = agO - 48
	m.G0 = B
	pZ = *(*int32)(unsafe.Add(a, _consts[57]))
	aoP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[980])))
	p0 = pZ + base.I32_trunc_sat_f64_u(aoP)
	agP = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	gs = pZ + agP
	agQ = int32(*(*uint16)(unsafe.Add(a, uint32(p0)+6)))
	if agQ != 0 {
		goto kZ
	}
	p1 = gs + aL*20
	tw = *(*float64)(unsafe.Add(a, uint32(p1)+8))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(p1)+17)))
	if b5 != 58 {
		goto k0
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = b5
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = tw
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = b5
	k3 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = k3
	*(*int64)(unsafe.Add(a, uint32(B))) = k3
	Fn2591(m, B+32, B)
	a = m.M
	KD = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = KE
dz:
	m.G0 = B + 48
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = KH
k1:
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Lb
	p5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if p5 != 72 {
		goto k2
	}
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if Lc != 1 {
		goto bU
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(cN, float64(-1)) == 0 {
		goto dA
	}
	if base.F64_lt(cN, float64(4.294967296e+09)) == 0 {
		goto dA
	}
	bI = base.I32_trunc_sat_f64_u(cN)
k3:
	if 2147483646 < uint32(bI) {
		goto dB
	}
	if base.F64_ne(cN, base.F64_convert_i32_u(bI)) != 0 {
		goto dB
	}
	aoS = *(*float64)(unsafe.Add(a, uint32(l4)))
	p7 = base.I32_trunc_sat_f64_u(aoS)
	gu = c + p7
	agY = *(*int32)(unsafe.Add(a, uint32(gu)))
	if uint32(agY) <= uint32(bI) {
		goto bV
	}
	agZ = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if uint32(agZ) <= uint32(bI) {
		goto bV
	}
	ag0 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	bh = *(*int64)(unsafe.Add(a, uint32(c+ag0+bI<<3)))
	if bh == 0 {
		goto bV
	}
	if 18444492273895866367 < uint64(bh) {
		goto k4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bh
bW:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k8
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Lw
	if base.I32_wrap_i64(k8) != 0 {
		goto k5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = base.F64_convert_i32_u(p7)
	k9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = k9
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = Lx
	Fn1583(m, b+12528, b+6800, bI)
	a = m.M
	ag4 = m.ExcPending
	if ag4 != 0 {
		goto a
	}
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Lz
k5:
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LB
bX:
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = LH
	Fn2612(m, b+12528, b+6784, 67016, 1472912)
	a = m.M
	ag5 = m.ExcPending
	if ag5 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = eW
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = LL
	Fn1682(m, b+12528, b+6768, b+6752, b+6736)
	a = m.M
	ag6 = m.ExcPending
	if ag6 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c6
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c6
	if 1 < uint64(c6+-1) {
		goto k6
	}
	tx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ty = float64(0)
	if base.F64_gt(tx, ty)|base.F64_lt(tx, ty) == 1 {
		goto dC
	}
bY:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(ld+-1) {
		goto k7
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	tC = float64(0)
	if base.F64_gt(tB, tC)|base.F64_lt(tB, tC) == 1 {
		goto dD
	}
	r = o
	goto h
kW:
	if k2 == 0 {
		r = o
		goto h
	}
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = Ky
	agI = Fn2487(m, b+7040)
	a = m.M
	if agI == 0 {
		r = o
		goto h
	}
	goto ak
al:
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K9
	goto k1
am:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k5
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = K2
	if base.I32_wrap_i64(k5) != 0 {
		goto k8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = base.F64_convert_i32_u(p4)
	k6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = k6
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = K3
	Fn1583(m, b+12528, b+6992, bH)
	a = m.M
	agX = m.ExcPending
	if agX != 0 {
		goto a
	}
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = K5
k8:
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = K7
	goto al
bZ:
	k4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = k4
	goto am
x:
	KW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = KZ
	Fn1683(m, b+12528, b+6960, b+6944)
	a = m.M
	agW = m.ExcPending
	if agW != 0 {
		goto a
	}
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = K0
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = K1
	goto al
kY:
	if gr&-129 != 67 {
		goto x
	}
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if KP != 1 {
		goto x
	}
	KQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = KT
	Fn1086(m, b+12528, b+6928, b+6912)
	a = m.M
	agV = m.ExcPending
	if agV != 0 {
		goto a
	}
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = KV
	goto al
kX:
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if KI != 1 {
		goto x
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(cM, float64(-1)) == 0 {
		goto dE
	}
	if base.F64_lt(cM, float64(4.294967296e+09)) == 0 {
		goto dE
	}
	bH = base.I32_trunc_sat_f64_u(cM)
k9:
	if 2147483646 < uint32(bH) {
		goto dF
	}
	if base.F64_ne(cM, base.F64_convert_i32_u(bH)) != 0 {
		goto dF
	}
	aoR = *(*float64)(unsafe.Add(a, uint32(l5)))
	p4 = base.I32_trunc_sat_f64_u(aoR)
	gt = c + p4
	agR = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(agR) <= uint32(bH) {
		goto bZ
	}
	agS = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	if uint32(agS) <= uint32(bH) {
		goto bZ
	}
	agT = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	bg = *(*int64)(unsafe.Add(a, uint32(c+agT+bH<<3)))
	if bg == 0 {
		goto bZ
	}
	if 18444492273895866367 < uint64(bg) {
		goto la
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bg
	goto am
kZ:
	p2 = aL << 3
	KF = int64(*(*uint8)(unsafe.Add(a, uint32(gs+aL+p2&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = KF
	aoQ = *(*float64)(unsafe.Add(a, uint32(gs+p2+aL&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aoQ
	goto dz
k0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tw
	goto dz
dE:
	if base.F64_gt(cM, float64(0)) != 0 {
		goto lb
	}
	p3 = 0
lc:
	bH = p3
	goto k9
lb:
	p3 = -1
	goto lc
dF:
	KJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = KL
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = KM
	Fn1683(m, b+12528, b+7024, b+7008)
	a = m.M
	agU = m.ExcPending
	if agU != 0 {
		goto a
	}
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = KO
	goto al
la:
	if bg&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bg)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bg))
	goto am
bV:
	k7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = k7
	goto bW
bU:
	Lq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = Lt
	Fn1683(m, b+12528, b+6864, b+6848)
	a = m.M
	ag3 = m.ExcPending
	if ag3 != 0 {
		goto a
	}
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Lv
	goto bX
k2:
	if p5&-129 != 67 {
		goto bU
	}
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if Lj != 1 {
		goto bU
	}
	Lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = Lk
	Ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = Ln
	Fn1086(m, b+12528, b+6896, b+6880)
	a = m.M
	ag2 = m.ExcPending
	if ag2 != 0 {
		goto a
	}
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Lp
	goto bX
dA:
	if base.F64_gt(cN, float64(0)) != 0 {
		goto ld
	}
	p6 = 0
le:
	bI = p6
	goto k3
ld:
	p6 = -1
	goto le
dB:
	Ld = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = Lg
	Fn1683(m, b+12528, b+6832, b+6816)
	a = m.M
	ag1 = m.ExcPending
	if ag1 != 0 {
		goto a
	}
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Li
	goto bX
k4:
	if bh&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bh)), float64(2.251799813685248e+15))
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bh))
	goto bW
dC:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.B2i32(lb == 0) == 0 {
		goto lf
	}
	em = float64(0)
lg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = em
	tz = float64(0)
	if base.F64_gt(em, tz)|base.F64_lt(em, tz) != 0 {
		goto lh
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.B2i32(lc == 0) == 0 {
		goto li
	}
	tA = float64(0)
lj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tA
lh:
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = LP
	goto bY
k6:
	if c6 == 0 {
		goto bY
	}
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = LN
	ag7 = Fn2487(m, b+6720)
	a = m.M
	if ag7 == 0 {
		goto bY
	}
	goto dC
lf:
	aoT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	em = base.F64_convert_i32_u(base.B2i32(lb != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoT) != 0))
	goto lg
li:
	aoU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	tA = base.F64_convert_i32_u(base.B2i32(lc != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoU) != 0))
	goto lj
dD:
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = LT
	ag9 = Fn2593(m, b+6688, 4392, 5)
	a = m.M
	if ag9 != 0 {
		goto lk
	}
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = LV
	aha = Fn2593(m, b+6640, 93024, 12)
	a = m.M
	if aha != 0 {
		goto ll
	}
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = LX
	ahb = Fn2593(m, b+6592, 92168, 8)
	a = m.M
	if ahb == 0 {
		goto lm
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if lf != 1 {
		goto ln
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	p8 = base.B2i32(le != 1) | base.F64_ne(en, eo)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(p8)
	if p8 != 0 {
		goto an
	}
b0:
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Mn
lm:
	et = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if lm != 1 {
		goto lo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	qk = base.B2i32(ll != 1) | base.F64_ne(et, eu)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(qk)
	if qk != 0 {
		goto ao
	}
	r = o
	goto h
k7:
	if ld == 0 {
		r = o
		goto h
	}
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = LR
	ag8 = Fn2487(m, b+6704)
	a = m.M
	if ag8 == 0 {
		r = o
		goto h
	}
	goto dD
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hx
	ahh = 2
	*(*uint8)(unsafe.Add(a, uint32(bU)+912)) = uint8(ahh)
	lk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(bU)+904)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lk
	goto b0
ln:
	qh = base.I32_wrap_i64(le)
	qi = base.I32_wrap_i64(lf)
	if qi&-129 != 67 {
		goto lp
	}
	if qh&-129 == 67 {
		goto lq
	}
lp:
	if qi != qh {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	ahg = base.B2i32(base.I32_trunc_sat_f64_u(en) != base.I32_trunc_sat_f64_u(eo))
	if base.I32_trunc_sat_f64_u(en) != base.I32_trunc_sat_f64_u(eo) {
		goto lr
	}
	tH = float64(0)
ls:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tH
	if base.I32_trunc_sat_f64_u(en) != base.I32_trunc_sat_f64_u(eo) {
		goto an
	}
	goto b0
ll:
	er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	es = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if lj != 1 {
		goto lt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	qd = base.B2i32(li != 1) | base.F64_ne(er, es)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(qd)
	if qd != 0 {
		goto ap
	}
b1:
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Mh
	r = o
	goto h
lk:
	ep = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if lh != 1 {
		goto lu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	p9 = base.B2i32(lg != 1) | base.F64_ne(ep, eq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(p9)
	if p9 != 0 {
		goto aq
	}
b2:
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Mb
	r = o
	goto h
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hx
	ahd = 2
	*(*uint8)(unsafe.Add(a, uint32(bU)+912)) = uint8(ahd)
	*(*int64)(unsafe.Add(a, uint32(bU)+904)) = 4607182418800017408
	goto b2
lu:
	qa = base.I32_wrap_i64(lg)
	qb = base.I32_wrap_i64(lh)
	if qb&-129 != 67 {
		goto lv
	}
	if qa&-129 == 67 {
		goto lw
	}
lv:
	if qb == qa {
		goto lx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto aq
lw:
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = L0
	L4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = L4
	qc = Fn2594(m, b+6672, b+6656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if qc != 0 {
		goto ly
	}
	tE = float64(1)
lz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tE
	if qc != 0 {
		goto b2
	}
	goto aq
lx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	ahc = base.B2i32(base.I32_trunc_sat_f64_u(ep) != base.I32_trunc_sat_f64_u(eq))
	if base.I32_trunc_sat_f64_u(ep) != base.I32_trunc_sat_f64_u(eq) {
		goto lA
	}
	tD = float64(0)
lB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tD
	if base.I32_trunc_sat_f64_u(ep) != base.I32_trunc_sat_f64_u(eq) {
		goto aq
	}
	goto b2
lA:
	tD = float64(1)
	goto lB
ly:
	tE = float64(0)
	goto lz
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hx
	ahf = 2
	*(*uint8)(unsafe.Add(a, uint32(bU)+912)) = uint8(ahf)
	*(*int64)(unsafe.Add(a, uint32(bU)+904)) = 4607182418800017408
	goto b1
lt:
	qe = base.I32_wrap_i64(li)
	qf = base.I32_wrap_i64(lj)
	if qf&-129 != 67 {
		goto lC
	}
	if qe&-129 == 67 {
		goto lD
	}
lC:
	if qf == qe {
		goto lE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ap
lD:
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = Mf
	qg = Fn2594(m, b+6624, b+6608)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if qg != 0 {
		goto lF
	}
	tG = float64(1)
lG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tG
	if qg != 0 {
		goto b1
	}
	goto ap
lE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	ahe = base.B2i32(base.I32_trunc_sat_f64_u(er) != base.I32_trunc_sat_f64_u(es))
	if base.I32_trunc_sat_f64_u(er) != base.I32_trunc_sat_f64_u(es) {
		goto lH
	}
	tF = float64(0)
lI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tF
	if base.I32_trunc_sat_f64_u(er) != base.I32_trunc_sat_f64_u(es) {
		goto ap
	}
	goto b1
lH:
	tF = float64(1)
	goto lI
lF:
	tG = float64(0)
	goto lG
lq:
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = Ml
	qj = Fn2594(m, b+6576, b+6560)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if qj != 0 {
		goto lJ
	}
	tI = float64(1)
lK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tI
	if qj != 0 {
		goto b0
	}
	goto an
lr:
	tH = float64(1)
	goto ls
lJ:
	tI = float64(0)
	goto lK
ao:
	if o == 6 {
		goto lL
	}
	ahj = Fn2579(m, agy+701, l1)
	a = m.M
	ahk = m.ExcPending
	if ahk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ahj)
lL:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = al
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = Mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = al
	Mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = MF
	Fn846(m, b+12528, b+6512, l1, b+6496, b+6480, b+6464, b+6448, b+6432, b+6416, b+6400, b+6384)
	a = m.M
	ahl = m.ExcPending
	if ahl != 0 {
		goto a
	}
	r = 6
	goto h
lo:
	ql = base.I32_wrap_i64(ll)
	qm = base.I32_wrap_i64(lm)
	if qm&-129 != 67 {
		goto lM
	}
	if ql&-129 == 67 {
		goto lN
	}
lM:
	if qm == ql {
		goto lO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	goto ao
lN:
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = Mr
	qn = Fn2594(m, b+6544, b+6528)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	if qn != 0 {
		goto lP
	}
	tK = float64(1)
lQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tK
	if qn != 0 {
		r = o
		goto h
	}
	goto ao
lO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	ahi = base.B2i32(base.I32_trunc_sat_f64_u(et) != base.I32_trunc_sat_f64_u(eu))
	if base.I32_trunc_sat_f64_u(et) != base.I32_trunc_sat_f64_u(eu) {
		goto lR
	}
	tJ = float64(0)
lS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = tJ
	if base.I32_trunc_sat_f64_u(et) != base.I32_trunc_sat_f64_u(eu) {
		goto ao
	}
	r = o
	goto h
lR:
	tJ = float64(1)
	goto lS
lP:
	tK = float64(0)
	goto lQ
cL:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(lp+-1) {
		goto lT
	}
	tN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	tO = float64(0)
	dM = base.F64_gt(tN, tO) | base.F64_lt(tN, tO)
dG:
	lq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lq+-1) {
		goto lU
	}
	tP = *(*float64)(unsafe.Add(a, uint32(l4)))
	tQ = float64(0)
	dN = base.F64_gt(tP, tQ) | base.F64_lt(tP, tQ)
dH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if dN != dM {
		goto lV
	}
	tR = float64(0)
lW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tR
	if dN == dM {
		goto i
	}
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lr == 0 {
		goto dI
	}
	if lr != 7 {
		goto lX
	}
	aoW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aoW) == 0 {
		goto dI
	}
lX:
	MY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = MZ
	ls = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ls+-1) {
		goto lY
	}
	tS = *(*float64)(unsafe.Add(a, uint32(l4)))
	tT = float64(0)
	gw = base.F64_gt(tS, tT) | base.F64_lt(tS, tT)
dJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(gw)
	c8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c8
	lt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = c8
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = M3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = c8
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = M5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = lt
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = M6
	Fn156(m, b+12528, l1, b+6240, b+6224, b+6208, b+6192)
	a = m.M
	ahr = m.ExcPending
	if ahr != 0 {
		goto a
	}
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = M8
lZ:
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Nn
	goto i
fb:
	if base.B2i32(ln == 0) != 0 {
		gv = 0
		goto cM
	}
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = MO
	ahm = Fn2487(m, b+6368)
	a = m.M
	gv = ahm
	goto cM
lT:
	if base.B2i32(lp == 0) != 0 {
		dM = 0
		goto dG
	}
	MU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = MV
	aho = Fn2487(m, b+6288)
	a = m.M
	dM = aho
	goto dG
lU:
	if base.B2i32(lq == 0) != 0 {
		dN = 0
		goto dH
	}
	MW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = MX
	ahp = Fn2487(m, b+6272)
	a = m.M
	dN = ahp
	goto dH
lV:
	tR = float64(1)
	goto lW
dI:
	M9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Na
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lu+-1) {
		goto l0
	}
	tU = *(*float64)(unsafe.Add(a, uint32(l4)))
	tV = float64(0)
	gx = base.F64_gt(tU, tV) | base.F64_lt(tU, tV)
dK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(gx)
	lv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lv+-1) {
		goto l1
	}
	hy = float64(0)
	tW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(tW, hy)|base.F64_lt(tW, hy) == 1 {
		goto dL
	}
	b6 = 195
	ev = hy
b3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b6
	lx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = lx
	ly = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = ly
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = Ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = ly
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = Nj
	Fn156(m, b+12528, l1, b+6144, b+6128, b+6112, b+6096)
	a = m.M
	ahz = m.ExcPending
	if ahz != 0 {
		goto a
	}
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Nl
	goto lZ
lY:
	if base.B2i32(ls == 0) != 0 {
		gw = 0
		goto dJ
	}
	M0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = M1
	ahq = Fn2487(m, b+6256)
	a = m.M
	gw = ahq
	goto dJ
l0:
	if base.B2i32(lu == 0) != 0 {
		gx = 0
		goto dK
	}
	Nb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = Nc
	ahs = Fn2487(m, b+6176)
	a = m.M
	gx = ahs
	goto dK
dL:
	qp = int32(*(*uint8)(unsafe.Add(a, _consts[1102])))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(qp<<1)+uint32(_consts[370]))))
	gy = qp * 12
	dO = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[371])))
	ahu = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[372])))
	if uint32(ahu) <= uint32(dO) {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[371]))) = dO + qq
	ahv = *(*int32)(unsafe.Add(a, _consts[373]))
	ahw = 72
	*(*uint8)(unsafe.Add(a, uint32(ahv+int32(uint32(dO)>>4)))) = uint8(ahw)
	cv = dO
l3:
	ahy = 0
	qr = *(*int32)(unsafe.Add(a, _consts[57]))
	dP = qr + cv
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = ahy
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = 4
	qs = cv + 16
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = qs
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	base.MemoryFill(m, qr+qs, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+cv))) = 0
	b6 = 72
	ev = base.F64_convert_i32_u(cv)
	goto b3
l1:
	lw = 195
	tX = float64(0)
	if lv == 0 {
		b6 = lw
		ev = tX
		goto b3
	}
	Nd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = Ne
	aht = Fn2487(m, b+6160)
	a = m.M
	if aht == 0 {
		b6 = lw
		ev = tX
		goto b3
	}
	goto dL
l2:
	ahx = Fn2503(m, qq, 72)
	a = m.M
	cv = ahx
	goto l3
eO:
	ahJ = int32(*(*uint16)(unsafe.Add(a, uint32(qu))))
	ahK = 0
	ahL = *(*int32)(unsafe.Add(a, _consts[57]))
	ahM = *(*int32)(unsafe.Add(a, _consts[60]))
	ahN = *(*int32)(unsafe.Add(a, uint32(ahL+ahM+dQ*24)+8))
	qw = 0
	gz = ahN + 8
	gA = cw
	dS = dQ
	gB = ahJ
	goto eP
eQ:
	gC = c + qw
	qx = c + gA
	qy = 0
	ahP = *(*int32)(unsafe.Add(a, _consts[64]))
	aM = qy
	dT = gz
	Y = 0
	gD = qy
l4:
	if dS != 65536 {
		goto l5
	}
	ahQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if uint32(ahQ) <= uint32(aM) {
		goto b4
	}
	ahR = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	if uint32(ahR) <= uint32(aM) {
		goto b4
	}
	ahS = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(c+(gD+ahS))))
	if bi == 0 {
		goto b4
	}
	if 18444492273895866367 < uint64(bi) {
		goto l6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bi
b5:
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ny
l7:
	ahV = int32(*(*uint16)(unsafe.Add(a, uint32(qx)+6)))
	if dS == ahV {
		goto ar
	}
	ahW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ahW != 7 {
		goto l8
	}
	ahX = *(*int32)(unsafe.Add(a, _consts[63]))
	if ahX == ahO {
		goto ar
	}
l8:
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = NC
	Fn1523(m, b+11312, b+3616, b+3600)
	a = m.M
	ahY = m.ExcPending
	if ahY != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105])))
	if 1 < uint64(lE+-1) {
		goto l9
	}
	tY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106])))
	tZ = float64(0)
	if base.F64_gt(tY, tZ)|base.F64_lt(tY, tZ) == 1 {
		goto ar
	}
	aa = Y
y:
	qF = dT + 12
	qG = aM + 1
	if gB != qG {
		aM = qG
		dT = qF
		Y = aa
		gD = gD + 8
		goto l4
	}
	qH = qF
	lO = aa
	goto eR
b4:
	lD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lD
	goto b5
l5:
	gE = c + dT
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(gE+8))))
	if ahT&4 == 0 {
		aa = Y
		goto y
	}
	lC = int64(*(*uint8)(unsafe.Add(a, uint32(gE+9))))
	if lC == 5 {
		aa = Y
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lC
	ahU = *(*int32)(unsafe.Add(a, uint32(gE+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(ahU)
	goto l7
l6:
	if bi&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bi)), float64(2.251799813685248e+15))
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bi))
	goto b5
ar:
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = NG
	gF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gF == 72 {
		goto ma
	}
	if gF != 7 {
		goto mb
	}
	aoZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if gA != base.I32_trunc_sat_f64_u(aoZ) {
		goto z
	}
	ah0 = int32(*(*uint16)(unsafe.Add(a, uint32(qx)+6)))
	if dS != ah0 {
		goto z
	}
	gG = c + dT
	ah1 = *(*int32)(unsafe.Add(a, uint32(gG+4)))
	ao0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if ah1 != base.I32_trunc_sat_f64_u(ao0) {
		goto z
	}
	ah2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(gG+9))))
	if ah2 != ah3 {
		goto z
	}
	ah4 = int32(*(*uint8)(unsafe.Add(a, uint32(gG+8))))
	if ah4&1 != 0 {
		goto z
	}
	NH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = NI
	ah5 = m.G0
	C = ah5 - 48
	m.G0 = C
	qz = *(*int32)(unsafe.Add(a, _consts[57]))
	ao1 = *(*float64)(unsafe.Add(a, uint32(b+3520)))
	qA = qz + base.I32_trunc_sat_f64_u(ao1)
	ah6 = *(*int32)(unsafe.Add(a, uint32(qA)+12))
	gH = qz + ah6
	ah7 = int32(*(*uint16)(unsafe.Add(a, uint32(qA)+6)))
	if ah7 != 0 {
		goto mc
	}
	qB = gH + aM*20
	t0 = *(*float64)(unsafe.Add(a, uint32(qB)+8))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(qB)+17)))
	if b7 != 58 {
		goto md
	}
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = b7
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = t0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = b7
	lF = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = lF
	*(*int64)(unsafe.Add(a, uint32(C))) = lF
	Fn2591(m, C+32, C)
	a = m.M
	NJ = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = NK
dM:
	m.G0 = C + 48
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = NN
me:
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = Ol
	Fn2612(m, b+12928, b+3440, 67016, 1473416)
	a = m.M
	aif = m.ExcPending
	if aif != 0 {
		goto a
	}
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Or
	Fn1682(m, b+12528, b+3424, b+3408, b+3392)
	a = m.M
	aig = m.ExcPending
	if aig != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c9
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c9
	if 1 < uint64(c9+-1) {
		goto mf
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	t2 = float64(0)
	if base.F64_gt(t1, t2)|base.F64_lt(t1, t2) == 1 {
		goto dN
	}
b6:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eZ
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Ou
	if 1 < uint64(eZ+-1) {
		goto mg
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	t5 = float64(0)
	if base.F64_gt(t4, t5)|base.F64_lt(t4, t5) == 1 {
		goto dO
	}
b7:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e1
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = OI
	if 1 < uint64(e1+-1) {
		goto mh
	}
	t8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	t9 = float64(0)
	if base.F64_gt(t8, t9)|base.F64_lt(t8, t9) == 1 {
		goto dP
	}
	aa = Y
	goto y
l9:
	if lE == 0 {
		aa = Y
		goto y
	}
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = NE
	ahZ = Fn2487(m, b+3584)
	a = m.M
	if ahZ == 0 {
		aa = Y
		goto y
	}
	goto ar
as:
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Of
	goto me
at:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lH
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = N8
	if base.I32_wrap_i64(lH) != 0 {
		goto mi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = base.F64_convert_i32_u(qE)
	lI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lI
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = N9
	Fn1583(m, b+12528, b+3536, bJ)
	a = m.M
	aie = m.ExcPending
	if aie != 0 {
		goto a
	}
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ob
mi:
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Od
	goto as
b8:
	lG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lG
	goto at
z:
	N2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = N5
	Fn1683(m, b+12528, b+3504, b+3488)
	a = m.M
	aid = m.ExcPending
	if aid != 0 {
		goto a
	}
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = N7
	goto as
mb:
	if gF&-129 != 67 {
		goto z
	}
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if NV != 1 {
		goto z
	}
	NW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = NZ
	Fn1086(m, b+12528, b+3472, b+3456)
	a = m.M
	aic = m.ExcPending
	if aic != 0 {
		goto a
	}
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = N1
	goto as
ma:
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if NO != 1 {
		goto z
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if base.F64_gt(cO, float64(-1)) == 0 {
		goto dQ
	}
	if base.F64_lt(cO, float64(4.294967296e+09)) == 0 {
		goto dQ
	}
	bJ = base.I32_trunc_sat_f64_u(cO)
mj:
	if 2147483646 < uint32(bJ) {
		goto dR
	}
	if base.F64_ne(cO, base.F64_convert_i32_u(bJ)) != 0 {
		goto dR
	}
	ao3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	qE = base.I32_trunc_sat_f64_u(ao3)
	gI = c + qE
	ah8 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if uint32(ah8) <= uint32(bJ) {
		goto b8
	}
	ah9 = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	if uint32(ah9) <= uint32(bJ) {
		goto b8
	}
	aia = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	bj = *(*int64)(unsafe.Add(a, uint32(c+aia+bJ<<3)))
	if bj == 0 {
		goto b8
	}
	if 18444492273895866367 < uint64(bj) {
		goto mk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bj
	goto at
mc:
	qC = aM << 3
	NL = int64(*(*uint8)(unsafe.Add(a, uint32(gH+aM+qC&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = NL
	ao2 = *(*float64)(unsafe.Add(a, uint32(gH+qC+aM&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ao2
	goto dM
md:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t0
	goto dM
dQ:
	if base.F64_gt(cO, float64(0)) != 0 {
		goto ml
	}
	qD = 0
mm:
	bJ = qD
	goto mj
ml:
	qD = -1
	goto mm
dR:
	NP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = NS
	Fn1683(m, b+12528, b+3568, b+3552)
	a = m.M
	aib = m.ExcPending
	if aib != 0 {
		goto a
	}
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = NU
	goto as
mk:
	if bj&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bj)), float64(2.251799813685248e+15))
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bj))
	goto at
dN:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(lK == 0) == 0 {
		goto mn
	}
	t3 = float64(0)
mo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t3
	goto b6
mf:
	if c9 == 0 {
		goto b6
	}
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Ot
	aih = Fn2487(m, b+3376)
	a = m.M
	if aih == 0 {
		goto b6
	}
	goto dN
mn:
	ao4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	t3 = base.F64_convert_i32_u(base.B2i32(lK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ao4) != 0))
	goto mo
dO:
	Ox = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ox
	Oy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = OA
	Fn2612(m, b+12528, b+3344, 67016, 1473488)
	a = m.M
	aij = m.ExcPending
	if aij != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lL
	OB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	OC = *(*int64)(unsafe.Add(a, uint32(l5)))
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = OE
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = OC
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = OB
	Fn1682(m, b+12528, b+3328, b+3312, b+3296)
	a = m.M
	aik = m.ExcPending
	if aik != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e0
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = OF
	if 1 < uint64(e0+-1) {
		goto mp
	}
	t6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	t7 = float64(0)
	gJ = base.F64_gt(t6, t7) | base.F64_lt(t6, t7) ^ 1
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(gJ)
	goto b7
mg:
	if eZ == 0 {
		goto b7
	}
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Ow
	aii = Fn2487(m, b+3360)
	a = m.M
	if aii == 0 {
		goto b7
	}
	goto dO
mp:
	if base.B2i32(e0 == 0) != 0 {
		gJ = 1
		goto dS
	}
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = OH
	ail = Fn2487(m, b+3280)
	a = m.M
	gJ = base.B2i32(ail == 0)
	goto dS
dP:
	if Y == 6 {
		goto mq
	}
	ain = Fn2579(m, ahP+701, l1)
	a = m.M
	aio = m.ExcPending
	if aio != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ain)
mq:
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = OM
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = Z
	lN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Z
	ON = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = OS
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lN
	OT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = OW
	Fn846(m, b+12528, b+3248, l1, b+3232, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	aip = m.ExcPending
	if aip != 0 {
		goto a
	}
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = OY
	aa = 6
	goto y
mh:
	if e1 == 0 {
		aa = Y
		goto y
	}
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = OK
	aim = Fn2487(m, b+3264)
	a = m.M
	if aim == 0 {
		aa = Y
		goto y
	}
	goto dP
eS:
	aiy = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	aiz = 0
	aiA = *(*int32)(unsafe.Add(a, _consts[57]))
	aiB = *(*int32)(unsafe.Add(a, _consts[60]))
	aiC = *(*int32)(unsafe.Add(a, uint32(aiA+aiB+dU*24)+8))
	qJ = aiC + 8
	gK = cx
	gL = aiy
	dW = dU
	goto eT
aO:
	lR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lR
	goto aP
eV:
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+-1))))
	if aiJ&4 == 0 {
		S = N
		goto k
	}
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if lQ == 5 {
		S = N
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lQ
	aiK = *(*int32)(unsafe.Add(a, uint32(aN+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(aiK)
	goto eX
eW:
	if bk&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bk)), float64(2.251799813685248e+15))
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bk))
	goto aP
L:
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Pf
	gO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gO == 72 {
		goto mr
	}
	if gO != 7 {
		goto ms
	}
	ao8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if gK != base.I32_trunc_sat_f64_u(ao8) {
		goto A
	}
	aiQ = int32(*(*uint16)(unsafe.Add(a, uint32(qK)+6)))
	if dW != aiQ {
		goto A
	}
	aiR = *(*int32)(unsafe.Add(a, uint32(aN+-5)))
	ao9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if aiR != base.I32_trunc_sat_f64_u(ao9) {
		goto A
	}
	aiS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	aiT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if aiS != aiT {
		goto A
	}
	aiU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+-1))))
	if aiU&1 != 0 {
		goto A
	}
	Pg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Ph
	aiV = m.G0
	D = aiV - 48
	m.G0 = D
	qL = *(*int32)(unsafe.Add(a, _consts[57]))
	apa = *(*float64)(unsafe.Add(a, uint32(b+2976)))
	qM = qL + base.I32_trunc_sat_f64_u(apa)
	aiW = *(*int32)(unsafe.Add(a, uint32(qM)+12))
	gP = qL + aiW
	aiX = int32(*(*uint16)(unsafe.Add(a, uint32(qM)+6)))
	if aiX != 0 {
		goto mt
	}
	qN = gP + aO*20
	uc = *(*float64)(unsafe.Add(a, uint32(qN)+8))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(qN)+17)))
	if b8 != 58 {
		goto mu
	}
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = b8
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = uc
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = b8
	lT = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = lT
	*(*int64)(unsafe.Add(a, uint32(D))) = lT
	Fn2591(m, D+32, D)
	a = m.M
	Pi = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Pj
dT:
	m.G0 = D + 48
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Pm
mv:
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = PQ
	qR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if qR != 72 {
		goto mw
	}
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if PR != 1 {
		goto b9
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(cQ, float64(-1)) == 0 {
		goto dU
	}
	if base.F64_lt(cQ, float64(4.294967296e+09)) == 0 {
		goto dU
	}
	bL = base.I32_trunc_sat_f64_u(cQ)
mx:
	if 2147483646 < uint32(bL) {
		goto dV
	}
	if base.F64_ne(cQ, base.F64_convert_i32_u(bL)) != 0 {
		goto dV
	}
	apd = *(*float64)(unsafe.Add(a, uint32(l4)))
	qT = base.I32_trunc_sat_f64_u(apd)
	gR = c + qT
	ai5 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if uint32(ai5) <= uint32(bL) {
		goto ca
	}
	ai6 = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	if uint32(ai6) <= uint32(bL) {
		goto ca
	}
	ai7 = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	bm = *(*int64)(unsafe.Add(a, uint32(c+ai7+bL<<3)))
	if bm == 0 {
		goto ca
	}
	if 18444492273895866367 < uint64(bm) {
		goto my
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bm
cb:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lY
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Qb
	if base.I32_wrap_i64(lY) != 0 {
		goto mz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = base.F64_convert_i32_u(qT)
	lZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lZ
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Qc
	Fn1583(m, b+12528, b+2800, bL)
	a = m.M
	ajb = m.ExcPending
	if ajb != 0 {
		goto a
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Qe
mz:
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Qg
cc:
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Qm
	Fn2612(m, b+12528, b+2784, 67016, 1473560)
	a = m.M
	ajc = m.ExcPending
	if ajc != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = l6
	Qn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Qo = *(*int64)(unsafe.Add(a, uint32(l5)))
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Qq
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Qo
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Qn
	Fn1682(m, b+12528, b+2768, b+2752, b+2736)
	a = m.M
	ajd = m.ExcPending
	if ajd != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = da
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = da
	if 1 < uint64(da+-1) {
		goto mA
	}
	ud = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ue = float64(0)
	if base.F64_gt(ud, ue)|base.F64_lt(ud, ue) == 1 {
		goto dW
	}
cd:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e2
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Qx
	if 1 < uint64(e2+-1) {
		goto mB
	}
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ui = float64(0)
	if base.F64_gt(uh, ui)|base.F64_lt(uh, ui) == 1 {
		goto dX
	}
ce:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if 1 < uint64(md+-1) {
		goto mC
	}
	ul = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	um = float64(0)
	if base.F64_gt(ul, um)|base.F64_lt(ul, um) == 1 {
		goto dY
	}
	S = N
	goto k
eZ:
	if lS == 0 {
		S = N
		goto k
	}
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Pd
	aiP = Fn2487(m, b+3040)
	a = m.M
	if aiP == 0 {
		S = N
		goto k
	}
	goto L
au:
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = PO
	goto mv
av:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lV
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = PH
	if base.I32_wrap_i64(lV) != 0 {
		goto mD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = base.F64_convert_i32_u(qQ)
	lW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = lW
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = PI
	Fn1583(m, b+12528, b+2992, bK)
	a = m.M
	ai4 = m.ExcPending
	if ai4 != 0 {
		goto a
	}
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = PJ
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = PK
mD:
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = PM
	goto au
cf:
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lU
	goto av
A:
	PB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = PE
	Fn1683(m, b+12528, b+2960, b+2944)
	a = m.M
	ai3 = m.ExcPending
	if ai3 != 0 {
		goto a
	}
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = PG
	goto au
ms:
	if gO&-129 != 67 {
		goto A
	}
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if Pu != 1 {
		goto A
	}
	Pv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Py
	Fn1086(m, b+12528, b+2928, b+2912)
	a = m.M
	ai2 = m.ExcPending
	if ai2 != 0 {
		goto a
	}
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = PA
	goto au
mr:
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if Pn != 1 {
		goto A
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(cP, float64(-1)) == 0 {
		goto dZ
	}
	if base.F64_lt(cP, float64(4.294967296e+09)) == 0 {
		goto dZ
	}
	bK = base.I32_trunc_sat_f64_u(cP)
mE:
	if 2147483646 < uint32(bK) {
		goto d0
	}
	if base.F64_ne(cP, base.F64_convert_i32_u(bK)) != 0 {
		goto d0
	}
	apc = *(*float64)(unsafe.Add(a, uint32(l5)))
	qQ = base.I32_trunc_sat_f64_u(apc)
	gQ = c + qQ
	aiY = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if uint32(aiY) <= uint32(bK) {
		goto cf
	}
	aiZ = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	if uint32(aiZ) <= uint32(bK) {
		goto cf
	}
	ai0 = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	bl = *(*int64)(unsafe.Add(a, uint32(c+ai0+bK<<3)))
	if bl == 0 {
		goto cf
	}
	if 18444492273895866367 < uint64(bl) {
		goto mF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bl
	goto av
mt:
	qO = aO << 3
	Pk = int64(*(*uint8)(unsafe.Add(a, uint32(gP+aO+qO&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Pk
	apb = *(*float64)(unsafe.Add(a, uint32(gP+qO+aO&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apb
	goto dT
mu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uc
	goto dT
dZ:
	if base.F64_gt(cP, float64(0)) != 0 {
		goto mG
	}
	qP = 0
mH:
	bK = qP
	goto mE
mG:
	qP = -1
	goto mH
d0:
	Po = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Pr
	Fn1683(m, b+12528, b+3024, b+3008)
	a = m.M
	ai1 = m.ExcPending
	if ai1 != 0 {
		goto a
	}
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Pt
	goto au
mF:
	if bl&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bl)), float64(2.251799813685248e+15))
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bl))
	goto av
ca:
	lX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lX
	goto cb
b9:
	P5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = P8
	Fn1683(m, b+12528, b+2864, b+2848)
	a = m.M
	aja = m.ExcPending
	if aja != 0 {
		goto a
	}
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Qa
	goto cc
mw:
	if qR&-129 != 67 {
		goto b9
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if PY != 1 {
		goto b9
	}
	PZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = PZ
	P0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = P2
	Fn1086(m, b+12528, b+2896, b+2880)
	a = m.M
	ai9 = m.ExcPending
	if ai9 != 0 {
		goto a
	}
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P4
	goto cc
dU:
	if base.F64_gt(cQ, float64(0)) != 0 {
		goto mI
	}
	qS = 0
mJ:
	bL = qS
	goto mx
mI:
	qS = -1
	goto mJ
dV:
	PS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = PV
	Fn1683(m, b+12528, b+2832, b+2816)
	a = m.M
	ai8 = m.ExcPending
	if ai8 != 0 {
		goto a
	}
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = PX
	goto cc
my:
	if bm&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bm)), float64(2.251799813685248e+15))
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bm))
	goto cb
dW:
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	ug = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if ma != 1 {
		goto mK
	}
	dX = base.B2i32(l9 != 1) | base.F64_ne(uf, ug)
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(dX)
	goto cd
mA:
	if da == 0 {
		goto cd
	}
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Qs
	aje = Fn2487(m, b+2720)
	a = m.M
	if aje == 0 {
		goto cd
	}
	goto dW
mK:
	qU = base.I32_wrap_i64(l9)
	qV = base.I32_wrap_i64(ma)
	if qV&-129 != 67 {
		goto mL
	}
	if qU&-129 == 67 {
		Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Qt
		Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Qu
		Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Qv
		Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Qw
		ajf = Fn2594(m, b+2704, b+2688)
		a = m.M
		dX = base.B2i32(ajf == 0)
		goto cg
	}
mL:
	if qV != qU {
		dX = 1
		goto cg
	}
	dX = base.B2i32(base.I32_trunc_sat_f64_u(uf) != base.I32_trunc_sat_f64_u(ug))
	goto cg
dX:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(mb == 0) == 0 {
		goto mM
	}
	ew = float64(0)
mN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ew
	uj = float64(0)
	if base.F64_gt(ew, uj)|base.F64_lt(ew, uj) != 0 {
		goto mO
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(mc == 0) == 0 {
		goto mP
	}
	uk = float64(0)
mQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uk
mO:
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = QB
	goto ce
mB:
	if e2 == 0 {
		goto ce
	}
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Qz
	ajg = Fn2487(m, b+2672)
	a = m.M
	if ajg == 0 {
		goto ce
	}
	goto dX
mM:
	ape = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ew = base.F64_convert_i32_u(base.B2i32(mb != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ape) != 0))
	goto mN
mP:
	apf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	uk = base.F64_convert_i32_u(base.B2i32(mc != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apf) != 0))
	goto mQ
dY:
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = QF
	aji = Fn2593(m, b+2640, 69488, 8)
	a = m.M
	if aji != 0 {
		goto mR
	}
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = QH
	ajj = Fn2593(m, b+2624, 92888, 23)
	a = m.M
	if ajj == 0 {
		goto mS
	}
mR:
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if me == 0 {
		S = N
		goto k
	}
	if me != 7 {
		goto mT
	}
	apg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(apg) == 0 {
		S = N
		goto k
	}
mT:
	qW = 72
	qX = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(qX<<1)+uint32(_consts[370]))))
	gS = qX * 12
	dY = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[371])))
	ajk = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[372])))
	if uint32(ajk) <= uint32(dY) {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[371]))) = dY + qY
	ajl = *(*int32)(unsafe.Add(a, _consts[373]))
	*(*uint8)(unsafe.Add(a, uint32(ajl+int32(uint32(dY)>>4)))) = uint8(qW)
	bV = dY
mV:
	dZ = c + bV
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = bV + 16
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qZ
	mf = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = mf
	mg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mf
	Fn2574(m, bV, qZ, b+2608)
	a = m.M
	ajn = m.ExcPending
	if ajn != 0 {
		goto a
	}
	QI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = QJ
	Fn2575(m, bV, 1, b+2592)
	a = m.M
	ajo = m.ExcPending
	if ajo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 2
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = am
	mh = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = mh
	mi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = mi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = base.F64_convert_i32_u(bV)
	mj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mj
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = QK
	Fn776(m, b+12528, b+2576, b+2560, b+2544, b+2528)
	a = m.M
	ajp = m.ExcPending
	if ajp != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ml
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
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = O
	Fn984(m, b+11104, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	ajq = m.ExcPending
	if ajq != 0 {
		goto a
	}
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = QM
	Fn2499(m, b+2448)
	a = m.M
	ajr = m.ExcPending
	if ajr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	if md == 0 {
		S = N
		goto k
	}
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = QD
	ajh = Fn2487(m, b+2656)
	a = m.M
	if ajh == 0 {
		S = N
		goto k
	}
	goto dY
mS:
	if N == 6 {
		goto mW
	}
	ajs = Fn2579(m, aiF+701, l1)
	a = m.M
	ajt = m.ExcPending
	if ajt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(ajs)
mW:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = an
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = QO
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = an
	QP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Q0
	Fn846(m, b+12528, b+2432, l1, b+2416, b+2400, b+2384, b+2368, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	aju = m.ExcPending
	if aju != 0 {
		goto a
	}
	S = 6
	goto k
mU:
	ajm = Fn2503(m, qY, qW)
	a = m.M
	bV = ajm
	goto mV
cK:
	mn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mn
	Q5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Q5
	q3 = 0
	if base.I32_wrap_i64(mn) != 7 {
		d1 = q3
		goto ch
	}
	aph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cy = base.I32_trunc_sat_f64_u(aph)
	q4 = i + cy
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(q4)+6)))
	if d0 == 0 {
		d1 = cy
		goto ch
	}
	Q6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Q7
	ajz = Fn1158(m, b+2192)
	a = m.M
	ajA = m.ExcPending
	if ajA != 0 {
		goto a
	}
	if ajz != 0 {
		d1 = cy
		goto ch
	}
	ajB = 0
	ajC = *(*int32)(unsafe.Add(a, _consts[57]))
	ajD = *(*int32)(unsafe.Add(a, _consts[60]))
	ajE = int32(*(*uint8)(unsafe.Add(a, uint32(ajC+ajD+d0*24)+22)))
	if ajE == 0 {
		goto mX
	}
	d1 = cy
ch:
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Q9
	Fn1005(m, b+12528, b+2176)
	a = m.M
	ajF = m.ExcPending
	if ajF != 0 {
		goto a
	}
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Rb
	api = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	q5 = base.I32_trunc_sat_f64_u(api)
	ajG = *(*int32)(unsafe.Add(a, uint32(i+q5)))
	q6 = q5
	gT = q3
	gU = d1
	d2 = 65536
	gV = ajG
mY:
	ajM = *(*int32)(unsafe.Add(a, _consts[63]))
	if gV == 0 {
		rh = gT
		goto mZ
	}
	gW = i + q6
	q7 = i + gU
	q8 = 0
	aP = q8
	d3 = gT
	gX = q8
m0:
	if d2 != 65536 {
		goto m1
	}
	ajN = *(*int32)(unsafe.Add(a, uint32(gW)))
	if uint32(ajN) <= uint32(aP) {
		goto ci
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if uint32(ajO) <= uint32(aP) {
		goto ci
	}
	ajP = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(i+(gX+ajP))))
	if bn == 0 {
		goto ci
	}
	if 18444492273895866367 < uint64(bn) {
		goto m2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bn
cj:
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Rd
m3:
	ajS = int32(*(*uint16)(unsafe.Add(a, uint32(q7)+6)))
	if d2 == ajS {
		goto aw
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ajT != 7 {
		goto m4
	}
	ajU = *(*int32)(unsafe.Add(a, _consts[63]))
	if ajU == ajM {
		goto aw
	}
m4:
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Rh
	Fn1523(m, b+10992, b+2160, b+2144)
	a = m.M
	ajV = m.ExcPending
	if ajV != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141])))
	if 1 < uint64(mq+-1) {
		goto m5
	}
	up = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	uq = float64(0)
	if base.F64_gt(up, uq)|base.F64_lt(up, uq) == 1 {
		goto aw
	}
B:
	rf = d3 + 12
	rg = aP + 1
	if gV != rg {
		aP = rg
		d3 = rf
		gX = gX + 8
		goto m0
	}
	rh = rf
mZ:
	mA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mA
	SE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = SE
	if base.I32_wrap_i64(mA) != 7 {
		d5 = 0
		goto ck
	}
	app = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cz = base.I32_trunc_sat_f64_u(app)
	ri = i + cz
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(ri)+6)))
	if d4 == 0 {
		d5 = cz
		goto ck
	}
	SF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = SG
	akm = Fn1158(m, b+1696)
	a = m.M
	akn = m.ExcPending
	if akn != 0 {
		goto a
	}
	if akm != 0 {
		d5 = cz
		goto ck
	}
	ako = 0
	akp = *(*int32)(unsafe.Add(a, _consts[57]))
	akq = *(*int32)(unsafe.Add(a, _consts[60]))
	akr = int32(*(*uint8)(unsafe.Add(a, uint32(akp+akq+d4*24)+22)))
	if akr == 0 {
		goto m6
	}
	d5 = cz
ck:
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = SI
	Fn1005(m, b+12528, b+1680)
	a = m.M
	aks = m.ExcPending
	if aks != 0 {
		goto a
	}
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = SK
	apq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	akt = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(apq))))
	rj = rh
	g4 = akt
	d6 = 65536
	g5 = d5
m7:
	akz = *(*int32)(unsafe.Add(a, _consts[63]))
	if g4 == 0 {
		goto i
	}
	rk = i + g5
	aQ = rj + i + 9
	aR = 0
	g6 = i
m8:
	if d6 != 65536 {
		goto m9
	}
	apr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	g7 = i + base.I32_trunc_sat_f64_u(apr)
	akA = *(*int32)(unsafe.Add(a, uint32(g7)))
	if uint32(akA) <= uint32(aR) {
		goto cl
	}
	akB = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	if uint32(akB) <= uint32(aR) {
		goto cl
	}
	akC = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(g6+akC)))
	if bp == 0 {
		goto cl
	}
	if 18444492273895866367 < uint64(bp) {
		goto na
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bp
cm:
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = SM
nb:
	akF = int32(*(*uint16)(unsafe.Add(a, uint32(rk)+6)))
	if d6 == akF {
		goto ax
	}
	akG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if akG != 7 {
		goto nc
	}
	akH = *(*int32)(unsafe.Add(a, _consts[63]))
	if akH == akz {
		goto ax
	}
nc:
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = SQ
	Fn1523(m, b+10944, b+1664, b+1648)
	a = m.M
	akI = m.ExcPending
	if akI != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	if 1 < uint64(mD+-1) {
		goto nd
	}
	uB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	uC = float64(0)
	if base.F64_gt(uB, uC)|base.F64_lt(uB, uC) == 1 {
		goto ax
	}
I:
	rx = aR + 1
	if g4 != rx {
		aQ = aQ + 12
		aR = rx
		g6 = g6 + 8
		goto m8
	}
	goto i
eB:
	if mm == 0 {
		ajw = *(*int32)(unsafe.Add(a, _consts[57]))
		e = ajw
		goto p
	}
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Q4
	ajx = 0
	q2 = *(*int32)(unsafe.Add(a, _consts[57]))
	ajy = Fn2487(m, b+2208)
	a = m.M
	if ajy == ajx {
		e = q2
		goto p
	}
	i = q2
	goto cK
mX:
	ajH = int32(*(*uint16)(unsafe.Add(a, uint32(q4))))
	ajI = 0
	ajJ = *(*int32)(unsafe.Add(a, _consts[57]))
	ajK = *(*int32)(unsafe.Add(a, _consts[60]))
	ajL = *(*int32)(unsafe.Add(a, uint32(ajJ+ajK+d0*24)+8))
	q6 = 0
	gT = ajL + 8
	gU = cy
	d2 = d0
	gV = ajH
	goto mY
ci:
	mp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mp
	goto cj
m1:
	gY = i + d3
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+8))))
	if ajQ&4 == 0 {
		goto B
	}
	mo = int64(*(*uint8)(unsafe.Add(a, uint32(gY+9))))
	if mo == 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mo
	ajR = *(*int32)(unsafe.Add(a, uint32(gY+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(ajR)
	goto m3
m2:
	if bn&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bn)), float64(2.251799813685248e+15))
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bn))
	goto cj
aw:
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Rl
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gZ == 72 {
		goto ne
	}
	if gZ != 7 {
		goto nf
	}
	apj = *(*float64)(unsafe.Add(a, uint32(l4)))
	if gU != base.I32_trunc_sat_f64_u(apj) {
		goto C
	}
	ajX = int32(*(*uint16)(unsafe.Add(a, uint32(q7)+6)))
	if d2 != ajX {
		goto C
	}
	g0 = i + d3
	ajY = *(*int32)(unsafe.Add(a, uint32(g0+4)))
	apk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if ajY != base.I32_trunc_sat_f64_u(apk) {
		goto C
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+9))))
	if ajZ != aj0 {
		goto C
	}
	aj1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+8))))
	if aj1&1 != 0 {
		goto C
	}
	Rm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Rn
	aj2 = m.G0
	E = aj2 - 48
	m.G0 = E
	q9 = *(*int32)(unsafe.Add(a, _consts[57]))
	apl = *(*float64)(unsafe.Add(a, uint32(b+2064)))
	ra = q9 + base.I32_trunc_sat_f64_u(apl)
	aj3 = *(*int32)(unsafe.Add(a, uint32(ra)+12))
	g1 = q9 + aj3
	aj4 = int32(*(*uint16)(unsafe.Add(a, uint32(ra)+6)))
	if aj4 != 0 {
		goto ng
	}
	rb = g1 + aP*20
	ur = *(*float64)(unsafe.Add(a, uint32(rb)+8))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(rb)+17)))
	if b9 != 58 {
		goto nh
	}
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = b9
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = ur
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = b9
	mr = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = mr
	*(*int64)(unsafe.Add(a, uint32(E))) = mr
	Fn2591(m, E+32, E)
	a = m.M
	Ro = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Rp
d1:
	m.G0 = E + 48
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Rs
ni:
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = R0
	Fn2612(m, b+12528, b+1984, 67016, 1473632)
	a = m.M
	akc = m.ExcPending
	if akc != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mv
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = R4
	Fn1682(m, b+12528, b+1968, b+1952, b+1936)
	a = m.M
	akd = m.ExcPending
	if akd != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = db
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = db
	if 1 < uint64(db+-1) {
		goto nj
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	ut = float64(0)
	if base.F64_gt(us, ut)|base.F64_lt(us, ut) == 1 {
		goto d2
	}
cn:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e3
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = R7
	if 1 < uint64(e3+-1) {
		goto nk
	}
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uw = float64(0)
	if base.F64_gt(uv, uw)|base.F64_lt(uv, uw) == 1 {
		goto d3
	}
co:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e5
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Sl
	if 1 < uint64(e5+-1) {
		goto nl
	}
	uz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	uA = float64(0)
	if base.F64_gt(uz, uA)|base.F64_lt(uz, uA) == 1 {
		goto d4
	}
	goto B
m5:
	if mq == 0 {
		goto B
	}
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = Rj
	ajW = Fn2487(m, b+2128)
	a = m.M
	if ajW == 0 {
		goto B
	}
	goto aw
ay:
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = RU
	goto ni
az:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mt
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = RN
	if base.I32_wrap_i64(mt) != 0 {
		goto nm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = base.F64_convert_i32_u(re)
	mu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mu
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = RO
	Fn1583(m, b+12528, b+2080, bM)
	a = m.M
	akb = m.ExcPending
	if akb != 0 {
		goto a
	}
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = RQ
nm:
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = RS
	goto ay
cp:
	ms = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ms
	goto az
C:
	RH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = RK
	Fn1683(m, b+12528, b+2048, b+2032)
	a = m.M
	aka = m.ExcPending
	if aka != 0 {
		goto a
	}
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = RM
	goto ay
nf:
	if gZ&-129 != 67 {
		goto C
	}
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if RA != 1 {
		goto C
	}
	RB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = RE
	Fn1086(m, b+12528, b+2016, b+2000)
	a = m.M
	aj9 = m.ExcPending
	if aj9 != 0 {
		goto a
	}
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = RG
	goto ay
ne:
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if Rt != 1 {
		goto C
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if base.F64_gt(cR, float64(-1)) == 0 {
		goto d5
	}
	if base.F64_lt(cR, float64(4.294967296e+09)) == 0 {
		goto d5
	}
	bM = base.I32_trunc_sat_f64_u(cR)
nn:
	if 2147483646 < uint32(bM) {
		goto d6
	}
	if base.F64_ne(cR, base.F64_convert_i32_u(bM)) != 0 {
		goto d6
	}
	apn = *(*float64)(unsafe.Add(a, uint32(l4)))
	re = base.I32_trunc_sat_f64_u(apn)
	g2 = i + re
	aj5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(aj5) <= uint32(bM) {
		goto cp
	}
	aj6 = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if uint32(aj6) <= uint32(bM) {
		goto cp
	}
	aj7 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	bo = *(*int64)(unsafe.Add(a, uint32(i+aj7+bM<<3)))
	if bo == 0 {
		goto cp
	}
	if 18444492273895866367 < uint64(bo) {
		goto no
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bo
	goto az
ng:
	rc = aP << 3
	Rq = int64(*(*uint8)(unsafe.Add(a, uint32(g1+aP+rc&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Rq
	apm = *(*float64)(unsafe.Add(a, uint32(g1+rc+aP&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apm
	goto d1
nh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ur
	goto d1
d5:
	if base.F64_gt(cR, float64(0)) != 0 {
		goto np
	}
	rd = 0
nq:
	bM = rd
	goto nn
np:
	rd = -1
	goto nq
d6:
	Ru = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Rx
	Fn1683(m, b+12528, b+2112, b+2096)
	a = m.M
	aj8 = m.ExcPending
	if aj8 != 0 {
		goto a
	}
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Rz
	goto ay
no:
	if bo&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bo)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bo))
	goto az
d2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	akf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	apo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if akf|base.I32_trunc_sat_f64_u(apo) != 0 {
		goto nr
	}
	uu = float64(0)
ns:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = uu
	goto cn
nj:
	if db == 0 {
		goto cn
	}
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = R6
	ake = Fn2487(m, b+1920)
	a = m.M
	if ake == 0 {
		goto cn
	}
	goto d2
nr:
	uu = float64(1)
	goto ns
d3:
	Sa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Sd
	Fn2612(m, b+12528, b+1888, 67016, 1473704)
	a = m.M
	akh = m.ExcPending
	if akh != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = my
	Se = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Sf = *(*int64)(unsafe.Add(a, uint32(l5)))
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Sh
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Sf
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Se
	Fn1682(m, b+12528, b+1872, b+1856, b+1840)
	a = m.M
	aki = m.ExcPending
	if aki != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e4
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Si
	if 1 < uint64(e4+-1) {
		goto nt
	}
	ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	uy = float64(0)
	g3 = base.F64_gt(ux, uy) | base.F64_lt(ux, uy) ^ 1
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(g3)
	goto co
nk:
	if e3 == 0 {
		goto co
	}
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = R9
	akg = Fn2487(m, b+1904)
	a = m.M
	if akg == 0 {
		goto co
	}
	goto d3
nt:
	if base.B2i32(e4 == 0) != 0 {
		g3 = 1
		goto d7
	}
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Sk
	akj = Fn2487(m, b+1824)
	a = m.M
	g3 = base.B2i32(akj == 0)
	goto d7
d4:
	So = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Sr
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = dc
	Ss = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Sx
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dc
	Sy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = SB
	Fn847(m, b+12528, l1, b+1792, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	akl = m.ExcPending
	if akl != 0 {
		goto a
	}
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = SD
	goto B
nl:
	if e5 == 0 {
		goto B
	}
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Sn
	akk = Fn2487(m, b+1808)
	a = m.M
	if akk == 0 {
		goto B
	}
	goto d4
m6:
	aku = int32(*(*uint16)(unsafe.Add(a, uint32(ri))))
	akv = 0
	akw = *(*int32)(unsafe.Add(a, _consts[57]))
	akx = *(*int32)(unsafe.Add(a, _consts[60]))
	aky = *(*int32)(unsafe.Add(a, uint32(akw+akx+d4*24)+8))
	rj = aky + 8
	g4 = aku
	d6 = d4
	g5 = cz
	goto m7
cl:
	mC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mC
	goto cm
m9:
	akD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+-1))))
	if akD&4 == 0 {
		goto I
	}
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mB == 5 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mB
	akE = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(akE)
	goto nb
na:
	if bp&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bp)), float64(2.251799813685248e+15))
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bp))
	goto cm
ax:
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = SU
	g8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if g8 == 72 {
		goto nu
	}
	if g8 != 7 {
		goto nv
	}
	aps = *(*float64)(unsafe.Add(a, uint32(l5)))
	if g5 != base.I32_trunc_sat_f64_u(aps) {
		goto D
	}
	akK = int32(*(*uint16)(unsafe.Add(a, uint32(rk)+6)))
	if d6 != akK {
		goto D
	}
	akL = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	apt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if akL != base.I32_trunc_sat_f64_u(apt) {
		goto D
	}
	akM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	akN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if akM != akN {
		goto D
	}
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+-1))))
	if akO&1 != 0 {
		goto D
	}
	SV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = SW
	akP = m.G0
	F = akP - 48
	m.G0 = F
	rl = *(*int32)(unsafe.Add(a, _consts[57]))
	apu = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	rm = rl + base.I32_trunc_sat_f64_u(apu)
	akQ = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	g9 = rl + akQ
	akR = int32(*(*uint16)(unsafe.Add(a, uint32(rm)+6)))
	if akR != 0 {
		goto nw
	}
	rn = g9 + aR*20
	uD = *(*float64)(unsafe.Add(a, uint32(rn)+8))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(rn)+17)))
	if ca != 58 {
		goto nx
	}
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ca
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = uD
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = ca
	mE = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = mE
	*(*int64)(unsafe.Add(a, uint32(F))) = mE
	Fn2591(m, F+32, F)
	a = m.M
	SX = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = SY
d8:
	m.G0 = F + 48
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = S1
ny:
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Tv
	rr = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if rr != 72 {
		goto nz
	}
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if Tw != 1 {
		goto cq
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_gt(cT, float64(-1)) == 0 {
		goto d9
	}
	if base.F64_lt(cT, float64(4.294967296e+09)) == 0 {
		goto d9
	}
	bO = base.I32_trunc_sat_f64_u(cT)
nA:
	if 2147483646 < uint32(bO) {
		goto ea
	}
	if base.F64_ne(cT, base.F64_convert_i32_u(bO)) != 0 {
		goto ea
	}
	apx = *(*float64)(unsafe.Add(a, uint32(l4)))
	rt = base.I32_trunc_sat_f64_u(apx)
	hb = i + rt
	akZ = *(*int32)(unsafe.Add(a, uint32(hb)))
	if uint32(akZ) <= uint32(bO) {
		goto cr
	}
	ak0 = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	if uint32(ak0) <= uint32(bO) {
		goto cr
	}
	ak1 = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	br = *(*int64)(unsafe.Add(a, uint32(i+ak1+bO<<3)))
	if br == 0 {
		goto cr
	}
	if 18444492273895866367 < uint64(br) {
		goto nB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = br
cs:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mJ
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TQ
	if base.I32_wrap_i64(mJ) != 0 {
		goto nC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = base.F64_convert_i32_u(rt)
	mK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mK
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = TR
	Fn1583(m, b+12528, b+1392, bO)
	a = m.M
	ak5 = m.ExcPending
	if ak5 != 0 {
		goto a
	}
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TT
nC:
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TV
ct:
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = T1
	Fn2612(m, b+12528, b+1376, 67016, 1473776)
	a = m.M
	ak6 = m.ExcPending
	if ak6 != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mL
	T2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	T3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T2
	Fn1682(m, b+12528, b+1360, b+1344, b+1328)
	a = m.M
	ak7 = m.ExcPending
	if ak7 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e6
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = T6
	if 1 < uint64(e6+-1) {
		goto nD
	}
	uE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uF = float64(0)
	hc = base.F64_gt(uE, uF) | base.F64_lt(uE, uF) ^ 1
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	hz = base.F64_convert_i32_u(hc)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hz
	uG = float64(0)
	if base.F64_gt(hz, uG)|base.F64_lt(hz, uG) != 0 {
		goto nE
	}
	uH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	uI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if mO != 1 {
		goto nF
	}
	d7 = base.B2i32(mN == 1) & base.F64_eq(uH, uI)
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_s(d7)
nE:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e7
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Ud
	if 1 < uint64(e7+-1) {
		goto nG
	}
	uJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	uK = float64(0)
	if base.F64_gt(uJ, uK)|base.F64_lt(uJ, uK) != 1 {
		goto cv
	}
ec:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e8
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Ui
	if 1 < uint64(e8+-1) {
		goto nH
	}
	uN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	uO = float64(0)
	if base.F64_gt(uN, uO)|base.F64_lt(uN, uO) != 1 {
		goto cw
	}
	goto I
nd:
	if mD == 0 {
		goto I
	}
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = SS
	akJ = Fn2487(m, b+1632)
	a = m.M
	if akJ == 0 {
		goto I
	}
	goto ax
aA:
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Tt
	goto ny
aB:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mG
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Tm
	if base.I32_wrap_i64(mG) != 0 {
		goto nI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = base.F64_convert_i32_u(rq)
	mH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mH
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Tn
	Fn1583(m, b+12528, b+1584, bN)
	a = m.M
	akY = m.ExcPending
	if akY != 0 {
		goto a
	}
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Tp
nI:
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Tr
	goto aA
cx:
	mF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mF
	goto aB
D:
	Tg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Tj
	Fn1683(m, b+12528, b+1552, b+1536)
	a = m.M
	akX = m.ExcPending
	if akX != 0 {
		goto a
	}
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Tl
	goto aA
nv:
	if g8&-129 != 67 {
		goto D
	}
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if S9 != 1 {
		goto D
	}
	Ta = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Td
	Fn1086(m, b+12528, b+1520, b+1504)
	a = m.M
	akW = m.ExcPending
	if akW != 0 {
		goto a
	}
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Tf
	goto aA
nu:
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if S2 != 1 {
		goto D
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_gt(cS, float64(-1)) == 0 {
		goto ed
	}
	if base.F64_lt(cS, float64(4.294967296e+09)) == 0 {
		goto ed
	}
	bN = base.I32_trunc_sat_f64_u(cS)
nJ:
	if 2147483646 < uint32(bN) {
		goto ee
	}
	if base.F64_ne(cS, base.F64_convert_i32_u(bN)) != 0 {
		goto ee
	}
	apw = *(*float64)(unsafe.Add(a, uint32(l5)))
	rq = base.I32_trunc_sat_f64_u(apw)
	ha = i + rq
	akS = *(*int32)(unsafe.Add(a, uint32(ha)))
	if uint32(akS) <= uint32(bN) {
		goto cx
	}
	akT = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	if uint32(akT) <= uint32(bN) {
		goto cx
	}
	akU = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	bq = *(*int64)(unsafe.Add(a, uint32(i+akU+bN<<3)))
	if bq == 0 {
		goto cx
	}
	if 18444492273895866367 < uint64(bq) {
		goto nK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bq
	goto aB
nw:
	ro = aR << 3
	SZ = int64(*(*uint8)(unsafe.Add(a, uint32(g9+aR+ro&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = SZ
	apv = *(*float64)(unsafe.Add(a, uint32(g9+ro+aR&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apv
	goto d8
nx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uD
	goto d8
ed:
	if base.F64_gt(cS, float64(0)) != 0 {
		goto nL
	}
	rp = 0
nM:
	bN = rp
	goto nJ
nL:
	rp = -1
	goto nM
ee:
	S3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = S6
	Fn1683(m, b+12528, b+1616, b+1600)
	a = m.M
	akV = m.ExcPending
	if akV != 0 {
		goto a
	}
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = S8
	goto aA
nK:
	if bq&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bq)), float64(2.251799813685248e+15))
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bq))
	goto aB
cr:
	mI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mI
	goto cs
cq:
	TK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = TN
	Fn1683(m, b+12528, b+1456, b+1440)
	a = m.M
	ak4 = m.ExcPending
	if ak4 != 0 {
		goto a
	}
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TP
	goto ct
nz:
	if rr&-129 != 67 {
		goto cq
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if TD != 1 {
		goto cq
	}
	TE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = TH
	Fn1086(m, b+12528, b+1488, b+1472)
	a = m.M
	ak3 = m.ExcPending
	if ak3 != 0 {
		goto a
	}
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TJ
	goto ct
d9:
	if base.F64_gt(cT, float64(0)) != 0 {
		goto nN
	}
	rs = 0
nO:
	bO = rs
	goto nA
nN:
	rs = -1
	goto nO
ea:
	Tx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = TA
	Fn1683(m, b+12528, b+1424, b+1408)
	a = m.M
	ak2 = m.ExcPending
	if ak2 != 0 {
		goto a
	}
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TC
	goto ct
nB:
	if br&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(br)), float64(2.251799813685248e+15))
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(br)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(br))
	goto cs
nD:
	if base.B2i32(e6 == 0) != 0 {
		hc = 1
		goto eb
	}
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T8
	ak8 = Fn2487(m, b+1312)
	a = m.M
	hc = base.B2i32(ak8 == 0)
	goto eb
nF:
	ru = base.I32_wrap_i64(mN)
	rv = base.I32_wrap_i64(mO)
	if rv&-129 != 67 {
		goto nP
	}
	if ru&-129 == 67 {
		T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T9
		Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Ua
		Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Ub
		Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Uc
		ak9 = Fn2594(m, b+1296, b+1280)
		a = m.M
		d7 = ak9
		goto cu
	}
nP:
	if rv != ru {
		d7 = 0
		goto cu
	}
	d7 = base.B2i32(base.I32_trunc_sat_f64_u(uH) == base.I32_trunc_sat_f64_u(uI))
	goto cu
cv:
	alb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if alb == 0 {
		goto nQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
ef:
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Uh
	goto ec
nG:
	if e7 == 0 {
		goto cv
	}
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Uf
	ala = Fn2487(m, b+1264)
	a = m.M
	if ala != 0 {
		goto ec
	}
	goto cv
nQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	apy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	rw = base.I32_trunc_sat_f64_u(apy)
	if rw != 0 {
		goto nR
	}
	uL = float64(1)
nS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uL
	if rw != 0 {
		goto ef
	}
	alc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	apz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if alc|base.I32_trunc_sat_f64_u(apz) != 0 {
		goto nT
	}
	uM = float64(1)
nU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uM
	goto ef
nR:
	uL = float64(0)
	goto nS
nT:
	uM = float64(0)
	goto nU
cw:
	Ul = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Uo = *(*int64)(unsafe.Add(a, uint32(l3)))
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Us
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Uo
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Un
	Ut = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Uw
	Fn847(m, b+12528, l1, b+1232, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	ale = m.ExcPending
	if ale != 0 {
		goto a
	}
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Uy
	goto I
nH:
	if e8 == 0 {
		goto cw
	}
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Uk
	ald = Fn2487(m, b+1248)
	a = m.M
	if ald != 0 {
		goto I
	}
	goto cw
eC:
	aln = int32(*(*uint16)(unsafe.Add(a, uint32(rz))))
	alo = 0
	alp = *(*int32)(unsafe.Add(a, _consts[57]))
	alq = *(*int32)(unsafe.Add(a, _consts[60]))
	alr = *(*int32)(unsafe.Add(a, uint32(alp+alq+d8*24)+8))
	rB = 0
	hd = alr + 8
	he = cA
	ea = d8
	hf = aln
	goto eD
eE:
	hg = e + rB
	rC = e + he
	rD = 0
	alt = *(*int32)(unsafe.Add(a, _consts[64]))
	aS = rD
	eb = hd
	hh = rD
	ab = 0
nV:
	if ea != 65536 {
		goto nW
	}
	alu = *(*int32)(unsafe.Add(a, uint32(hg)))
	if uint32(alu) <= uint32(aS) {
		goto cy
	}
	alv = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	if uint32(alv) <= uint32(aS) {
		goto cy
	}
	alw = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	bs = *(*int64)(unsafe.Add(a, uint32(e+(hh+alw))))
	if bs == 0 {
		goto cy
	}
	if 18444492273895866367 < uint64(bs) {
		goto nX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bs
cz:
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = UH
nY:
	alz = int32(*(*uint16)(unsafe.Add(a, uint32(rC)+6)))
	if ea == alz {
		goto aC
	}
	alA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if alA != 7 {
		goto nZ
	}
	alB = *(*int32)(unsafe.Add(a, _consts[63]))
	if alB == als {
		goto aC
	}
nZ:
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = UL
	Fn1523(m, b+10896, b+1104, b+1088)
	a = m.M
	alC = m.ExcPending
	if alC != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	if 1 < uint64(mS+-1) {
		goto n0
	}
	uP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
	uQ = float64(0)
	if base.F64_gt(uP, uQ)|base.F64_lt(uP, uQ) == 1 {
		goto aC
	}
	ad = ab
E:
	rK = eb + 12
	rL = aS + 1
	if hf != rL {
		aS = rL
		eb = rK
		hh = hh + 8
		ab = ad
		goto nV
	}
	rM = rK
	m4 = ad
	goto eF
cy:
	mR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mR
	goto cz
nW:
	hi = e + eb
	alx = int32(*(*uint8)(unsafe.Add(a, uint32(hi+8))))
	if alx&4 == 0 {
		ad = ab
		goto E
	}
	mQ = int64(*(*uint8)(unsafe.Add(a, uint32(hi+9))))
	if mQ == 5 {
		ad = ab
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mQ
	aly = *(*int32)(unsafe.Add(a, uint32(hi+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(aly)
	goto nY
nX:
	if bs&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bs)), float64(2.251799813685248e+15))
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bs))
	goto cz
aC:
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = UP
	hj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hj == 72 {
		goto n1
	}
	if hj != 7 {
		goto n2
	}
	apC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if he != base.I32_trunc_sat_f64_u(apC) {
		goto F
	}
	alE = int32(*(*uint16)(unsafe.Add(a, uint32(rC)+6)))
	if ea != alE {
		goto F
	}
	hk = e + eb
	alF = *(*int32)(unsafe.Add(a, uint32(hk+4)))
	apD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if alF != base.I32_trunc_sat_f64_u(apD) {
		goto F
	}
	alG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	alH = int32(*(*uint8)(unsafe.Add(a, uint32(hk+9))))
	if alG != alH {
		goto F
	}
	alI = int32(*(*uint8)(unsafe.Add(a, uint32(hk+8))))
	if alI&1 != 0 {
		goto F
	}
	UQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = UR
	alJ = m.G0
	G = alJ - 48
	m.G0 = G
	rE = *(*int32)(unsafe.Add(a, _consts[57]))
	apE = *(*float64)(unsafe.Add(a, uint32(b+1008)))
	rF = rE + base.I32_trunc_sat_f64_u(apE)
	alK = *(*int32)(unsafe.Add(a, uint32(rF)+12))
	hl = rE + alK
	alL = int32(*(*uint16)(unsafe.Add(a, uint32(rF)+6)))
	if alL != 0 {
		goto n3
	}
	rG = hl + aS*20
	uR = *(*float64)(unsafe.Add(a, uint32(rG)+8))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(rG)+17)))
	if cb != 58 {
		goto n4
	}
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cb
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = uR
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = cb
	mT = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = mT
	*(*int64)(unsafe.Add(a, uint32(G))) = mT
	Fn2591(m, G+32, G)
	a = m.M
	US = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = UT
eg:
	m.G0 = G + 48
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = UW
n5:
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Vu
	Fn2612(m, b+12528, b+928, 67016, 1473848)
	a = m.M
	alT = m.ExcPending
	if alT != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mX
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Vy
	Fn1682(m, b+12528, b+912, b+896, b+880)
	a = m.M
	alU = m.ExcPending
	if alU != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dd
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dd
	if 1 < uint64(dd+-1) {
		goto n6
	}
	uS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	uT = float64(0)
	if base.F64_gt(uS, uT)|base.F64_lt(uS, uT) == 1 {
		goto eh
	}
cA:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e9
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = VB
	if 1 < uint64(e9+-1) {
		goto n7
	}
	uV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	uW = float64(0)
	if base.F64_gt(uV, uW)|base.F64_lt(uV, uW) == 1 {
		goto ei
	}
cB:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fb
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = VP
	if 1 < uint64(fb+-1) {
		goto n8
	}
	uZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	u0 = float64(0)
	if base.F64_gt(uZ, u0)|base.F64_lt(uZ, u0) == 1 {
		goto ej
	}
	ad = ab
	goto E
n0:
	if mS == 0 {
		ad = ab
		goto E
	}
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = UN
	alD = Fn2487(m, b+1072)
	a = m.M
	if alD == 0 {
		ad = ab
		goto E
	}
	goto aC
aD:
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Vo
	goto n5
aE:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mV
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Vh
	if base.I32_wrap_i64(mV) != 0 {
		goto n9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = base.F64_convert_i32_u(rJ)
	mW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mW
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Vi
	Fn1583(m, b+12528, b+1024, bP)
	a = m.M
	alS = m.ExcPending
	if alS != 0 {
		goto a
	}
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Vk
n9:
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vm
	goto aD
cC:
	mU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mU
	goto aE
F:
	Vb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Ve
	Fn1683(m, b+12528, b+992, b+976)
	a = m.M
	alR = m.ExcPending
	if alR != 0 {
		goto a
	}
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vg
	goto aD
n2:
	if hj&-129 != 67 {
		goto F
	}
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if U4 != 1 {
		goto F
	}
	U5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U8
	Fn1086(m, b+12528, b+960, b+944)
	a = m.M
	alQ = m.ExcPending
	if alQ != 0 {
		goto a
	}
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Va
	goto aD
n1:
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if UX != 1 {
		goto F
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if base.F64_gt(cU, float64(-1)) == 0 {
		goto ek
	}
	if base.F64_lt(cU, float64(4.294967296e+09)) == 0 {
		goto ek
	}
	bP = base.I32_trunc_sat_f64_u(cU)
oa:
	if 2147483646 < uint32(bP) {
		goto el
	}
	if base.F64_ne(cU, base.F64_convert_i32_u(bP)) != 0 {
		goto el
	}
	apG = *(*float64)(unsafe.Add(a, uint32(l4)))
	rJ = base.I32_trunc_sat_f64_u(apG)
	hm = e + rJ
	alM = *(*int32)(unsafe.Add(a, uint32(hm)))
	if uint32(alM) <= uint32(bP) {
		goto cC
	}
	alN = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if uint32(alN) <= uint32(bP) {
		goto cC
	}
	alO = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(e+alO+bP<<3)))
	if bt == 0 {
		goto cC
	}
	if 18444492273895866367 < uint64(bt) {
		goto ob
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bt
	goto aE
n3:
	rH = aS << 3
	UU = int64(*(*uint8)(unsafe.Add(a, uint32(hl+aS+rH&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = UU
	apF = *(*float64)(unsafe.Add(a, uint32(hl+rH+aS&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apF
	goto eg
n4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uR
	goto eg
ek:
	if base.F64_gt(cU, float64(0)) != 0 {
		goto oc
	}
	rI = 0
od:
	bP = rI
	goto oa
oc:
	rI = -1
	goto od
el:
	UY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U0
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U1
	Fn1683(m, b+12528, b+1056, b+1040)
	a = m.M
	alP = m.ExcPending
	if alP != 0 {
		goto a
	}
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = U3
	goto aD
ob:
	if bt&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bt)), float64(2.251799813685248e+15))
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bt))
	goto aE
eh:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.B2i32(m0 == 0) == 0 {
		goto oe
	}
	uU = float64(0)
of:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = uU
	goto cA
n6:
	if dd == 0 {
		goto cA
	}
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = VA
	alV = Fn2487(m, b+864)
	a = m.M
	if alV == 0 {
		goto cA
	}
	goto eh
oe:
	apH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	uU = base.F64_convert_i32_u(base.B2i32(m0 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apH) != 0))
	goto of
ei:
	VE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = VH
	Fn2612(m, b+12528, b+832, 67016, 1473920)
	a = m.M
	alX = m.ExcPending
	if alX != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = m1
	VI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	VJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = VL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = VJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = VI
	Fn1682(m, b+12528, b+816, b+800, b+784)
	a = m.M
	alY = m.ExcPending
	if alY != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fa
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = VM
	if 1 < uint64(fa+-1) {
		goto og
	}
	uX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	uY = float64(0)
	hn = base.F64_gt(uX, uY) | base.F64_lt(uX, uY) ^ 1
em:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(hn)
	goto cB
n7:
	if e9 == 0 {
		goto cB
	}
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = VD
	alW = Fn2487(m, b+848)
	a = m.M
	if alW == 0 {
		goto cB
	}
	goto ei
og:
	if base.B2i32(fa == 0) != 0 {
		hn = 1
		goto em
	}
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = VO
	alZ = Fn2487(m, b+768)
	a = m.M
	hn = base.B2i32(alZ == 0)
	goto em
ej:
	if ab == 6 {
		goto oh
	}
	al1 = Fn2579(m, alt+701, l1)
	a = m.M
	al2 = m.ExcPending
	if al2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(al1)
oh:
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = VT
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = ac
	m3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	VU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = VZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m3
	V0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V3
	Fn846(m, b+12528, b+736, l1, b+720, b+704, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	al3 = m.ExcPending
	if al3 != 0 {
		goto a
	}
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = V5
	ad = 6
	goto E
n8:
	if fb == 0 {
		ad = ab
		goto E
	}
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = VR
	al0 = Fn2487(m, b+752)
	a = m.M
	if al0 == 0 {
		ad = ab
		goto E
	}
	goto ej
eG:
	amc = int32(*(*uint16)(unsafe.Add(a, uint32(rN))))
	amd = 0
	ame = *(*int32)(unsafe.Add(a, _consts[57]))
	amf = *(*int32)(unsafe.Add(a, _consts[60]))
	amg = *(*int32)(unsafe.Add(a, uint32(ame+amf+ec*24)+8))
	rO = amg + 8
	ho = amc
	ee = ec
	hp = cB
	goto eH
aK:
	m7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = m7
	goto aL
eJ:
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(aT+-1))))
	if amn&4 == 0 {
		ap = ae
		goto H
	}
	m6 = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if m6 == 5 {
		ap = ae
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m6
	amo = *(*int32)(unsafe.Add(a, uint32(aT+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(amo)
	goto eL
eK:
	if bu&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto aL
K:
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Wm
	hs = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if hs == 72 {
		goto oi
	}
	if hs != 7 {
		goto oj
	}
	apL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if hp != base.I32_trunc_sat_f64_u(apL) {
		goto G
	}
	amu = int32(*(*uint16)(unsafe.Add(a, uint32(rP)+6)))
	if ee != amu {
		goto G
	}
	amv = *(*int32)(unsafe.Add(a, uint32(aT+-5)))
	apM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if amv != base.I32_trunc_sat_f64_u(apM) {
		goto G
	}
	amw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	amx = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if amw != amx {
		goto G
	}
	amy = int32(*(*uint8)(unsafe.Add(a, uint32(aT+-1))))
	if amy&1 != 0 {
		goto G
	}
	Wn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Wo
	amz = m.G0
	H = amz - 48
	m.G0 = H
	rQ = *(*int32)(unsafe.Add(a, _consts[57]))
	apN = *(*float64)(unsafe.Add(a, uint32(b+464)))
	rR = rQ + base.I32_trunc_sat_f64_u(apN)
	amA = *(*int32)(unsafe.Add(a, uint32(rR)+12))
	ht = rQ + amA
	amB = int32(*(*uint16)(unsafe.Add(a, uint32(rR)+6)))
	if amB != 0 {
		goto ok
	}
	rS = ht + aU*20
	u3 = *(*float64)(unsafe.Add(a, uint32(rS)+8))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(rS)+17)))
	if cc != 58 {
		goto ol
	}
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cc
	*(*float64)(unsafe.Add(a, uint32(H)+16)) = u3
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = cc
	m9 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = m9
	*(*int64)(unsafe.Add(a, uint32(H))) = m9
	Fn2591(m, H+32, H)
	a = m.M
	Wp = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Wq
en:
	m.G0 = H + 48
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Wt
om:
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = WX
	rW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if rW != 72 {
		goto on
	}
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if WY != 1 {
		goto cD
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(cW, float64(-1)) == 0 {
		goto eo
	}
	if base.F64_lt(cW, float64(4.294967296e+09)) == 0 {
		goto eo
	}
	bR = base.I32_trunc_sat_f64_u(cW)
oo:
	if 2147483646 < uint32(bR) {
		goto ep
	}
	if base.F64_ne(cW, base.F64_convert_i32_u(bR)) != 0 {
		goto ep
	}
	apQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	rY = base.I32_trunc_sat_f64_u(apQ)
	hv = e + rY
	amJ = *(*int32)(unsafe.Add(a, uint32(hv)))
	if uint32(amJ) <= uint32(bR) {
		goto cE
	}
	amK = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	if uint32(amK) <= uint32(bR) {
		goto cE
	}
	amL = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(e+amL+bR<<3)))
	if bw == 0 {
		goto cE
	}
	if 18444492273895866367 < uint64(bw) {
		goto op
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bw
cF:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ne
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Xi
	if base.I32_wrap_i64(ne) != 0 {
		goto oq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = base.F64_convert_i32_u(rY)
	nf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nf
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Xj
	Fn1583(m, b+12528, b+288, bR)
	a = m.M
	amP = m.ExcPending
	if amP != 0 {
		goto a
	}
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Xl
oq:
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Xn
cG:
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Xt
	Fn2612(m, b+12528, b+272, 67016, 1473992)
	a = m.M
	amQ = m.ExcPending
	if amQ != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ng
	Xu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Xv = *(*int64)(unsafe.Add(a, uint32(l5)))
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Xx
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Xv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Xu
	Fn1682(m, b+12528, b+256, b+240, b+224)
	a = m.M
	amR = m.ExcPending
	if amR != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fc
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Xy
	if 1 < uint64(fc+-1) {
		goto or
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	u5 = float64(0)
	hw = base.F64_gt(u4, u5) | base.F64_lt(u4, u5) ^ 1
eq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	hA = base.F64_convert_i32_u(hw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hA
	u6 = float64(0)
	if base.F64_gt(hA, u6)|base.F64_lt(hA, u6) != 0 {
		goto os
	}
	u7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if nj != 1 {
		goto ot
	}
	ef = base.B2i32(ni == 1) & base.F64_eq(u7, u8)
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_s(ef)
os:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fd
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = XF
	if 1 < uint64(fd+-1) {
		goto ou
	}
	u9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	va = float64(0)
	if base.F64_gt(u9, va)|base.F64_lt(u9, va) != 1 {
		goto cI
	}
er:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fe
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = XK
	if 1 < uint64(fe+-1) {
		goto ov
	}
	vc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	vd = float64(0)
	if base.F64_gt(vc, vd)|base.F64_lt(vc, vd) != 1 {
		goto aF
	}
	ap = ae
	goto H
eN:
	if m8 == 0 {
		ap = ae
		goto H
	}
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Wk
	amt = Fn2487(m, b+528)
	a = m.M
	if amt == 0 {
		ap = ae
		goto H
	}
	goto K
aG:
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = WV
	goto om
aH:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nb
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = WO
	if base.I32_wrap_i64(nb) != 0 {
		goto ow
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = base.F64_convert_i32_u(rV)
	nc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nc
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = WP
	Fn1583(m, b+12528, b+480, bQ)
	a = m.M
	amI = m.ExcPending
	if amI != 0 {
		goto a
	}
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = WR
ow:
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = WT
	goto aG
cJ:
	na = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = na
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = na
	goto aH
G:
	WI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = WJ
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = WL
	Fn1683(m, b+12528, b+448, b+432)
	a = m.M
	amH = m.ExcPending
	if amH != 0 {
		goto a
	}
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = WN
	goto aG
oj:
	if hs&-129 != 67 {
		goto G
	}
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if WB != 1 {
		goto G
	}
	WC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = WD
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = WF
	Fn1086(m, b+12528, b+416, b+400)
	a = m.M
	amG = m.ExcPending
	if amG != 0 {
		goto a
	}
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = WH
	goto aG
oi:
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if Wu != 1 {
		goto G
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_gt(cV, float64(-1)) == 0 {
		goto es
	}
	if base.F64_lt(cV, float64(4.294967296e+09)) == 0 {
		goto es
	}
	bQ = base.I32_trunc_sat_f64_u(cV)
ox:
	if 2147483646 < uint32(bQ) {
		goto et
	}
	if base.F64_ne(cV, base.F64_convert_i32_u(bQ)) != 0 {
		goto et
	}
	apP = *(*float64)(unsafe.Add(a, uint32(l5)))
	rV = base.I32_trunc_sat_f64_u(apP)
	hu = e + rV
	amC = *(*int32)(unsafe.Add(a, uint32(hu)))
	if uint32(amC) <= uint32(bQ) {
		goto cJ
	}
	amD = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	if uint32(amD) <= uint32(bQ) {
		goto cJ
	}
	amE = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(e+amE+bQ<<3)))
	if bv == 0 {
		goto cJ
	}
	if 18444492273895866367 < uint64(bv) {
		goto oy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bv
	goto aH
ok:
	rT = aU << 3
	Wr = int64(*(*uint8)(unsafe.Add(a, uint32(ht+aU+rT&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Wr
	apO = *(*float64)(unsafe.Add(a, uint32(ht+rT+aU&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = apO
	goto en
ol:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = u3
	goto en
es:
	if base.F64_gt(cV, float64(0)) != 0 {
		goto oz
	}
	rU = 0
oA:
	bQ = rU
	goto ox
oz:
	rU = -1
	goto oA
et:
	Wv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Wy
	Fn1683(m, b+12528, b+512, b+496)
	a = m.M
	amF = m.ExcPending
	if amF != 0 {
		goto a
	}
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Wz
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = WA
	goto aG
oy:
	if bv&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bv))
	goto aH
cE:
	nd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nd
	goto cF
cD:
	Xc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Xf
	Fn1683(m, b+12528, b+352, b+336)
	a = m.M
	amO = m.ExcPending
	if amO != 0 {
		goto a
	}
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Xh
	goto cG
on:
	if rW&-129 != 67 {
		goto cD
	}
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if W5 != 1 {
		goto cD
	}
	W6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W9
	Fn1086(m, b+12528, b+384, b+368)
	a = m.M
	amN = m.ExcPending
	if amN != 0 {
		goto a
	}
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Xb
	goto cG
eo:
	if base.F64_gt(cW, float64(0)) != 0 {
		goto oB
	}
	rX = 0
oC:
	bR = rX
	goto oo
oB:
	rX = -1
	goto oC
ep:
	WZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W2
	Fn1683(m, b+12528, b+320, b+304)
	a = m.M
	amM = m.ExcPending
	if amM != 0 {
		goto a
	}
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = W4
	goto cG
op:
	if bw&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = int64(uint64(bw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bw))
	goto cF
or:
	if base.B2i32(fc == 0) != 0 {
		hw = 1
		goto eq
	}
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = XA
	amS = Fn2487(m, b+208)
	a = m.M
	hw = base.B2i32(amS == 0)
	goto eq
ot:
	rZ = base.I32_wrap_i64(ni)
	r0 = base.I32_wrap_i64(nj)
	if r0&-129 != 67 {
		goto oD
	}
	if rZ&-129 == 67 {
		XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = XB
		XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = XC
		XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = XD
		XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = XE
		amT = Fn2594(m, b+192, b+176)
		a = m.M
		ef = amT
		goto cH
	}
oD:
	if r0 != rZ {
		ef = 0
		goto cH
	}
	ef = base.B2i32(base.I32_trunc_sat_f64_u(u7) == base.I32_trunc_sat_f64_u(u8))
	goto cH
cI:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if nk == 0 {
		goto oE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	apR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	r1 = base.B2i32(nk == 7) & base.B2i32(base.I32_trunc_sat_f64_u(apR) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(r1)
	if r1 != 1 {
		goto oF
	}
oE:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.B2i32(nl == 0) == 0 {
		goto oG
	}
	vb = float64(1)
oH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = vb
oF:
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = XJ
	goto er
ou:
	if fd == 0 {
		goto cI
	}
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = XH
	amU = Fn2487(m, b+160)
	a = m.M
	if amU != 0 {
		goto er
	}
	goto cI
oG:
	apS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	vb = base.F64_convert_i32_u(base.B2i32(nl == 7) & base.B2i32(base.I32_trunc_sat_f64_u(apS) == 0))
	goto oH
aF:
	if ae == 6 {
		goto oI
	}
	amW = Fn2579(m, amj+701, l1)
	a = m.M
	amX = m.ExcPending
	if amX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(amW)
oI:
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = XO
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	XP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b))) = X0
	Fn846(m, b+12528, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	amY = m.ExcPending
	if amY != 0 {
		goto a
	}
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = X2
	ap = 6
	goto H
ov:
	if fe == 0 {
		goto aF
	}
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = XM
	amV = Fn2487(m, b+144)
	a = m.M
	if amV != 0 {
		ap = ae
		goto H
	}
	goto aF
	goto aF
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, aa, ab, ac, bl, bm, bn, bo, ad, ae, bp, bq, br, af, bs, bt int64
	var bu, bv, ag, bw, bx, ah, by, bz, ai, aj, bA, bB, bC, E, ak, al int64
	var bD, bE, am, an, ao, bF, bG, bH, bI, bJ, bK, bL, ap, i, aq, ar int64
	var bM, bN, bO, bP, bQ, bR, as, bS, bT, bU, s, bV, bW, bX, o, at int64
	var bY, bZ, b0, j, b1, F, au, b2, b3, G, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, av, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, H, aw, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, ax, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, b, ay, I, c7, c8, c9, da, az, db, J, dc, dd, de, aA, df int32
	var aB, aC, K, t, dg, dh, di, dj, u, dk, dl, v, aD, aE, aF, aG int32
	var f, p, aH, w, dm, dn, do, dp, dq, dr, x, ds, dt, du, dv, dw int32
	var dx, dy, aI, L, y, N, dz, aJ, O, P, Q, aK, R, g, h, S int32
	var dA, dB, dC, aL, dD, dE, dF, dG, dH, dI, dJ, aM, dK, dL, dM, dN int32
	var l, dO, d, aN, aO, dP, T, dQ, aP, aQ, aR, k, dR, dS, dT, aS int32
	var dU, dV, dW, dX, dY, aT, z, dZ, d0, d1, d2, aU, d3, d4, q, d5 int32
	var aV, aW, d6, aX, aY, d7, aZ, a0, U, A, d8, d9, ea, eb, B, ec int32
	var ed, C, a1, a2, a3, e, ee, a4, ef, eg, eh, ei, V, W, X int32
	var a5, a6, a7, ej, a8, ek, D, a9, el, em, ba, Y, en, eo, bb, bc float64
	var ep, eq, bd, be, n, bf, r, er, bg, es, et, bh, eu, Z, ev, ew float64
	var bi, ex, bj, ey, ez, bk, eA, eB, eC, eD float64
	_, _ = do, dv
	c = 0
	c6 = m.G0
	b = c6 - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	a5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aa == c {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
x:
	I = base.I32_wrap_i64(aa)
	if I < 6 {
		goto g
	}
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a5) == 0) != 0 {
		goto g
	}
	if I|128 == 195 {
		goto g
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	ac = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	Fn1127(m, b+864, b+640, b+624)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
y:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	Fn1168(m, b+768, b+608, b+592)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a8 = ej
	af = br
z:
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	Fn2612(m, b+880, b+576, 68296, 1089296)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if da == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4607182418800017408
	a9 = float64(1)
B:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	Fn2612(m, b+848, b+560, 68296, 1089368)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if J < 6 {
		goto h
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(el) == 0) != 0 {
		goto h
	}
	if J|128 == 195 {
		goto h
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	ah = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	Fn1127(m, b+832, b+544, b+528)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
C:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	Fn1168(m, b+768, b+512, b+496)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	em = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ba = a9
	Y = em
	E = bC
D:
	ak = 4679429678593736704
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = al
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	Fn1090(m, b+768, b+480, b+464)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(en, float64(0)) != 0 {
		goto E
	}
	aA = b + 768
	df = 2
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[1171])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[370]))))
	K = aB * 12
	t = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	dg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372])))
	if uint32(dg) <= uint32(t) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371]))) = t + aC
	dh = *(*int32)(unsafe.Add(a, _consts[373]))
	di = 7
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(t)>>4)))) = uint8(di)
	u = t
G:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(u)
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[57]))
	v = dl + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(df)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dk)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aD = u + 16
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto H
	}
	aF = aE
I:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aF
	am = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l6))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	aG = 0
	f = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.I32_wrap_i64(ao) != 7 {
		x = aG
		goto i
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+880))
	p = base.I32_trunc_sat_f64_u(eo)
	aH = f + p
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	if w == 0 {
		x = p
		goto i
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	dm = Fn1158(m, b+448)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		x = p
		goto i
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[57]))
	dq = *(*int32)(unsafe.Add(a, _consts[60]))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dp+dq+w*24)+22)))
	if dr == 0 {
		goto J
	}
	x = p
i:
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	Fn1005(m, b+768, b+432)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bb = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dt = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bb))))
	bc = bb
	aI = aG
	L = x
	y = 65536
	N = dt
K:
	dz = *(*int32)(unsafe.Add(a, _consts[63]))
	if N == 0 {
		q = f
		goto l
	}
	aJ = f + L
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	O = f + base.I32_trunc_sat_f64_u(bc)
	ep = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = base.I32_trunc_sat_f64_u(ep)
	Q = f + P
	eq = *(*float64)(unsafe.Add(a, uint32(l6)))
	aK = base.I32_wrap_i64(ap)
	R = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	g = aI + f + 9
	h = 0
	S = f
L:
	if y != 65536 {
		goto M
	}
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(dA) <= uint32(h) {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dB) <= uint32(h) {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = *(*int64)(unsafe.Add(a, uint32(S+dC)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
k:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bN
O:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if y == dF {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if dG != 7 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, _consts[63]))
	if dH == dz {
		goto d
	}
P:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn1523(m, b+688, b+416, b+400)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(as+-1) {
		goto Q
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+688))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto d
	}
c:
	aU = h + 1
	if N != aU {
		g = g + 12
		h = aU
		S = S + 8
		goto L
	}
	q = f
l:
	cL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn2612(m, b+768, b+64, 68440, 1089440)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	aV = q + l1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	bj = *(*float64)(unsafe.Add(a, uint32(aV)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(aW) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	if base.I32_wrap_i64(H) != 0 {
		goto m
	}
	ey = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ey) != 0 {
		goto m
	}
	aX = 7
	bk = float64(0)
R:
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cQ
	aY = b + 768
	d7 = 5
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[1172])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[370]))))
	U = aZ * 12
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[371])))
	d8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[372])))
	if uint32(d8) <= uint32(A) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[371]))) = A + a0
	d9 = *(*int32)(unsafe.Add(a, _consts[373]))
	ea = 7
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(A)>>4)))) = uint8(ea)
	B = A
T:
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_convert_i32_u(B)
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[57]))
	C = ed + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(d7)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ec)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	a1 = B + 16
	a2 = 2147483647
	if uint32(a1) < uint32(a2) {
		goto U
	}
	a3 = a2
V:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a3
	cR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	eA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = q + base.I32_trunc_sat_f64_u(eA)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bj
	eB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = eB
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = Y
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cT)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bk
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aX)
	eC = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eC
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cU)
	ee = 5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ee)
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1173])))
	if a4 != 0 {
		goto W
	}
	ef = Fn2581(m, 70720)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ef)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	cV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	Fn1456(m, b+768, b+48, 1054232, b+32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
X:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ei == 0 {
		goto Y
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	V = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W < 6 {
		goto n
	}
	if W&2147483519 == 67 {
		goto n
	}
	eD = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.B2i32(W != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eD) != 0) != 0 {
		X = V
		goto Z
	}
n:
	X = b
Z:
	c2 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
aa:
	m.G0 = b + 896
	return
w:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	a6 = float64(0)
	ay = base.I32_trunc_sat_f64_u(a5)
	if ay != 0 {
		goto ab
	}
	a7 = a6
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = a7
	if ay != 0 {
		goto x
	}
	a8 = a6
	af = 7
	goto z
ab:
	a7 = float64(1)
	goto ac
g:
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	goto y
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	ek = *(*float64)(unsafe.Add(a, uint32(b)+880))
	az = base.I32_trunc_sat_f64_u(ek)
	if az != 0 {
		goto ad
	}
	D = float64(0)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = D
	if az == 0 {
		ba = D
		Y = a8
		E = af
		goto D
	}
	a9 = D
	goto B
ad:
	D = float64(1)
	goto ae
h:
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	goto C
E:
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cK
	d4 = *(*int32)(unsafe.Add(a, _consts[57]))
	q = d4
	goto l
F:
	dj = Fn2503(m, aC, 7)
	a = m.M
	u = dj
	goto G
H:
	aF = aD
	goto I
J:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[57]))
	dx = *(*int32)(unsafe.Add(a, _consts[60]))
	dy = *(*int32)(unsafe.Add(a, uint32(dw+dx+w*24)+8))
	bc = ba
	aI = dy + 8
	L = p
	y = w
	N = du
	goto K
af:
	Fn2501(m, 42, 67560)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	goto k
M:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if dD&4 == 0 {
		goto c
	}
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aq == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	dE = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(dE)
	goto O
N:
	if i&4398046511104 != 0 {
		aL = b + 768
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
d:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	s = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aM = Fn2593(m, b+368, 68296, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	if aM != 0 {
		goto ag
	}
	bf = float64(1)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bf
	if aM != 0 {
		goto c
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	r = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if R == 72 {
		goto ai
	}
	if R != 7 {
		goto aj
	}
	if L != P {
		goto b
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if y != dK {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if dL != base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(s) != dM {
		goto b
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if dN&1 != 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	l = b + 816
	dO = m.G0
	d = dO - 48
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, _consts[57]))
	er = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aO = aN + base.I32_trunc_sat_f64_u(er)
	dP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = aN + dP
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+6)))
	if dQ != 0 {
		goto ak
	}
	aP = T + h*20
	bg = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	if o != 58 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn2591(m, d+32, d)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = bZ
o:
	m.G0 = d + 48
am:
	if bV != 1 {
		goto an
	}
	if aK == 72 {
		goto ao
	}
	if aK != 0 {
		goto ap
	}
	Fn2501(m, 42, 67560)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if as == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	dJ = Fn2487(m, b+384)
	a = m.M
	if dJ == 0 {
		goto c
	}
	goto d
ag:
	bf = float64(0)
	goto ah
e:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cl
	goto am
b:
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	Fn1683(m, b+768, b+288, b+272)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	goto e
aj:
	if R&-129 != 67 {
		goto b
	}
	if s != 1 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	Fn1086(m, b+768, b+256, b+240)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	goto e
ai:
	if s != 1 {
		goto b
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto p
	}
	k = base.I32_trunc_sat_f64_u(n)
aq:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(n, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dR) <= uint32(k) {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dS) <= uint32(k) {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+dT+k<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto ar
	}
	Z = base.F64_reinterpret_i64(j)
	G = 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Z
	goto e
ak:
	aQ = h << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(T+h+aQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b0
	es = *(*float64)(unsafe.Add(a, uint32(T+aQ+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l))) = es
	goto o
al:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l))) = bg
	goto o
p:
	if base.F64_gt(n, float64(0)) != 0 {
		goto as
	}
	aR = 0
at:
	k = aR
	goto aq
as:
	aR = -1
	goto at
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	Fn1683(m, b+800, b+352, b+336)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(P)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	Fn1583(m, b+768, b+320, k)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Z = eu
	G = b3
	goto r
ar:
	if j&4398046511104 == 0 {
		goto au
	}
	aS = b + 768
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	et = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bh = et
	F = b1
av:
	if base.I32_wrap_i64(F) != 0 {
		Z = bh
		G = F
		goto r
	}
	goto f
au:
	bh = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	F = int64(uint64(j)>>43) & 255
	goto av
an:
	if ap&4294967295 == 0 {
		goto af
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cH
	Fn1126(m, b+768, b+224, b+208, b+192)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	ex = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ex
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bi
	goto c
t:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bi = ew
	av = cB
	goto s
ap:
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn1126(m, b+768, b+112, b+96, b+80)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto t
ao:
	if base.F64_gt(r, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(r)
aw:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	Fn2578(m, base.I32_trunc_sat_f64_u(eq), z, b+128)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bi = ev
	av = co
	goto s
u:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ax
	}
	aT = 0
ay:
	z = aT
	goto aw
ax:
	aT = -1
	goto ay
v:
	cp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	Fn1126(m, b+768, b+176, b+160, b+144)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto t
m:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	ez = *(*float64)(unsafe.Add(a, uint32(l5)))
	aX = d6
	bk = ez
	goto R
S:
	eb = Fn2503(m, a0, 7)
	a = m.M
	B = eb
	goto T
U:
	a3 = a1
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a4)
	goto X
Y:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto aa
}
