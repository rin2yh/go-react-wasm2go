package p29

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p28"
	"unsafe"
)

func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var su, a, sv, sw, sx, dr, ds, sy, sz, sA, sB, sC, sD, sE, sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var sX, dt, b3, du, sY, sZ, dv, b4, dw, s0, c, s1, s2, s3, dx, b5 int32
	var s4, s5, dy, b6, s6, s7, s8, aU, dz, dA, bi, s9, dB, K, ta, tb int32
	var tc, td, te, tf, dC, b7, n, dD, tg, th, ti, b8, tj, tk, tl, dE int32
	var tm, tn, dF, dG, to, tp, dH, b9, o, dI, tq, tr, ts, ca, tt, tu int32
	var tv, dJ, tw, tx, ty, tz, bj, dK, cb, av, e, tA, dL, tB, tC, tD int32
	var cc, tE, tF, tG, dM, tH, tI, aV, j, tJ, w, f, dN, tK, tL, dO int32
	var dP, tM, tN, tO, dQ, cd, tP, tQ, tR, tS, dR, tT, tU, tV, tW, dS int32
	var tX, tY, tZ, t0, dT, t1, t2, t3, dU, t4, t5, t6, t7, dV, t8, t9 int32
	var ua, dW, ub, uc, ud, dX, ue, uf, ug, dY, aw, uh, dZ, ui, uj, uk int32
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA int32
	var uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ int32
	var uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, d0, u8, u9, va, vb, vc, vd, d1, d2, ve, d3, ce, p, vf, d4 int32
	var vg, vh, vi, cf, vj, vk, vl, d5, vm, vn, vo, aW, aX, vp, vq, vr int32
	var vs, d6, x, vt, d7, vu, vv, vw, vx, vy, d8, y, vz, d9, vA, vB int32
	var bk, bl, ea, vC, vD, vE, vF, vG, eb, ec, vH, ed, cg, q, vI, ee int32
	var vJ, vK, vL, ch, vM, vN, vO, ef, vP, vQ, vR, aY, aZ, vS, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, v2, eg, ax, v3, eh, v4, v5, v6, v7 int32
	var v8, v9, ei, C, wa, ej, wb, wc, wd, we, ek, D, wf, el, wg, wh int32
	var bm, bn, em, wi, wj, wk, wl, wm, en, eo, wn, ep, ci, r, wo, eq int32
	var wp, wq, wr, cj, ws, wt, wu, er, wv, ww, wx, a0, a1, wy, wz, wA int32
	var es, ay, et, wB, wC, wD, wE, eu, az, ev, wF, wG, bo, bp, ew, wH int32
	var wI, wJ, wK, wL, ex, ey, wM, ez, ck, s, wN, eA, wO, wP, wQ, cl int32
	var wR, wS, wT, eB, wU, wV, wW, a2, a3, wX, wY, wZ, w0, eC, E, eD int32
	var w1, w2, w3, w4, w5, eE, F, eF, w6, w7, bq, br, eG, w8, w9, xa int32
	var xb, xc, eH, eI, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, eJ, eK int32
	var xn, eL, cm, t, xo, eM, xp, xq, xr, cn, xs, xt, xu, eN, xv, xw int32
	var xx, a4, a5, xy, eO, co, u, eP, xz, xA, xB, cp, xC, xD, xE, xF int32
	var xG, xH, a6, xI, xJ, xK, eQ, G, eR, xL, xM, xN, xO, eS, H, eT int32
	var xP, xQ, bs, bt, eU, xR, xS, xT, xU, xV, aA, aB, xW, xX, xY, cq int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, aC, aD, x9, ya, yb, cr int32
	var yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, aE, aF, ym, yn, yo, cs int32
	var eV, eW, aG, yp, yq, eX, ct, k, yr, eY, ys, yt, yu, cu, yv, yw int32
	var yx, eZ, yy, yz, a7, B, yA, yB, yC, yD, yE, bu, bv, e0, yF, yG int32
	var yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW int32
	var cv, aH, aI, yX, yY, yZ, y0, e1, e2, cw, y1, y2, y3, y4, cx, y5 int32
	var y6, e3, e4, cy, y7, y8, y9, za, zb, zc, e5, aJ, zd, e6, ze, zf int32
	var zg, zh, zi, e7, aK, zj, e8, zk, zl, bw, bx, e9, zm, zn, zo, zp int32
	var cz, fa, aL, aM, zq, zr, zs, zt, fb, fc, cA, zu, zv, zw, zx, cB int32
	var zy, zz, cC, zA, zB, zC, zD, zE, zF, zG, by, bz, fd, zH, zI, zJ int32
	var z, zK, zL, zM, zN, fe, ff, cD, zO, zP, zQ, zR, zS, zT, fg, fh int32
	var cE, zU, zV, zW, zX, zY, zZ, fi, fj, cF, z0, z1, z2, z3, z4, z5 int32
	var z6, fk, h, z7, fl, z8, z9, Aa, Ab, fm, fn, cG, Ac, Ad, Ae, Af int32
	var Ag, Ah, fo, fp, cH, Ai, Aj, Ak, Al, Am, An, fq, fr, cI, Ao, Ap int32
	var Aq, Ar, As, At, Au, fs, i, Av, ft, Aw, Ax, bA, bB, fu, Ay, Az int32
	var AA, AB, AC, fv, fw, AD, fx, cJ, v, AE, fy, AF, AG, AH, cK, AI int32
	var AJ, AK, fz, AL, AM, AN, a8, a9, AO, AP, AQ, fA, aN, fB, AR, AS int32
	var AT, AU, fC, aO, fD, AV, AW, bC, bD, fE, AX, I, AY, AZ, ba, bb int32
	var A0, A1, A2, A3, A4, A5, fF, cL, A6, A7, A8, fG, cM, A9, Ba, bc int32
	var bd, Bb, Bc, Bd, Be, fH, cN, Bf, Bg, Bh, fI, cO, Bi, Bj, Bk, Bl int32
	var Bm, Bn, bE, bF, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, cP int32
	var Bz, BA, BB, BC, BD, fJ, L, fK, cQ, BE, BF, BG, BH, BI, BJ, BK int32
	var BL, BM, fL, cR, BN, fM, cS, BO, BP, BQ, BR, BS, BT, bG, bH, fN int32
	var BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9 int32
	var Ca int32
	var d, Cb, Cc, Cd, Ce, Cf, Cg, cT, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co int64
	var Cp, Cq, Cr, Cs, Ct, Cu, fO, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD int64
	var CE, CF, CG, CH, fP, fQ, aP, fR, fS, fT, aQ, fU, fV, CI, CJ, fW int64
	var CK, CL, fX, fY, fZ, f0, CM, CN, f1, f2, CO, CP, f3, CQ, CR, CS int64
	var CT, CU, CV, CW, CX, CY, CZ, C0, f4, f5, C1, C2, f6, C3, C4, C5 int64
	var C6, C7, C8, C9, Da, Db, f7, Dc, Dd, f8, f9, ga, gb, De, Df, Dg int64
	var Dh, gc, gd, Di, Dj, ge, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt int64
	var Du, gf, gg, Dv, Dw, gh, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, gi int64
	var gj, N, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP, gk, gl, DQ, gm int64
	var DR, DS, gn, gp, O, DT, DU, P, gq, gr, DV, DW, DX, DY, DZ, D0 int64
	var D1, cU, gs, gt, gu, D2, D3, gv, gw, Q, D4, D5, D6, D7, R, gx int64
	var gy, D8, D9, Ea, Eb, Ec, Ed, Ee, cV, gz, gA, Ef, Eg, gB, gC, cW int64
	var S, Eh, Ei, Ej, Ek, T, gD, gE, El, Em, gF, gG, En, gH, Eo, Ep int64
	var Eq, bI, bJ, gI, Er, gJ, Es, Et, gK, gL, Eu, Ev, gM, Ew, Ex, gN int64
	var gO, Ey, Ez, gP, gQ, EA, EB, gR, gS, EC, ED, gT, gU, EE, EF, gV int64
	var gW, EG, EH, gX, EI, EJ, gY, gZ, EK, EL, g0, g1, EM, EN, g2, g3 int64
	var EO, EP, g4, g5, EQ, ER, g6, g7, ES, ET, g8, g9, EU, EV, ha, hb int64
	var EW, hc, hd, EX, EY, he, hf, EZ, E0, E1, hg, E2, E3, E4, hh, E5 int64
	var E6, hi, E7, E8, hj, E9, Fa, hk, hl, hm, hn, Fb, Fc, Fd, Fe, ho int64
	var hp, Ff, Fg, hq, hr, Fh, Fi, Fj, Fk, Fl, Fm, hs, Fn, Fo, ht, Fp int64
	var Fq, hu, Fr, Fs, hv, hw, hx, hy, Ft, Fu, Fv, Fw, hz, hA, hB, hC int64
	var hD, hE, Fx, Fy, Fz, FA, FB, FC, FD, FE, hF, hG, hH, hI, FF, FG int64
	var FH, FI, hJ, hK, hL, hM, hN, hO, FJ, FK, FL, FM, FN, FO, hP, FP int64
	var FQ, hQ, FR, FS, hR, FT, FU, hS, hT, hU, hV, FV, FW, FX, FY, hW int64
	var hX, hY, hZ, h0, h1, FZ, F0, F1, F2, F3, F4, h2, F5, F6, h3, F7 int64
	var F8, h4, F9, Ga, h5, h6, h7, h8, Gb, Gc, Gd, Ge, h9, ia, ib, ic int64
	var id, ie, Gf, Gg, Gh, Gi, Gj, Gk, ig, Gl, Gm, ih, Gn, Go, ii, Gp int64
	var Gq, ij, ik, il, im, Gr, Gs, Gt, Gu, in, io, ip, iq, ir, is, Gv int64
	var Gw, Gx, Gy, Gz, GA, GB, GC, it, iu, iv, iw, GD, GE, GF, GG, ix int64
	var iy, iz, iA, iB, iC, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR int64
	var GS, iD, iE, iF, GT, GU, GV, GW, GX, iG, iH, iI, iJ, iK, iL, iM int64
	var aR, iN, GY, GZ, G1, G2, iO, iP, iQ, iR, iS, iT, G3, G4, G5, G6 int64
	var bK, bL, iU, G7, G8, G9, iV, iW, U, Ha, Hb, Hc, Hd, V, iX, iY int64
	var He, Hf, Hg, Hh, Hi, iZ, i0, Hj, i1, Hk, Hl, Hm, i2, i3, i4, i5 int64
	var i6, i7, Hn, Ho, Hp, Hq, Hr, Hs, i8, i9, Ht, Hu, ja, jb, Hv, Hw int64
	var Hx, Hy, Hz, jc, HA, HB, HC, HD, HE, HF, HG, HH, HI, HJ, HK, HL int64
	var HM, HN, HO, jd, je, HP, HQ, jf, jg, HR, HS, HT, HU, HV, jh, HW int64
	var HX, HY, HZ, H0, ji, H1, H2, H3, H4, H5, H6, H7, jj, jk, jl, jm int64
	var jn, jo, H8, H9, Ia, Ib, bM, bN, jp, Ic, Id, Ie, jq, jr, W, If int64
	var Ig, Ih, Ii, X, js, jt, Ij, Ik, Il, Im, In, ju, jv, Io, jw, Ip int64
	var Iq, Ir, cX, cY, Is, It, jx, Iu, Iv, jy, jz, jA, jB, Iw, Ix, Iy int64
	var Iz, jC, jD, jE, jF, IA, IB, IC, ID, IE, IF, IG, IH, jG, jH, jI int64
	var jJ, II, IJ, IK, IL, jK, IM, IN, jL, IO, jM, jN, IP, IQ, jO, jP int64
	var IR, IS, IT, jQ, IU, IV, IW, IX, IY, IZ, I0, I1, I2, jR, jS, jT int64
	var jU, I3, I4, I5, I6, I7, I8, jV, jW, I9, Ja, Jb, Jc, jX, Jd, Je int64
	var Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, jY, jZ, Js int64
	var Jt, Ju, Jv, j0, Jw, Jx, Jy, Jz, JA, j1, JB, JC, JD, JE, JF, JG int64
	var JH, j2, j3, j4, j5, j6, j7, JI, JJ, JK, JL, bO, bP, j8, JM, JN int64
	var JO, j9, ka, Y, JP, JQ, JR, JS, Z, kb, kc, JT, JU, JV, JW, JX int64
	var kd, ke, JY, kf, JZ, J0, J1, kg, kh, ki, kj, kk, kl, J2, J3, J4 int64
	var J5, km, kn, J6, J7, J8, J9, Ka, Kb, ko, Kc, Kd, Ke, Kf, Kg, Kh int64
	var Ki, Kj, Kk, Kl, Km, Kn, Ko, kp, kq, Kp, Kq, Kr, Ks, Kt, Ku, kr int64
	var Kv, Kw, Kx, Ky, Kz, ks, KA, KB, KC, KD, KE, KF, KG, kt, ku, kv int64
	var kw, kx, ky, KH, KI, KJ, KK, bQ, bR, kz, KL, KM, KN, kA, kB, aa int64
	var KO, KP, ab, kC, kD, KQ, KR, KS, KT, KU, kE, kF, KV, kG, KW, KX int64
	var KY, kH, kI, kJ, kK, kL, kM, KZ, K0, K1, K2, kN, kO, K3, K4, K5 int64
	var K6, kP, kQ, K7, K8, K9, La, Lb, kR, Lc, Ld, Le, Lf, Lg, Lh, Li int64
	var Lj, Lk, Ll, Lm, Ln, Lo, kS, kT, Lp, Lq, Lr, Ls, kU, kV, Lt, Lu int64
	var Lv, Lw, Lx, kW, Ly, Lz, LA, LB, LC, kX, LD, LE, LF, LG, LH, LI int64
	var LJ, kY, kZ, k0, k1, k2, k3, LK, LL, LM, LN, bS, bT, LO, LP, LQ int64
	var k4, LR, LS, k5, k6, k7, k8, LT, LU, LV, LW, k9, la, lb, lc, ld int64
	var le, LX, LY, LZ, L0, L2, L3, L5, L7, lf, lg, lh, li, lj, lk, L8 int64
	var Ma, Mb, Mc, bU, cZ, ll, Md, lm, Me, Mf, Mg, ln, lo, ac, Mh, Mi int64
	var Mj, Mk, ad, lp, lq, Ml, Mm, Mn, Mo, Mp, lr, ls, Mq, lt, Mr, Ms int64
	var Mt, lu, c0, c1, Mu, lv, lw, Mv, Mw, lx, ly, ae, Mx, My, Mz, MA int64
	var af, lz, lA, MB, MC, MD, ME, MF, lB, lC, MG, lD, MH, be, lE, lF int64
	var lG, lH, lI, MI, MJ, MK, ML, MM, MN, MO, MP, lJ, MQ, MR, MS, MT int64
	var MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, lK int64
	var M9, Na, Nb, Nc, Nd, lL, Ne, Nf, Ng, Nh, Ni, Nj, Nk, lM, lN, lO int64
	var lP, lQ, lR, Nl, Nm, Nn, No, bV, Np, aS, Nq, Nr, c2, Ns, Nt, Nu int64
	var lS, Nv, Nw, lT, lU, lV, lW, Nx, Ny, Nz, NA, lX, lY, lZ, l9, ma int64
	var mb, NB, NC, ND, NE, NF, NG, NH, NI, mc, md, me, mf, mg, mh, NJ int64
	var NK, NL, NM, bW, NN, aT, NO, NP, c3, NQ, NR, NS, mi, NT, NU, mj int64
	var mk, ml, mm, NV, NW, NX, NY, mn, mo, mp, mq, mr, ms, NZ, N0, N1 int64
	var N2, N3, N4, N5, N6, mt, mu, mv, mw, mx, my, N7, N8, N9, Oa, bX int64
	var Ob, bf, Oc, Od, c4, Oe, Of, Og, c5, mz, mA, Oh, Oi, mB, mC, ag int64
	var Oj, Ok, Ol, Om, ah, mD, mE, On, Oo, mF, mG, Op, mH, Oq, Or, Os int64
	var c6, c7, mI, mJ, mK, mL, mM, mN, mO, mP, Ot, Ou, Ov, Ow, Ox, Oy int64
	var Oz, OA, mQ, OB, OC, OD, OE, OF, OG, OH, mR, mS, OI, OJ, mT, OK int64
	var OL, mU, mV, mW, mX, OM, ON, OO, OP, mY, mZ, m0, m1, OQ, OR, OS int64
	var OT, OU, OV, OW, OX, m2, OY, OZ, m3, m4, m5, m6, O0, O1, O2, O3 int64
	var m7, m8, m9, na, nb, nc, O4, O5, O6, O7, O8, O9, Pa, Pb, nd, ne int64
	var nf, ng, nh, ni, Pc, Pd, Pe, Pf, bY, Pg, bg, Ph, Pi, c8, Pj, nj int64
	var ai, nk, nl, Pk, nm, Pl, Pm, Pn, Po, Pp, nn, no, np, nq, Pq, Pr int64
	var nr, aj, ns, nt, Ps, nu, Pt, Pu, Pv, Pw, Px, nv, nw, Py, Pz, PA int64
	var PB, nx, ny, PC, PD, PE, PF, PG, PH, PI, PJ, PK, nz, PL, PM, PN int64
	var PO, PP, PQ, PR, PS, PT, PU, PV, nA, nB, PW, PX, PY, PZ, nC, nD int64
	var P0, P1, P2, P3, P4, P5, P6, P7, P8, nE, P9, Qa, Qb, Qc, Qd, nF int64
	var Qe, Qf, Qg, Qh, Qi, Qj, Qk, nG, nH, nI, nJ, Ql, Qm, Qn, Qo, bZ int64
	var Qp, bh, Qq, Qr, c9, Qs, nK, ak, nL, nM, Qt, nN, Qu, Qv, Qw, Qx int64
	var Qy, nO, nP, nQ, nR, Qz, QA, al, nS, nT, QB, QC, QD, QE, nU, nV int64
	var QF, QG, QH, QI, nW, nX, QJ, QK, QL, QM, nY, nZ, QN, QO, QP, QQ int64
	var QR, QS, n0, QT, QU, QV, QW, QX, n1, n2, QY, n3, QZ, Q0, Q1, Q2 int64
	var Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, l, Rc, Rd, Re, n4, n5, n6 int64
	var n7, Rf, Rg, Rh, Ri, n8, n9, oa, am, ob, oc, Rj, od, Rk, Rl, Rm int64
	var Rn, Ro, oe, of, Rp, Rq, Rr, Rs, og, oh, Rt, Ru, Rv, Rw, Rx, Ry int64
	var Rz, RA, oi, an, oj, ok, RB, ol, RC, RD, RE, RF, RG, om, on, RH int64
	var RI, RJ, RK, oo, op, RL, RM, RN, RO, RP, RQ, oq, ao, or, os, RR int64
	var ot, RS, RT, RU, RV, RW, ou, ov, RX, RY, RZ, R0, ow, ox, R1, R2 int64
	var R3, R4, R5, R6, R7, R8, oy, oz, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg int64
	var Sh, oA, Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, Su, oB int64
	var oC, oD, ap, oE, oF, Sv, oG, Sw, Sx, Sy, Sz, SA, oH, oI, SB, SC int64
	var SD, SE, oJ, oK, SF, SG, SH, SI, SJ, SK, SL, SM, oL, aq, oM, oN int64
	var SN, oO, SO, SP, SQ, SR, SS, oP, oQ, ST, SU, SV, SW, oR, oS, SX int64
	var SY, SZ, S0, S1, S2, oT, ar, oU, oV, S3, oW, S4, S5, S6, S7, S8 int64
	var oX, oY, S9, Ta, Tb, Tc, oZ, o0, Td, Te, Tf, Tg, Th, Ti, Tj, Tk int64
	var o1, o2, Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, o3, Tw, Tx int64
	var Ty, Tz, TA, o4, TB, TC, TD, TE, TF, A, TG, TH, o5, o6, o7, o8 int64
	var o9, pa, TI, TJ, TK, TL, b0, b1, pb, TM, TN, TO, pc, pd, as, TP int64
	var TQ, TR, TS, at, pe, pf, TT, TU, TV, TW, TX, pg, ph, TY, pi, TZ int64
	var T0, T1, pj, pk, pl, pm, pn, po, T2, T3, T4, T5, pp, pq, T6, T7 int64
	var T8, T9, Ua, Ub, pr, Uc, Ud, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um int64
	var Un, Uo, ps, pt, Up, Uq, Ur, Us, Ut, Uu, pu, Uv, Uw, Ux, Uy, Uz int64
	var pv, UA, UB, UC, UD, UE, J, UF, UG, UH, UI, UJ, pw, px, UK, py int64
	var UL, UM, UN, pz, pA, UO, UP, UQ, UR, pB, pC, US, UT, UU, UV, pD int64
	var UW, UX, pE, pF, pG, pH, UY, UZ, U0, U1, pI, pJ, pK, pL, U2, U3 int64
	var pM, U4, U5, U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, pN, pO, pP, pQ int64
	var Vf, Vg, pR, Vh, Vi, Vj, Vk, Vl, Vm, Vn, pS, pT, Vo, pU, Vp, Vq int64
	var Vr, pV, pW, Vs, Vt, pX, Vu, Vv, pY, pZ, p0, p1, Vw, Vx, Vy, Vz int64
	var p2, p3, p4, p5, VA, VB, p6, VC, VD, VE, VF, VG, VH, VI, VJ, VK int64
	var VL, VM, p7, p8, p9, qa, VN, VO, qb, VP, VQ, VR, VS, VT, VU, VV int64
	var VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5, V6, V7, qc, qd, V8, qe int64
	var V9, Wa, Wb, Wc, Wd, qf, qg, qh, qi, da, We, Wf, Wg, Wh, Wi, Wj int64
	var Wk, Wl, Wm, Wn, Wo, Wp, qj, qk, Wq, Wr, db, Ws, Wt, Wu, ql, qm int64
	var Wv, Ww, Wx, Wy, qn, qo, Wz, WA, qp, qq, qr, WB, WC, WD, WE, WF int64
	var qs, qt, WG, WH, WI, WJ, WK, WL, qu, au, qv, qw, WM, qx, WN, WO int64
	var WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2, W3, W4 int64
	var W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, qy, Xe, Xf, qz, qA, qB, qC int64
	var Xg, Xh, Xi, Xj, Xk, Xl, qD, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu int64
	var Xv, Xw, qE, Xx, Xy, Xz, XA, XB, XC, XD, b2, XE, XF, XG, XH, XI int64
	var XJ, XK, XL, XM, XN, XO, qF, qG, qH, qI, qJ, XP, XQ, XR, XS, XT int64
	var XU, qK, XV, XW, XX, XY, XZ, X0, X1, qL, qM, qN, qO, X2, X3, X4 int64
	var X5, X6, X7, X8, X9, qP, qQ, Ya, Yb, qR, qS, qT, Yc, Yd, qU, Ye int64
	var Yf, qV, qW, qX, qY, Yg, Yh, Yi, Yj, qZ, q0, q1, q2, q3, q4, Yk int64
	var Yl, Ym, Yn, Yo, Yp, Yq, Yr, q5, q6, q7, q8, q9, ra, Ys, Yt, Yu int64
	var Yv int64
	var Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, rb, rc, rd, re, g, YF, rf float64
	var YG, YH, YI, rg, rh, YJ, YK, YL, ri, rj, YM, YN, rk, YO, rl, rm float64
	var YP, rn, ro, rp, rq, YQ, YR, YS, rr, rs, rt, ru, rv, rw, rx, ry float64
	var rz, rA, dc, dd, YT, YU, rB, rC, YV, YW, YX, YY, YZ, Y0, Y1, Y2 float64
	var Y3, Y4, de, df, Y5, Y6, rD, rE, Y7, rF, rG, rH, rI, Y8, Y9, Za float64
	var Zb, Zc, Zd, Ze, Zf, Zg, Zh, dg, dh, Zi, Zj, rJ, rK, Zk, Zl, Zm float64
	var Zn, Zo, Zp, Zq, Zr, di, dj, Zs, Zt, rL, rM, Zu, Zv, Zw, Zx, Zy float64
	var Zz, ZA, ZB, ZC, ZD, dk, dl, rN, rO, dm, dn, ZE, ZF, rP, rQ, ZG float64
	var ZH, ZI, rR, rS, ZJ, do, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR, rT, rU float64
	var rV, rW, rX, ZS, rY, rZ, r0, r1, r2, ZT, r3, r4, r5, ZU, ZV, r6 float64
	var r7, r8, r9, sa, sb, ZW, sc, sd, se, ZX, ZY, ZZ, Z0, Z1, sf, sg float64
	var sh, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, aaf, aag float64
	var aah, aai, aaj, dp, dq, aak, aal, si, sj, aam, aan, aao, aap, aaq, aar, aas float64
	var aat, aau, sk, sl, sm, sn, aav, aaw, aax, aay, so, sp, sq, sr, aaz, aaA float64
	var ss, st float64
	_, _, _, _, _, _ = xW, x9, ym, yX, zq, Bo
	su = m.G0
	a = su - 16112
	m.G0 = a
	if 33030144 <= uint32(a+13984) {
		goto a4
	}
	sv = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(sv-(a+13984)) < 131073 {
		goto a4
	}
	Fn8678(m, a+13984)
	b = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
a4:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = d
	sx = *(*int32)(unsafe.Add(b, uint32(l7)+8))
	if sx != 0 {
		goto co
	}
	dr = 0
	ds = Fn10106(m, dr, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l7)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l7))) = base.F64_convert_i32_u(ds)
	sy = *(*int32)(unsafe.Add(b, _consts[81]))
	*(*int32)(unsafe.Add(b, uint32(ds+sy))) = dr
co:
	Cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = Cb
	Cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = Cc
	Fn10157(m, a+13968, a+10784, 135176, 4892424)
	b = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if sA != 72 {
		goto cp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
	sB = *(*int32)(unsafe.Add(b, _consts[81]))
	Yw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	sC = *(*int32)(unsafe.Add(b, uint32(sB+base.I32_trunc_sat_f64_u(Yw))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(sC)
cq:
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = Cf
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = Cg
	cT = int64(*(*uint32)(unsafe.Add(b, uint32(l6)+8)))
	if cT != 72 {
		goto cr
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	sE = *(*int32)(unsafe.Add(b, _consts[81]))
	Yx = *(*float64)(unsafe.Add(b, uint32(l6)))
	sF = *(*int32)(unsafe.Add(b, uint32(sE+base.I32_trunc_sat_f64_u(Yx))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(sF)
cs:
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if Cj != 1 {
		goto a5
	}
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if Ck != 1 {
		goto a5
	}
	Yy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	Yz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.F64_gt(Yy, Yz) == 0 {
		goto a6
	}
x:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
y:
	m.G0 = a + 16112
	return
a:
	return
cp:
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = Cd
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = Ce
	Fn9872(m, a+13952, a+10768)
	b = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	goto cq
cr:
	Ch = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = Ch
	Ci = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = Ci
	Fn9872(m, a+13920, a+10752)
	b = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto cs
j:
	fQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = fQ
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aP
	fR = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = aP
	fS = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = aP
	Fn8869(m, a+13824, a+10608, a+10592, a+10576)
	b = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	fT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = fT
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = aQ
	fU = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = aQ
	fV = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = aQ
	Fn9121(m, a+13808, a+10560, a+10544, a+10528)
	b = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = CI
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = CJ
	Fn8778(m, a+13232, a+10512)
	b = m.M
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	if 1 < uint64(fW+-1) {
		goto ct
	}
	rb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	rc = float64(0)
	if base.F64_gt(rb, rc)|base.F64_lt(rb, rc) == 1 {
		goto a7
	}
a8:
	CZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = CZ
	C0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = C0
	Fn10157(m, a+16096, a+10352, 599480, 4892712)
	b = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = f4
	dv = 0
	b4 = Fn10106(m, dv, 2)
	b = m.M
	C1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = C2
	Fn10109(m, b4, dv, a+10336)
	b = m.M
	dw = *(*int32)(unsafe.Add(b, _consts[81]))
	*(*int32)(unsafe.Add(b, uint32(b4+dw))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(b4)
	f6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = f6
	C3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = C3
	C4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = C4
	C5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = C6
	C7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = C7
	Fn8759(m, a+16096, a+10320, a+10304, a+10288)
	b = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	C8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = C8
	C9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = C9
	c = dw
cu:
	Da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = Da
	Db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = Db
	Fn8778(m, a+13200, a+10272)
	b = m.M
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	if 1 < uint64(f7+-1) {
		goto cv
	}
	rd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	re = float64(0)
	if base.F64_gt(rd, re)|base.F64_lt(rd, re) == 1 {
		goto a9
	}
ba:
	Dt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = Dt
	Du = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = Du
	Fn10157(m, a+16096, a+10112, 621896, 4892856)
	b = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = gf
	dy = 0
	b6 = Fn10106(m, dy, 2)
	b = m.M
	Dv = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = Dv
	Dw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = Dw
	Fn10109(m, b6, dy, a+10096)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+b6))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(b6)
	gh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = gh
	Dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = Dx
	Dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = Dy
	Dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = Dz
	DA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = DA
	DB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = DB
	Fn8759(m, a+16096, a+10080, a+10064, a+10048)
	b = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	DC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = DC
	DD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = DD
cw:
	DE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = DE
	DF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = DF
	Fn10157(m, a+16096, a+10032, 135176, 4892928)
	b = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = gi
	s8 = *(*int32)(unsafe.Add(b, _consts[144]))
	aU = int32(*(*uint8)(unsafe.Add(b, _consts[145])))
	dz = base.I32_wrap_i64(cT)
	g = float64(0)
cx:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = g
	if dz != 72 {
		goto cy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
	YF = *(*float64)(unsafe.Add(b, uint32(l6)))
	dA = base.I32_trunc_sat_f64_u(YF)
	bi = c + dA
	s9 = *(*int32)(unsafe.Add(b, uint32(bi)))
	rf = base.F64_convert_i32_u(s9)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = rf
	if base.F64_lt(g, rf) == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto bc
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto bc
	}
	K = base.I32_trunc_sat_f64_u(g)
cz:
	if 2147483646 < uint32(K) {
		goto bd
	}
	if base.F64_ne(g, base.F64_convert_i32_u(K)) != 0 {
		goto bd
	}
	ta = *(*int32)(unsafe.Add(b, uint32(bi)))
	if uint32(ta) <= uint32(K) {
		goto z
	}
	tb = *(*int32)(unsafe.Add(b, uint32(bi)+8))
	if uint32(tb) <= uint32(K) {
		goto z
	}
	tc = *(*int32)(unsafe.Add(b, uint32(bi)+4))
	N = *(*int64)(unsafe.Add(b, uint32(c+tc+K<<3)))
	if N == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(N) {
		goto cA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = N
A:
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = qd
	V8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = V8
	if base.I32_wrap_i64(qd) != 0 {
		goto cB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = base.F64_convert_i32_u(dA)
	qe = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = qe
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = qe
	V9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = V9
	Fn9424(m, a+16096, a+1152, K)
	b = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	Wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Wa
	Wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Wb
cB:
	Wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Wc
	Wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Wd
B:
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = qg
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = qg
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = qf
	Fn10157(m, a+16096, a+1136, 139696, 4893000)
	b = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = qi
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = qi
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = qh
	Bn = Fn10129(m, a+1120, 597280, 4)
	b = m.M
	if Bn != 0 {
		goto f
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if da == 0 {
		goto k
	}
	aav = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	bE = base.I32_trunc_sat_f64_u(aav)
	if da != 7 {
		goto cC
	}
	if bE == 0 {
		goto k
	}
cC:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = g
	bF = base.I32_wrap_i64(da)
	Bo = base.B2i32(bF != 72)
	if bF != 72 {
		goto cD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 1
	Bp = *(*int32)(unsafe.Add(b, uint32(c+bE)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_convert_i32_u(Bp)
cE:
	Wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if Wi != 1 {
		goto be
	}
	Wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if Wj != 1 {
		goto be
	}
	aaw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	aax = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.F64_ge(aaw, aax) == 0 {
		goto bf
	}
k:
	Wq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Wq
	Wr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Wr
	Fn10157(m, a+16096, a+704, 158320, 4893144)
	b = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = db
	Ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ws
	if db == 0 {
		goto cF
	}
	if db != 7 {
		goto bg
	}
	aay = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.I32_trunc_sat_f64_u(aay) != 0 {
		goto bg
	}
cF:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto y
a6:
	if cT != 72 {
		goto cG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 1
	sJ = *(*int32)(unsafe.Add(b, _consts[81]))
	YA = *(*float64)(unsafe.Add(b, uint32(l6)))
	sK = *(*int32)(unsafe.Add(b, uint32(sJ+base.I32_trunc_sat_f64_u(YA))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_convert_i32_u(sK)
cH:
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Cr
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Cs
	Ct = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = Ct
	Cu = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = Cu
	Fn10157(m, a+16096, a+10688, 135176, 4892496)
	b = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fO
	Cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Cv
	if base.I32_wrap_i64(fO) != 72 {
		goto cI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 1
	sN = *(*int32)(unsafe.Add(b, _consts[81]))
	YB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	sO = *(*int32)(unsafe.Add(b, uint32(sN+base.I32_trunc_sat_f64_u(YB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = base.F64_convert_i32_u(sO)
cJ:
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if CA != 1 {
		goto bh
	}
	CB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if CB != 1 {
		goto bh
	}
	YC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	YD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.F64_gt(YC, YD) != 0 {
		goto bi
	}
	goto j
a5:
	Cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = Cl
	Cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = Cm
	Cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = Cn
	Co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = Co
	sH = Fn10149(m, a+10736, a+10720)
	b = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	if sH == 1 {
		goto x
	}
	goto a6
cG:
	Cp = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = Cq
	Fn9872(m, a+13904, a+10704)
	b = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	goto cH
cI:
	Cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = Cx
	Fn9872(m, a+16096, a+10672)
	b = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Cy
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Cz
	goto cJ
bi:
	CG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = CG
	CH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = CH
	Fn10157(m, a+13840, a+10624, 158320, 4892568)
	b = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if fP == 0 {
		goto x
	}
	if fP != 7 {
		goto j
	}
	YE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(YE) != 0 {
		goto j
	}
	goto x
bh:
	CC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = CC
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = CD
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = CE
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = CF
	sQ = Fn10149(m, a+10656, a+10640)
	b = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	if sQ != 1 {
		goto j
	}
	goto bi
a7:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = fY
	fZ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = fZ
	f0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = f0
	Fn9303(m, a+13936, a+10480, a+10464, 1512546099)
	b = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	CM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = CM
	CN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = CN
	Fn10157(m, a+16096, a+10448, 599480, 4892640)
	b = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = f1
	dt = 0
	b3 = Fn10106(m, dt, 2)
	b = m.M
	CO = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = CO
	CP = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = CP
	Fn10109(m, b3, dt, a+10432)
	b = m.M
	du = *(*int32)(unsafe.Add(b, _consts[81]))
	*(*int32)(unsafe.Add(b, uint32(b3+du))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(b3)
	f3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = f3
	CQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = CQ
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = CR
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = CS
	CT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = CU
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = CV
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = CW
	Fn9876(m, a+16096, a+10416, a+10400, a+10384, a+10368)
	b = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	CX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = CX
	CY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = CY
	c = du
	goto cu
ct:
	if fW == 0 {
		goto a8
	}
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = CK
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = CL
	sV = Fn10003(m, a+10496)
	b = m.M
	if sV == 0 {
		goto a8
	}
	goto a7
a9:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = f9
	ga = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = ga
	gb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = gb
	Fn9303(m, a+16096, a+10240, a+10224, 1512546099)
	b = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	De = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = De
	Df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = Df
	Dg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = Dg
	Dh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = Dh
	Fn10157(m, a+16096, a+10208, 621896, 4892784)
	b = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gc
	dx = 0
	b5 = Fn10106(m, dx, 2)
	b = m.M
	Di = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = Di
	Dj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = Dj
	Fn10109(m, b5, dx, a+10192)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+b5))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(b5)
	ge = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = ge
	Dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = Dk
	Dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = Dl
	Dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = Dm
	Dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = Dn
	Do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = Do
	Dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = Dp
	Dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = Dq
	Fn9876(m, a+16096, a+10176, a+10160, a+10144, a+10128)
	b = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	Dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = Dr
	Ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = Ds
	goto cw
cv:
	if f7 == 0 {
		goto ba
	}
	Dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = Dc
	Dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = Dd
	s1 = Fn10003(m, a+10256)
	b = m.M
	if s1 == 0 {
		goto ba
	}
	goto a9
z:
	qc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = qc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = qc
	goto A
cK:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	if dz&-129 != 67 {
		goto cL
	}
	VW = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = VW
	VX = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = VX
	VY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = VY
	VZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = VZ
	Fn9060(m, a+16096, a+9968, a+9952)
	b = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	V0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = V0
	V1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = V1
	goto B
bb:
	gk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = gl
	DQ = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = DQ
	gm = gl & 4294967295
	if gm == 72 {
		goto cM
	}
	DR = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = DR
	DS = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = DS
	Fn9115(m, a+16096, a+9936)
	b = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = gn
	Fn10116(m, a+9920)
	b = m.M
cM:
	YH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	dC = base.I32_trunc_sat_f64_u(YH)
	b7 = c + dC
	n = 0
bj:
	if gm != 72 {
		goto cN
	}
	dD = *(*int32)(unsafe.Add(b, uint32(b7)))
	if dD <= n {
		goto C
	}
	if uint32(dD) <= uint32(n) {
		goto D
	}
	tg = *(*int32)(unsafe.Add(b, uint32(b7)+8))
	if uint32(tg) <= uint32(n) {
		goto D
	}
	th = *(*int32)(unsafe.Add(b, uint32(b7)+4))
	O = *(*int64)(unsafe.Add(b, uint32(c+th+n<<3)))
	if O == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(O) {
		goto cO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = O
E:
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = pT
	Vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Vo
	if base.I32_wrap_i64(pT) != 0 {
		goto cP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = base.F64_convert_i32_u(dC)
	pU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = pU
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = pU
	Vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = Vp
	Fn9424(m, a+16096, a+1472, n)
	b = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	Vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Vq
	Vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Vr
cP:
	bc = n + 1
	bd = a + 13904
F:
	pV = *(*int64)(unsafe.Add(b, uint32(bd)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(bd)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = pW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = pW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = pV
	Vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = Vs
	Vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Vt
	Fn8778(m, a+13008, a+1456)
	b = m.M
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	if 1 < uint64(pX+-1) {
		goto cQ
	}
	sm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	sn = float64(0)
	if base.F64_gt(sm, sn)|base.F64_lt(sm, sn) == 1 {
		goto bk
	}
bl:
	VL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = VL
	VM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = VM
	Fn10157(m, a+16096, a+1280, 183536, 4894224)
	b = m.M
	Bg = m.ExcPending
	if Bg != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = p8
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = p8
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = p7
	Fn10157(m, a+16096, a+1264, 111736, 4894296)
	b = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = qa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = qa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = p9
	fI = 0
	cO = Fn10106(m, fI, 2)
	b = m.M
	VN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = VN
	VO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = VO
	Fn10109(m, cO, fI, a+1248)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cO))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = base.F64_convert_i32_u(cO)
	qb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = qb
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = qb
	VP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = VP
	VQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = VQ
	VR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = VR
	VS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = VS
	VT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = VT
	Fn8759(m, a+16096, a+1232, a+1216, a+1200)
	b = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	VU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = VU
	VV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = VV
	n = bc
	goto bj
cy:
	DM = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = DM
	DN = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = DN
	Fn9872(m, a+16096, a+10016)
	b = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	DO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = DO
	DP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = DP
	YG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	if base.F64_lt(g, YG) != 0 {
		goto cK
	}
	goto bb
bc:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cR
	}
	dB = 0
cS:
	K = dB
	goto cz
cR:
	dB = -1
	goto cS
bd:
	DG = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = DG
	DH = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = DH
	DI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = DI
	DJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = DJ
	Fn9878(m, a+16096, a+1184, a+1168)
	b = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	DK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = DK
	DL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = DL
	goto B
cA:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto A
D:
	pS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = pS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = pS
	goto E
C:
	DX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if DX != 0 {
		goto cT
	}
	YJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(YJ) == 0 {
		goto cU
	}
cT:
	Fn10117(m)
	b = m.M
	DY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = DY
	DZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = DZ
	Fn9116(m, a+16096, a+9872)
	b = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
cU:
	dF = 0
	dG = Fn10106(m, dF, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+dG))) = dF
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = base.F64_convert_i32_u(dG)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 72
	D0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = D0
	D1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = D1
	Fn10157(m, a+16096, a+9856, 624552, 4894368)
	b = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = cU
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gs
	gt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = gs
	gu = cU & 4294967295
	if gu == 72 {
		goto cV
	}
	D2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = D2
	D3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = D3
	Fn9115(m, a+16096, a+9840)
	b = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = gv
	Fn10116(m, a+9824)
	b = m.M
cV:
	YK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	dH = base.I32_trunc_sat_f64_u(YK)
	b9 = c + dH
	o = 0
bm:
	if gu != 72 {
		goto cW
	}
	dI = *(*int32)(unsafe.Add(b, uint32(b9)))
	if dI <= o {
		goto G
	}
	if uint32(dI) <= uint32(o) {
		goto H
	}
	tq = *(*int32)(unsafe.Add(b, uint32(b9)+8))
	if uint32(tq) <= uint32(o) {
		goto H
	}
	tr = *(*int32)(unsafe.Add(b, uint32(b9)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(c+tr+o<<3)))
	if Q == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(Q) {
		goto cX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = Q
I:
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = px
	UK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = UK
	if base.I32_wrap_i64(px) != 0 {
		goto cY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = base.F64_convert_i32_u(dH)
	py = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = py
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = py
	UL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = UL
	Fn9424(m, a+16096, a+1808, o)
	b = m.M
	AZ = m.ExcPending
	if AZ != 0 {
		goto a
	}
	UM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = UM
	UN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = UN
cY:
	ba = o + 1
	bb = a + 13888
J:
	pz = *(*int64)(unsafe.Add(b, uint32(bb)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = pA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = pA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = pz
	UO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = UO
	UP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = UP
	UQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = UQ
	UR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = UR
	Fn10157(m, a+16096, a+1792, 128032, 4894440)
	b = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = pC
	US = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = US
	UT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = UT
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = pC
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = pB
	Fn5528(m, a+13648, l1, a+1776, a+1760)
	b = m.M
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
	UU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = UU
	UV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = UV
	Fn8778(m, a+12944, a+1744)
	b = m.M
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	if 1 < uint64(pD+-1) {
		goto cZ
	}
	sk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	sl = float64(0)
	if base.F64_gt(sk, sl)|base.F64_lt(sk, sl) == 1 {
		goto bn
	}
bo:
	Vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = Vd
	Ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = Ve
	Fn10157(m, a+16096, a+1568, 183536, 4894656)
	b = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = pO
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = pO
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = pN
	Fn10157(m, a+16096, a+1552, 111736, 4894728)
	b = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = pQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = pQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = pP
	fG = 0
	cM = Fn10106(m, fG, 2)
	b = m.M
	Vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = Vf
	Vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = Vg
	Fn10109(m, cM, fG, a+1536)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cM))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = base.F64_convert_i32_u(cM)
	pR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = pR
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = pR
	Vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = Vh
	Vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Vi
	Vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = Vj
	Vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = Vk
	Vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = Vl
	Fn8759(m, a+16096, a+1520, a+1504, a+1488)
	b = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	Vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Vm
	Vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Vn
	o = ba
	goto bm
cN:
	DT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = DT
	DU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = DU
	Fn9207(m, a+13696, a+9904)
	b = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	YI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	b8 = c + base.I32_trunc_sat_f64_u(YI)
	tj = *(*int32)(unsafe.Add(b, uint32(b8)))
	if uint32(tj) < 3 {
		goto K
	}
	tk = *(*int32)(unsafe.Add(b, uint32(b8)+8))
	if uint32(tk) <= 2 {
		goto K
	}
	tl = *(*int32)(unsafe.Add(b, uint32(b8)+4))
	P = *(*int64)(unsafe.Add(b, uint32(c+tl)+16))
	if P == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(P) {
		goto c0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = P
L:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	if 1 < uint64(gr+-1) {
		goto c1
	}
	rg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	rh = float64(0)
	if base.F64_gt(rg, rh)|base.F64_lt(rg, rh) != 1 {
		bc = n
		bd = a + 13696
		goto F
	}
	goto C
cO:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto E
K:
	gq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = gq
	goto L
c0:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
c1:
	dE = a + 13696
	if gr == 0 {
		bc = n
		bd = dE
		goto F
	}
	DV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = DV
	DW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = DW
	tm = Fn10003(m, a+9888)
	b = m.M
	if tm == 0 {
		bc = n
		bd = dE
		goto F
	}
	goto C
H:
	pw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = pw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = pw
	goto I
G:
	Ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if Ea != 0 {
		goto c2
	}
	YM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(YM) == 0 {
		goto c3
	}
c2:
	Fn10117(m)
	b = m.M
	Eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = Eb
	Ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = Ec
	Fn9116(m, a+16096, a+9776)
	b = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
c3:
	Ed = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = Ed
	Ee = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = Ee
	Fn10157(m, a+16096, a+9760, 594648, 4894800)
	b = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = cV
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gz
	gA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = gz
	if base.I32_wrap_i64(cV) == 72 {
		goto c4
	}
	Ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = Ef
	Eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = Eg
	Fn9115(m, a+16096, a+9744)
	b = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = gB
	Fn10116(m, a+9728)
	b = m.M
c4:
	bj = c + l1
	YN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	dK = base.I32_trunc_sat_f64_u(YN)
	cb = c + dK
	rk = base.F64_convert_i32_u(l1)
	av = int32(*(*uint8)(unsafe.Add(b, _consts[145])))
	e = 0
	cW = 0
c:
	tA = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if tA != 72 {
		goto c5
	}
	dL = *(*int32)(unsafe.Add(b, uint32(cb)))
	if dL <= e {
		goto M
	}
	if uint32(dL) <= uint32(e) {
		goto N
	}
	tB = *(*int32)(unsafe.Add(b, uint32(cb)+8))
	if uint32(tB) <= uint32(e) {
		goto N
	}
	tC = *(*int32)(unsafe.Add(b, uint32(cb)+4))
	S = *(*int64)(unsafe.Add(b, uint32(c+tC+e<<3)))
	if S == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(S) {
		goto c6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = S
O:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gG
	En = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = En
	if base.I32_wrap_i64(gG) != 0 {
		goto c7
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = base.F64_convert_i32_u(dK)
	gH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = gH
	Eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = Eo
	Fn9424(m, a+16096, a+9680, e)
	b = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	Ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Ep
	Eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Eq
c7:
	aV = a + 13888
	j = e + 1
P:
	bI = *(*int64)(unsafe.Add(b, uint32(aV)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(aV)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = bI
	Fn10157(m, a+16096, a+9664, 139696, 4894872)
	b = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gI
	Er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Er
	w = base.I32_wrap_i64(gI)
	if w|128 != 195 {
		goto b
	}
	YP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	f = c + base.I32_trunc_sat_f64_u(YP)
	dN = *(*int32)(unsafe.Add(b, uint32(f)))
	switch dN + -5 {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2:
		goto da
	case 3, 4, 6, 8, 10, 12, 13:
		goto b
	case 5:
		goto db
	case 7:
		goto dc
	case 9:
		goto dd
	case 11:
		goto de
	case 14:
		goto df
	default:
	}
	if dN != 29 {
		goto b
	}
	if w != 195 {
		goto dg
	}
	t6 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dV = t6
dh:
	if dV != 77 {
		goto b
	}
	g5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = g5
	EQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = EQ
	ER = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = ER
	g6 = 4693609255423442944
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = g5
	t8 = Fn10130(m, a+9472, a+9456)
	b = m.M
	if t8 != 0 {
		goto l
	}
b:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = iD
	Fn10157(m, a+16096, a+1920, 139696, 4902216)
	b = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iF
	GT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = GT
	if iF&4294967167 != 67 {
		goto di
	}
	GU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = GU
	GV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = GV
dj:
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = iH
	iI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = 4693884683086200832
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = 4687006138342834176
	d0 = a + 16096
	Fn10143(m, d0, 3, a+10800)
	b = m.M
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = iK
	iL = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = iL
	iM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = iL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = iM
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = aR
	iN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aR
	Fn9118(m, d0, a+1888, a+1872, a+1856, a+1840)
	b = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	GY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = GY
	GZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = GZ
	Fn10015(m, a+1824)
	b = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	D4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = D4
	D5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = D5
	Fn9207(m, a+16096, a+9808)
	b = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	D6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = D6
	D7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = D7
	YL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	ca = c + base.I32_trunc_sat_f64_u(YL)
	tt = *(*int32)(unsafe.Add(b, uint32(ca)))
	if uint32(tt) < 3 {
		goto Q
	}
	tu = *(*int32)(unsafe.Add(b, uint32(ca)+8))
	if uint32(tu) <= 2 {
		goto Q
	}
	tv = *(*int32)(unsafe.Add(b, uint32(ca)+4))
	R = *(*int64)(unsafe.Add(b, uint32(c+tv)+16))
	if R == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(R) {
		goto dk
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = R
R:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	if 1 < uint64(gy+-1) {
		goto dl
	}
	ri = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	rj = float64(0)
	if base.F64_gt(ri, rj)|base.F64_lt(ri, rj) != 1 {
		ba = o
		bb = a + 13696
		goto J
	}
	goto G
cX:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto I
Q:
	gx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = gx
	goto R
dk:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto R
dl:
	dJ = a + 13696
	if gy == 0 {
		ba = o
		bb = dJ
		goto J
	}
	D8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = D8
	D9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = D9
	tw = Fn10003(m, a+9792)
	b = m.M
	if tw == 0 {
		ba = o
		bb = dJ
		goto J
	}
	goto G
g:
	UF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if UF != 0 {
		goto dm
	}
	aau = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(aau) == 0 {
		goto dn
	}
dm:
	Fn10117(m)
	b = m.M
	UG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = UG
	UH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = UH
	Fn9116(m, a+16096, a+6352)
	b = m.M
	AY = m.ExcPending
	if AY != 0 {
		goto a
	}
dn:
	if I == 0 {
		goto do
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto y
M:
	I = 0
	J = 0
	goto g
N:
	gF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = gF
	goto O
c5:
	Eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = Eh
	Ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = Ei
	Fn9207(m, a+16096, a+9712)
	b = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	Ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Ej
	Ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Ek
	YO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	cc = c + base.I32_trunc_sat_f64_u(YO)
	tE = *(*int32)(unsafe.Add(b, uint32(cc)))
	if uint32(tE) < 3 {
		goto S
	}
	tF = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	if uint32(tF) <= 2 {
		goto S
	}
	tG = *(*int32)(unsafe.Add(b, uint32(cc)+4))
	T = *(*int64)(unsafe.Add(b, uint32(c+tG)+16))
	if T == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(T) {
		goto dp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = T
T:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	if 1 < uint64(gE+-1) {
		goto dq
	}
	rl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	rm = float64(0)
	if base.F64_gt(rl, rm)|base.F64_lt(rl, rm) == 1 {
		goto M
	}
	aV = a + 13696
	j = e
	goto P
c6:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto O
S:
	gD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = gD
	goto T
dp:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto T
dq:
	dM = a + 13696
	if gE == 0 {
		aV = dM
		j = e
		goto P
	}
	El = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = El
	Em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = Em
	tH = Fn10003(m, a+9696)
	b = m.M
	if tH != 0 {
		goto M
	}
	aV = dM
	j = e
	goto P
bp:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if b0 == 0 {
		goto dr
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if b0 != 7 {
		b1 = b0
		dq = dp
		goto bq
	}
	if base.I32_trunc_sat_f64_u(dp) != 0 {
		b1 = b0
		dq = dp
		goto bq
	}
dr:
	fv = 0
	fw = Fn10106(m, fv, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+fw))) = fv
	b1 = 72
	dq = base.F64_convert_i32_u(fw)
bq:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dq
	pb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = pb
	TM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = pb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = TM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = b1
	if base.I32_wrap_i64(b1) == 72 {
		goto ds
	}
	TN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = TN
	TO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = TO
	Fn9115(m, a+16096, a+3856)
	b = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = pd
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = pd
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = pc
	Fn10116(m, a+3840)
	b = m.M
ds:
	aak = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	fx = base.I32_trunc_sat_f64_u(aak)
	cJ = c + fx
	v = 0
br:
	AE = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if AE != 72 {
		goto dt
	}
	fy = *(*int32)(unsafe.Add(b, uint32(cJ)))
	if fy <= v {
		goto U
	}
	if uint32(fy) <= uint32(v) {
		goto V
	}
	AF = *(*int32)(unsafe.Add(b, uint32(cJ)+8))
	if uint32(AF) <= uint32(v) {
		goto V
	}
	AG = *(*int32)(unsafe.Add(b, uint32(cJ)+4))
	as = *(*int64)(unsafe.Add(b, uint32(c+AG+v<<3)))
	if as == 0 {
		goto V
	}
	if 18444492273895866367 < uint64(as) {
		goto du
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = as
W:
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ph
	TY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = TY
	if base.I32_wrap_i64(ph) != 0 {
		goto dv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = base.F64_convert_i32_u(fx)
	pi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = pi
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = pi
	TZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = TZ
	Fn9424(m, a+16096, a+3776, v)
	b = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	T0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = T0
	T1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = T1
dv:
	a8 = a + 13728
	a9 = v + 1
X:
	pj = *(*int64)(unsafe.Add(b, uint32(a8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a8)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = pk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = pj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = pk
	aan = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	AO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aan))+12))
	if AO == 0 {
		goto dw
	}
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pm
	pn = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = pn
	po = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = po
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = pm
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = pl
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = pn
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = po
	Fn9303(m, a+16096, a+3760, a+3744, -378767545)
	b = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	T2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = T2
	T3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = T3
	T4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = T4
	T5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = T5
	Fn10157(m, a+16096, a+3728, 139696, 4897104)
	b = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = pq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = pq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = pp
	T6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = T6
	T7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = T7
	fA = 2
	Fn9120(m, a+16096, fA)
	b = m.M
	T8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = T8
	T9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = T9
	aao = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	aN = c + base.I32_trunc_sat_f64_u(aao)
	aap = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(b, uint32(aN)+24)) = aap
	Ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*uint8)(unsafe.Add(b, uint32(aN)+16)) = uint8(Ua)
	aaq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(aN)+32)) = aaq
	Ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(aN)+17)) = uint8(Ub)
	*(*uint16)(unsafe.Add(b, uint32(aN))) = uint16(fA)
	fB = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[286])))
	if fB != 0 {
		goto dx
	}
	AR = Fn10115(m, 655600)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = base.F64_convert_i32_u(AR)
	pr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = pr
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = pr
	Uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = Uc
	Ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = Ud
	Ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = Ue
	Fn9394(m, a+16096, a+3712, 2410584, a+3696)
	b = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
dy:
	Uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = Uf
	Ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = Ug
	Uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = Uh
	Ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = Ui
	Uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = Uj
	Uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = Uk
	Fn9870(m, a+16096, a+3680, a+3664, a+3648)
	b = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	Ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Ul
	Um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Um
	v = a9
	goto br
Y:
	TG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = TG
	TH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = TH
	Fn10157(m, a+16096, a+3936, 594416, 4896888)
	b = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = o6
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = o6
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = o5
	Fn10157(m, a+16096, a+3920, 183536, 4896960)
	b = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = o8
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = o8
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = o7
	Fn10157(m, a+16096, a+3904, 111736, 4897032)
	b = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = pa
	TI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = TI
	TJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = TJ
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = pa
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = o9
	Fn8757(m, a+16096, a+3888, a+3872)
	b = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	TK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = TK
	TL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = TL
	goto bp
bs:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bV
	Np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = Np
	aS = 7
	if bV == 0 {
		A = aS
		goto d
	}
	ZR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	aA = base.I32_trunc_sat_f64_u(ZR)
	if bV != 7 {
		goto dz
	}
	if aA == 0 {
		A = aS
		goto d
	}
dz:
	aB = base.I32_wrap_i64(bV)
	xW = base.B2i32(aB != 72)
	if aB != 72 {
		goto dA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	xX = *(*int32)(unsafe.Add(b, uint32(c+aA)))
	rT = base.F64_convert_i32_u(xX)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = rT
	rV = rT
dB:
	if base.F64_ne(rV, float64(1)) != 0 {
		A = aS
		goto d
	}
dC:
	Nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = Nt
	Nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = Nu
	Fn8778(m, a+11680, a+9024)
	b = m.M
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	if 1 < uint64(lS+-1) {
		goto dD
	}
	rW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	rX = float64(0)
	if base.F64_gt(rW, rX)|base.F64_lt(rW, rX) == 1 {
		goto bt
	}
bu:
	NH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = NH
	NI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = NI
	Fn10157(m, a+16096, a+8864, 96600, 4900200)
	b = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = md
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = md
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = mc
	Fn10157(m, a+16096, a+8848, 183536, 4900272)
	b = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = mf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = me
	Fn10157(m, a+16096, a+8832, 111736, 4900344)
	b = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = mh
	NJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = NJ
	NK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = NK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = mh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = mg
	Fn8757(m, a+16096, a+8816, a+8800)
	b = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	NL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = NL
	NM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = NM
dE:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = bW
	NN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = NN
	if bW == 0 {
		A = aS
		goto d
	}
	aT = 7
	ZS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	aC = base.I32_trunc_sat_f64_u(ZS)
	if bW != aT {
		goto dF
	}
	if aC == 0 {
		A = aT
		goto d
	}
dF:
	aD = base.I32_wrap_i64(bW)
	x9 = base.B2i32(aD != 72)
	if aD != 72 {
		goto dG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	ya = *(*int32)(unsafe.Add(b, uint32(c+aC)))
	rY = base.F64_convert_i32_u(ya)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = rY
	r0 = rY
dH:
	if base.F64_ne(r0, float64(1)) != 0 {
		A = aT
		goto d
	}
dI:
	NR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = NR
	NS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = NS
	Fn8778(m, a+11648, a+8768)
	b = m.M
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	if 1 < uint64(mi+-1) {
		goto dJ
	}
	r1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	r2 = float64(0)
	if base.F64_gt(r1, r2)|base.F64_lt(r1, r2) == 1 {
		goto bv
	}
bw:
	N5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = N5
	N6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = N6
	Fn10157(m, a+16096, a+8608, 624312, 4900632)
	b = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = mu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = mu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = mt
	Fn10157(m, a+16096, a+8592, 183536, 4900704)
	b = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = mw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = mv
	Fn10157(m, a+16096, a+8576, 111736, 4900776)
	b = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = my
	N7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = N7
	N8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = N8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = my
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = mx
	Fn8757(m, a+16096, a+8560, a+8544)
	b = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	N9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = N9
	Oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Oa
dK:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bX
	Ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = Ob
	if bX == 0 {
		A = aT
		goto d
	}
	bf = 7
	ZT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	aE = base.I32_trunc_sat_f64_u(ZT)
	if bX != bf {
		goto dL
	}
	if aE == 0 {
		A = bf
		goto d
	}
dL:
	aF = base.I32_wrap_i64(bX)
	ym = base.B2i32(aF != 72)
	if aF != 72 {
		goto dM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	yn = *(*int32)(unsafe.Add(b, uint32(c+aE)))
	r3 = base.F64_convert_i32_u(yn)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = r3
	r5 = r3
dN:
	if base.F64_ne(r5, float64(1)) != 0 {
		A = bf
		goto d
	}
dO:
	eV = 0
	eW = Fn10106(m, eV, 2)
	b = m.M
	aG = c + eW
	*(*int32)(unsafe.Add(b, uint32(aG))) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(eW)
	Of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = Of
	Og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = Og
	Fn10157(m, a+16096, a+8512, 459608, 4900848)
	b = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c5
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = mz
	mA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = mz
	if base.I32_wrap_i64(c5) == 72 {
		goto dP
	}
	Oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = Oh
	Oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = Oi
	Fn9115(m, a+16096, a+8496)
	b = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = mC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = mB
	Fn10116(m, a+8480)
	b = m.M
dP:
	ZU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	eX = base.I32_trunc_sat_f64_u(ZU)
	ct = c + eX
	k = 0
h:
	yr = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if yr != 72 {
		goto dQ
	}
	eY = *(*int32)(unsafe.Add(b, uint32(ct)))
	if eY <= k {
		goto Z
	}
	if uint32(eY) <= uint32(k) {
		goto aa
	}
	ys = *(*int32)(unsafe.Add(b, uint32(ct)+8))
	if uint32(ys) <= uint32(k) {
		goto aa
	}
	yt = *(*int32)(unsafe.Add(b, uint32(ct)+4))
	ag = *(*int64)(unsafe.Add(b, uint32(c+yt+k<<3)))
	if ag == 0 {
		goto aa
	}
	if 18444492273895866367 < uint64(ag) {
		goto dR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ag
ab:
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = mG
	Op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Op
	if base.I32_wrap_i64(mG) != 0 {
		goto dS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = base.F64_convert_i32_u(eX)
	mH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = mH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = mH
	Oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = Oq
	Fn9424(m, a+16096, a+8432, k)
	b = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	Or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Or
	Os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Os
dS:
	a7 = a + 13712
	B = k + 1
ac:
	c6 = *(*int64)(unsafe.Add(b, uint32(a7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = c6
	Fn10157(m, a+16096, a+8416, 139696, 4900920)
	b = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = mJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = mJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = mI
	yB = Fn10129(m, a+8400, 597280, 4)
	b = m.M
	if yB == 0 {
		goto dT
	}
	yC = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if yC == 0 {
		goto dU
	}
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = mL
	mM = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = mM
	mN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = mN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = mL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = mK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = mM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = mN
	Fn9303(m, a+16096, a+8384, a+8368, -378767545)
	b = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = mP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = mP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = mO
	Ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = Ot
	Ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = Ou
	Ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = Ov
	Ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = Ow
	Fn9870(m, a+16096, a+8352, a+8336, a+8320)
	b = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	Ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Ox
	Oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Oy
	k = B
	goto h
ad:
	Nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = Nj
	Nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = Nk
	Fn10157(m, a+16096, a+9120, 599480, 4899768)
	b = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = lN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = lN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = lM
	Fn10157(m, a+16096, a+9104, 183536, 4899840)
	b = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = lP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = lP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = lO
	Fn10157(m, a+16096, a+9088, 111736, 4899912)
	b = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lR
	Nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = Nl
	Nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = Nm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = lR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = lQ
	Fn8757(m, a+16096, a+9072, a+9056)
	b = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	Nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Nn
	No = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = No
	goto bs
bx:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bS == 0 {
		goto dV
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bS != 7 {
		bT = bS
		dl = dk
		goto by
	}
	if base.I32_trunc_sat_f64_u(dk) != 0 {
		bT = bS
		dl = dk
		goto by
	}
dV:
	eH = 0
	eI = Fn10106(m, eH, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+eI))) = eH
	bT = 72
	dl = base.F64_convert_i32_u(eI)
by:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bT
	LO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = LO
	LP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = LP
	LQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = LQ
	Fn8778(m, a+12560, a+2576)
	b = m.M
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	if 1 < uint64(k4+-1) {
		goto dW
	}
	rN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	rO = float64(0)
	if base.F64_gt(rN, rO)|base.F64_lt(rN, rO) == 1 {
		goto bz
	}
bA:
	L5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = L5
	L7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = L7
	Fn10157(m, a+16096, a+2416, 624312, 4895592)
	b = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = lg
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = lg
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = lf
	Fn10157(m, a+16096, a+2400, 183536, 4895664)
	b = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = li
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = li
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = lh
	Fn10157(m, a+16096, a+2384, 111736, 4895736)
	b = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lk
	L8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = L8
	Ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = Ma
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = lk
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = lj
	Fn8757(m, a+16096, a+2368, a+2352)
	b = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	Mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Mb
	Mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Mc
dX:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bU == 0 {
		goto dY
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bU != 7 {
		cZ = bU
		dn = dm
		goto bB
	}
	if base.I32_trunc_sat_f64_u(dm) != 0 {
		cZ = bU
		dn = dm
		goto bB
	}
dY:
	eJ = 0
	eK = Fn10106(m, eJ, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+eK))) = eJ
	cZ = 72
	dn = base.F64_convert_i32_u(eK)
bB:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dn
	ll = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cZ
	Md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Md
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = lm
	Me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = Me
	if base.I32_wrap_i64(lm) == 72 {
		goto dZ
	}
	Mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = Mf
	Mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = Mg
	Fn9115(m, a+16096, a+2336)
	b = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = lo
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = lo
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ln
	Fn10116(m, a+2320)
	b = m.M
dZ:
	ZE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	eL = base.I32_trunc_sat_f64_u(ZE)
	cm = c + eL
	t = 0
bC:
	xo = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if xo != 72 {
		goto d0
	}
	eM = *(*int32)(unsafe.Add(b, uint32(cm)))
	if eM <= t {
		goto ae
	}
	if uint32(eM) <= uint32(t) {
		goto af
	}
	xp = *(*int32)(unsafe.Add(b, uint32(cm)+8))
	if uint32(xp) <= uint32(t) {
		goto af
	}
	xq = *(*int32)(unsafe.Add(b, uint32(cm)+4))
	ac = *(*int64)(unsafe.Add(b, uint32(c+xq+t<<3)))
	if ac == 0 {
		goto af
	}
	if 18444492273895866367 < uint64(ac) {
		goto d1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ac
ag:
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ls
	Mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Mq
	if base.I32_wrap_i64(ls) != 0 {
		goto d2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = base.F64_convert_i32_u(eL)
	lt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = lt
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = lt
	Mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = Mr
	Fn9424(m, a+16096, a+2256, t)
	b = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	Ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Ms
	Mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Mt
d2:
	a4 = a + 13728
	a5 = t + 1
ah:
	lu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = lu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = lu
	c0 = *(*int64)(unsafe.Add(b, uint32(a4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c0
	Mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Mu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lv
	lw = lv & 4294967295
	if lw == 72 {
		goto d3
	}
	Mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = Mv
	Mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = Mw
	Fn9115(m, a+16096, a+2240)
	b = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = ly
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ly
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = lx
	Fn10116(m, a+2224)
	b = m.M
d3:
	ZH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eO = base.I32_trunc_sat_f64_u(ZH)
	co = c + eO
	u = 0
bD:
	if lw != 72 {
		goto d4
	}
	eP = *(*int32)(unsafe.Add(b, uint32(co)))
	if eP <= u {
		goto ai
	}
	if uint32(eP) <= uint32(u) {
		goto aj
	}
	xz = *(*int32)(unsafe.Add(b, uint32(co)+8))
	if uint32(xz) <= uint32(u) {
		goto aj
	}
	xA = *(*int32)(unsafe.Add(b, uint32(co)+4))
	ae = *(*int64)(unsafe.Add(b, uint32(c+xA+u<<3)))
	if ae == 0 {
		goto aj
	}
	if 18444492273895866367 < uint64(ae) {
		goto d5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ae
ak:
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = lC
	MG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = MG
	if base.I32_wrap_i64(lC) != 0 {
		goto d6
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = base.F64_convert_i32_u(eO)
	lD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = lD
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = lD
	MH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = MH
	Fn9424(m, a+13552, a+2160, u)
	b = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
d6:
	a6 = u + 1
al:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = be
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = lE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = lE
	do = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	ZK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	xI = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(ZK))+12))
	if xI == 0 {
		goto d7
	}
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = lG
	lH = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = lH
	lI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = lI
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = lG
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = lF
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = lH
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = lI
	Fn9303(m, a+13520, a+2144, a+2128, -378767545)
	b = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	MI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = MI
	MJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = MJ
	Fn10157(m, a+13504, a+2112, 139696, 4895808)
	b = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	MK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = MK
	ML = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = ML
	MM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = MM
	MN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = MN
	eQ = 3
	Fn9120(m, a+13456, eQ)
	b = m.M
	ZL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	G = c + base.I32_trunc_sat_f64_u(ZL)
	ZM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(G)+24)) = ZM
	MO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(b, uint32(G)+16)) = uint8(MO)
	ZN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(G)+32)) = ZN
	MP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(b, uint32(G)+17)) = uint8(MP)
	*(*uint8)(unsafe.Add(b, uint32(G)+18)) = uint8(be)
	*(*float64)(unsafe.Add(b, uint32(G)+40)) = do
	*(*uint16)(unsafe.Add(b, uint32(G))) = uint16(eQ)
	eR = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[361])))
	if eR != 0 {
		goto d8
	}
	xL = Fn10115(m, 655440)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = base.F64_convert_i32_u(xL)
	lJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = lJ
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = lJ
	MQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = MQ
	MR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = MR
	MS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = MS
	Fn9394(m, a+16096, a+2096, 2410296, a+2080)
	b = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
d9:
	MT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = MT
	MU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = MU
	MV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = MV
	MW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = MW
	MX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = MX
	MY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = MY
	Fn9870(m, a+16096, a+2064, a+2048, a+2032)
	b = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	MZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = MZ
	M0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = M0
	u = a6
	goto bD
am:
	LI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = LI
	LJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = LJ
	Fn10157(m, a+16096, a+2656, 248384, 4895160)
	b = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kZ
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = kZ
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = kY
	Fn10157(m, a+16096, a+2640, 183536, 4895232)
	b = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = k1
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = k1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = k0
	Fn10157(m, a+16096, a+2624, 111736, 4895304)
	b = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = k3
	LK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = LK
	LL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = LL
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = k3
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = k2
	Fn8757(m, a+16096, a+2608, a+2592)
	b = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	LM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = LM
	LN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = LN
	goto bx
bE:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bQ == 0 {
		goto ea
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bQ != 7 {
		bR = bQ
		dj = di
		goto bF
	}
	if base.I32_trunc_sat_f64_u(di) != 0 {
		bR = bQ
		dj = di
		goto bF
	}
ea:
	ex = 0
	ey = Fn10106(m, ex, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+ey))) = ex
	bR = 72
	dj = base.F64_convert_i32_u(ey)
bF:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dj
	kz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kz
	KL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = KL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bR
	if base.I32_wrap_i64(bR) == 72 {
		goto eb
	}
	KM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = KM
	KN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = KN
	Fn9115(m, a+16096, a+3264)
	b = m.M
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kB
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = kB
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = kA
	Fn10116(m, a+3248)
	b = m.M
eb:
	Zs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	ez = base.I32_trunc_sat_f64_u(Zs)
	ck = c + ez
	s = 0
bG:
	wN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if wN != 72 {
		goto ec
	}
	eA = *(*int32)(unsafe.Add(b, uint32(ck)))
	if eA <= s {
		goto an
	}
	if uint32(eA) <= uint32(s) {
		goto ao
	}
	wO = *(*int32)(unsafe.Add(b, uint32(ck)+8))
	if uint32(wO) <= uint32(s) {
		goto ao
	}
	wP = *(*int32)(unsafe.Add(b, uint32(ck)+4))
	aa = *(*int64)(unsafe.Add(b, uint32(c+wP+s<<3)))
	if aa == 0 {
		goto ao
	}
	if 18444492273895866367 < uint64(aa) {
		goto ed
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = aa
ap:
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = kF
	KV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = KV
	if base.I32_wrap_i64(kF) != 0 {
		goto ee
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = base.F64_convert_i32_u(ez)
	kG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = kG
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = kG
	KW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = KW
	Fn9424(m, a+16096, a+3184, s)
	b = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	KX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = KX
	KY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = KY
ee:
	a2 = a + 13728
	a3 = s + 1
aq:
	kH = *(*int64)(unsafe.Add(b, uint32(a2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kI
	Zv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	wX = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Zv))+12))
	if wX == 0 {
		goto ef
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = kK
	kL = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = kL
	kM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = kM
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = kK
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = kJ
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = kL
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = kM
	Fn9303(m, a+16096, a+3168, a+3152, -378767545)
	b = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	KZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = KZ
	K0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = K0
	K1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = K1
	K2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = K2
	Fn10157(m, a+16096, a+3136, 139696, 4896384)
	b = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = kO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = kO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = kN
	K3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = K3
	K4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = K4
	K5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = K5
	K6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = K6
	Fn10157(m, a+16096, a+3120, 268376, 4896456)
	b = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = kQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = kQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = kP
	eC = 3
	Fn9120(m, a+16096, eC)
	b = m.M
	K7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = K7
	K8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = K8
	Zw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	E = c + base.I32_trunc_sat_f64_u(Zw)
	Zx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(b, uint32(E)+24)) = Zx
	K9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*uint8)(unsafe.Add(b, uint32(E)+16)) = uint8(K9)
	Zy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(E)+32)) = Zy
	La = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(E)+17)) = uint8(La)
	Zz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(E)+40)) = Zz
	Lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(E)+18)) = uint8(Lb)
	*(*uint16)(unsafe.Add(b, uint32(E))) = uint16(eC)
	eD = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[368])))
	if eD != 0 {
		goto eg
	}
	w1 = Fn10115(m, 655520)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = base.F64_convert_i32_u(w1)
	kR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = kR
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = kR
	Lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = Lc
	Ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = Ld
	Le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = Le
	Fn9394(m, a+16096, a+3104, 2410440, a+3088)
	b = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
eh:
	Lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = Lf
	Lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = Lg
	Lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = Lh
	Li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = Li
	Lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = Lj
	Lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = Lk
	Fn9870(m, a+16096, a+3072, a+3056, a+3040)
	b = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	Ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Ll
	Lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Lm
	s = a3
	goto bG
ar:
	KF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = KF
	KG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = KG
	Fn10157(m, a+16096, a+3344, 594416, 4896168)
	b = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ku
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ku
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = kt
	Fn10157(m, a+16096, a+3328, 183536, 4896240)
	b = m.M
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = kv
	Fn10157(m, a+16096, a+3312, 111736, 4896312)
	b = m.M
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ky
	KH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = KH
	KI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = KI
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = kx
	Fn8757(m, a+16096, a+3296, a+3280)
	b = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	KJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = KJ
	KK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = KK
	goto bE
bH:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bO == 0 {
		goto ei
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bO != 7 {
		bP = bO
		dh = dg
		goto bI
	}
	if base.I32_trunc_sat_f64_u(dg) != 0 {
		bP = bO
		dh = dg
		goto bI
	}
ei:
	en = 0
	eo = Fn10106(m, en, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+eo))) = en
	bP = 72
	dh = base.F64_convert_i32_u(eo)
bI:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dh
	j8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = j8
	JM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = j8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = JM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bP
	if base.I32_wrap_i64(bP) == 72 {
		goto ej
	}
	JN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = JN
	JO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = JO
	Fn9115(m, a+16096, a+4448)
	b = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ka
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = ka
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = j9
	Fn10116(m, a+4432)
	b = m.M
ej:
	Zi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	ep = base.I32_trunc_sat_f64_u(Zi)
	ci = c + ep
	r = 0
bJ:
	wo = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if wo != 72 {
		goto ek
	}
	eq = *(*int32)(unsafe.Add(b, uint32(ci)))
	if eq <= r {
		goto as
	}
	if uint32(eq) <= uint32(r) {
		goto at
	}
	wp = *(*int32)(unsafe.Add(b, uint32(ci)+8))
	if uint32(wp) <= uint32(r) {
		goto at
	}
	wq = *(*int32)(unsafe.Add(b, uint32(ci)+4))
	Y = *(*int64)(unsafe.Add(b, uint32(c+wq+r<<3)))
	if Y == 0 {
		goto at
	}
	if 18444492273895866367 < uint64(Y) {
		goto el
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = Y
au:
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ke
	JY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = JY
	if base.I32_wrap_i64(ke) != 0 {
		goto em
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = base.F64_convert_i32_u(ep)
	kf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = kf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = kf
	JZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = JZ
	Fn9424(m, a+16096, a+4368, r)
	b = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	J0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = J0
	J1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = J1
em:
	a0 = a + 13728
	a1 = r + 1
av:
	kg = *(*int64)(unsafe.Add(b, uint32(a0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kh
	Zl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	wy = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Zl))+12))
	if wy == 0 {
		goto en
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = kj
	kk = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = kk
	kl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = kl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = kj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = ki
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = kk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = kl
	Fn9303(m, a+16096, a+4352, a+4336, -378767545)
	b = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	J2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = J2
	J3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = J3
	J4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = J4
	J5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = J5
	Fn10157(m, a+16096, a+4320, 139696, 4897680)
	b = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = kn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = kn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = km
	J6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = J6
	J7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = J7
	es = 2
	Fn9120(m, a+16096, es)
	b = m.M
	J8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = J8
	J9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = J9
	Zm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	ay = c + base.I32_trunc_sat_f64_u(Zm)
	Zn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(b, uint32(ay)+24)) = Zn
	Ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*uint8)(unsafe.Add(b, uint32(ay)+16)) = uint8(Ka)
	Zo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(ay)+32)) = Zo
	Kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(ay)+17)) = uint8(Kb)
	*(*uint16)(unsafe.Add(b, uint32(ay))) = uint16(es)
	et = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[387])))
	if et != 0 {
		goto eo
	}
	wB = Fn10115(m, 655664)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = base.F64_convert_i32_u(wB)
	ko = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = ko
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = ko
	Kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = Kc
	Kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = Kd
	Ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = Ke
	Fn9394(m, a+16096, a+4304, 2410728, a+4288)
	b = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
ep:
	Kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = Kf
	Kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = Kg
	Kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = Kh
	Ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = Ki
	Kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = Kj
	Kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = Kk
	Fn9870(m, a+16096, a+4272, a+4256, a+4240)
	b = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	Kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Kl
	Km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Km
	r = a1
	goto bJ
aw:
	JG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = JG
	JH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = JH
	Fn10157(m, a+16096, a+4528, 3152, 4897464)
	b = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = j3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = j3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = j2
	Fn10157(m, a+16096, a+4512, 183536, 4897536)
	b = m.M
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = j5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = j5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = j4
	Fn10157(m, a+16096, a+4496, 111736, 4897608)
	b = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = j7
	JI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = JI
	JJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = JJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = j6
	Fn8757(m, a+16096, a+4480, a+4464)
	b = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	JK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = JK
	JL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = JL
	goto bH
bK:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bM == 0 {
		goto eq
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bM != 7 {
		bN = bM
		df = de
		goto bL
	}
	if base.I32_trunc_sat_f64_u(de) != 0 {
		bN = bM
		df = de
		goto bL
	}
eq:
	eb = 0
	ec = Fn10106(m, eb, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+ec))) = eb
	bN = 72
	df = base.F64_convert_i32_u(ec)
bL:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = df
	jp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jp
	Ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bN
	if base.I32_wrap_i64(bN) == 72 {
		goto er
	}
	Id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = Id
	Ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = Ie
	Fn9115(m, a+16096, a+5376)
	b = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = jr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = jr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = jq
	Fn10116(m, a+5360)
	b = m.M
er:
	Y5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	ed = base.I32_trunc_sat_f64_u(Y5)
	cg = c + ed
	q = 0
bM:
	vI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if vI != 72 {
		goto es
	}
	ee = *(*int32)(unsafe.Add(b, uint32(cg)))
	if ee <= q {
		goto ax
	}
	if uint32(ee) <= uint32(q) {
		goto ay
	}
	vJ = *(*int32)(unsafe.Add(b, uint32(cg)+8))
	if uint32(vJ) <= uint32(q) {
		goto ay
	}
	vK = *(*int32)(unsafe.Add(b, uint32(cg)+4))
	W = *(*int64)(unsafe.Add(b, uint32(c+vK+q<<3)))
	if W == 0 {
		goto ay
	}
	if 18444492273895866367 < uint64(W) {
		goto et
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = W
az:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = jv
	Io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Io
	if base.I32_wrap_i64(jv) != 0 {
		goto eu
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = base.F64_convert_i32_u(ed)
	jw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = jw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = jw
	Ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = Ip
	Fn9424(m, a+16096, a+5296, q)
	b = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	Iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Iq
	Ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Ir
eu:
	aY = a + 13728
	aZ = q + 1
aA:
	cX = *(*int64)(unsafe.Add(b, uint32(aY)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(aY)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = cX
	Is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = Is
	It = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = It
	Fn8778(m, a+11952, a+5280)
	b = m.M
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420])))
	if 1 < uint64(jx+-1) {
		goto ev
	}
	rF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[421])))
	rG = float64(0)
	if base.F64_gt(rF, rG)|base.F64_lt(rF, rG) == 1 {
		goto bN
	}
bO:
	IG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = IG
	IH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = IH
	Fn10157(m, a+16096, a+5136, 183536, 4898400)
	b = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = jG
	Fn10157(m, a+16096, a+5120, 111736, 4898472)
	b = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = jJ
	II = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = II
	IJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = IJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = jI
	Fn8803(m, a+16096, a+5104, a+5088)
	b = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	IK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = IK
	IL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = IL
ew:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if 1 < uint64(jK+-1) {
		goto ex
	}
	rH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	rI = float64(0)
	if base.F64_gt(rH, rI)|base.F64_lt(rH, rI) == 1 {
		goto bP
	}
aB:
	Zb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	v7 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Zb))+12))
	if v7 == 0 {
		goto ey
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jS
	jT = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = jT
	jU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = jU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = jR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = jU
	Fn9303(m, a+16096, a+4944, a+4928, -378767545)
	b = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	I3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = I3
	I4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = I4
	I5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = I5
	I6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = I6
	I7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = I7
	I8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = I8
	Fn10157(m, a+16096, a+4912, 592328, 4898688)
	b = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = jW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = jW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = jV
	ei = 3
	Fn9120(m, a+16096, ei)
	b = m.M
	I9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = I9
	Ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = Ja
	Zc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	C = c + base.I32_trunc_sat_f64_u(Zc)
	wa = 195
	*(*uint8)(unsafe.Add(b, uint32(C)+16)) = uint8(wa)
	*(*int64)(unsafe.Add(b, uint32(C)+24)) = 4693607193839140864
	Zd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(C)+32)) = Zd
	Jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(C)+17)) = uint8(Jb)
	Ze = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(C)+40)) = Ze
	Jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(C)+18)) = uint8(Jc)
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(ei)
	ej = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[438])))
	if ej != 0 {
		goto ez
	}
	wb = Fn10115(m, 655808)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = base.F64_convert_i32_u(wb)
	jX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = jX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = jX
	Jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = Jd
	Je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = Je
	Jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = Jf
	Fn9394(m, a+16096, a+4896, 2410944, a+4880)
	b = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
eA:
	Jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = Jg
	Jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = Jh
	Ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = Ji
	Jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = Jj
	Jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = Jk
	Jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = Jl
	Fn9870(m, a+16096, a+4864, a+4848, a+4832)
	b = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	Jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Jm
	Jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Jn
	q = aZ
	goto bM
aC:
	H6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = H6
	H7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = H7
	Fn10157(m, a+16096, a+5456, 3152, 4898040)
	b = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = jj
	Fn10157(m, a+16096, a+5440, 183536, 4898112)
	b = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = jl
	Fn10157(m, a+16096, a+5424, 111736, 4898184)
	b = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = jo
	H8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = H8
	H9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = H9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = jn
	Fn8757(m, a+16096, a+5408, a+5392)
	b = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	Ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Ia
	Ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Ib
	goto bK
bQ:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if bK == 0 {
		goto eB
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if bK != 7 {
		bL = bK
		dd = dc
		goto bR
	}
	if base.I32_trunc_sat_f64_u(dc) != 0 {
		bL = bK
		dd = dc
		goto bR
	}
eB:
	d1 = 0
	d2 = Fn10106(m, d1, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+d2))) = d1
	bL = 72
	dd = base.F64_convert_i32_u(d2)
bR:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dd
	iU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iU
	G7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = G7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bL
	if base.I32_wrap_i64(bL) == 72 {
		goto eC
	}
	G8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = G8
	G9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = G9
	Fn9115(m, a+16096, a+6000)
	b = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = iW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = iV
	Fn10116(m, a+5984)
	b = m.M
eC:
	YT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	d3 = base.I32_trunc_sat_f64_u(YT)
	ce = c + d3
	p = 0
bS:
	vf = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if vf != 72 {
		goto eD
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(ce)))
	if d4 <= p {
		goto aD
	}
	if uint32(d4) <= uint32(p) {
		goto aE
	}
	vg = *(*int32)(unsafe.Add(b, uint32(ce)+8))
	if uint32(vg) <= uint32(p) {
		goto aE
	}
	vh = *(*int32)(unsafe.Add(b, uint32(ce)+4))
	U = *(*int64)(unsafe.Add(b, uint32(c+vh+p<<3)))
	if U == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(U) {
		goto eE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = U
aF:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = i0
	Hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Hj
	if base.I32_wrap_i64(i0) != 0 {
		goto eF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = base.F64_convert_i32_u(d3)
	i1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = i1
	Hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = Hk
	Fn9424(m, a+16096, a+5920, p)
	b = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	Hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Hl
	Hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Hm
eF:
	aW = a + 13728
	aX = p + 1
aG:
	i2 = *(*int64)(unsafe.Add(b, uint32(aW)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(aW)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = i3
	YW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	vp = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(YW))+12))
	if vp == 0 {
		goto eG
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = i5
	i6 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = i6
	i7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = i7
	Fn9303(m, a+16096, a+5904, a+5888, -378767545)
	b = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	Hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Hn
	Ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Ho
	Hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Hp
	Hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Hq
	Hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = Hr
	Hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = Hs
	Fn10157(m, a+16096, a+5872, 3152, 4899264)
	b = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = i8
	Ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = Ht
	Hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = Hu
	Fn10157(m, a+16096, a+5856, 592328, 4899336)
	b = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ja
	d6 = 4
	Fn9120(m, a+16096, d6)
	b = m.M
	Hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = Hv
	Hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = Hw
	YX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	x = c + base.I32_trunc_sat_f64_u(YX)
	vt = 195
	*(*uint8)(unsafe.Add(b, uint32(x)+16)) = uint8(vt)
	*(*int64)(unsafe.Add(b, uint32(x)+24)) = 4693607056400187392
	YY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(x)+32)) = YY
	Hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(x)+17)) = uint8(Hx)
	YZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(x)+40)) = YZ
	Hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(x)+18)) = uint8(Hy)
	Y0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(x)+48)) = Y0
	Hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(x)+19)) = uint8(Hz)
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(d6)
	d7 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[479])))
	if d7 != 0 {
		goto eH
	}
	vu = Fn10115(m, 655888)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = base.F64_convert_i32_u(vu)
	jc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = jc
	HA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = HA
	HB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = HB
	HC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = HC
	Fn9394(m, a+16096, a+5840, 2411088, a+5824)
	b = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
eI:
	HD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = HD
	HE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = HE
	HF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = HF
	HG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = HG
	HH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = HH
	HI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = HI
	Fn9870(m, a+16096, a+5808, a+5792, a+5776)
	b = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	HJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = HJ
	HK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = HK
	p = aX
	goto bS
aH:
	G1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = G1
	G2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = G2
	Fn10157(m, a+16096, a+6080, 624312, 4899048)
	b = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = iP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = iO
	Fn10157(m, a+16096, a+6064, 183536, 4899120)
	b = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = iR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = iR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = iQ
	Fn10157(m, a+16096, a+6048, 111736, 4899192)
	b = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = iT
	G3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = G3
	G4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499]))) = G4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = iS
	Fn8757(m, a+16096, a+6032, a+6016)
	b = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	G5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = G5
	G6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = G6
	goto bQ
bT:
	GN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = GN
	GO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = GO
	GP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = GP
	GQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = GQ
	GR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = GR
	GS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[507]))) = GS
	Fn9870(m, a+16096, a+9552, a+9536, a+9520)
	b = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto b
eJ:
	*(*uint16)(unsafe.Add(b, uint32(aw)+6)) = uint16(dZ)
	goto bT
bU:
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iu
	iv = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = iv
	iw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = iw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = iu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = it
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = iw
	Fn9303(m, a+16096, a+9248, a+9232, -1892672149)
	b = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	GD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = GD
	GE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = GE
	GF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = GF
	GG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = GG
	Fn10157(m, a+16096, a+9216, 599480, 4899552)
	b = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = ix
	Fn10157(m, a+16096, a+9200, 183536, 4899624)
	b = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = iz
	Fn10157(m, a+16096, a+9184, 111736, 4899696)
	b = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = iC
	GH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = GH
	GI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = GI
	GJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = GJ
	GK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = GK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = iB
	Fn9870(m, a+16096, a+9168, a+9152, a+9136)
	b = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	GL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = GL
	GM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = GM
	goto bs
eK:
	if gY == 0 {
		goto ad
	}
	GB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = GB
	GC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = GC
	uZ = Fn10003(m, a+9264)
	b = m.M
	if uZ == 0 {
		goto ad
	}
	goto bU
eL:
	ig = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = ig
	Gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = Gl
	Gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = Gm
	ih = 4693607056400187392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = ih
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = ih
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = ig
	uS = Fn10130(m, a+6272, a+6256)
	b = m.M
	if uS == 0 {
		goto b
	}
	Gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = Gn
	Go = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = Go
	Fn8778(m, a+11840, a+6240)
	b = m.M
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538])))
	if 1 < uint64(ii+-1) {
		goto eM
	}
	rz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[539])))
	rA = float64(0)
	if base.F64_gt(rz, rA)|base.F64_lt(rz, rA) == 1 {
		goto bV
	}
	goto aH
eN:
	h2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = h2
	F5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = F5
	F6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = F6
	h3 = 4693607193839140864
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545]))) = h2
	uL = Fn10130(m, a+5648, a+5632)
	b = m.M
	if uL == 0 {
		goto b
	}
	F7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[546]))) = F7
	F8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[547]))) = F8
	Fn8778(m, a+12016, a+5616)
	b = m.M
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548])))
	if 1 < uint64(h4+-1) {
		goto eO
	}
	rx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[549])))
	ry = float64(0)
	if base.F64_gt(rx, ry)|base.F64_lt(rx, ry) == 1 {
		goto bW
	}
	goto aC
l:
	FR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = FR
	FS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = FS
	Fn8778(m, a+12144, a+4688)
	b = m.M
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552])))
	if 1 < uint64(hR+-1) {
		goto eP
	}
	rv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[553])))
	rw = float64(0)
	if base.F64_gt(rv, rw)|base.F64_lt(rv, rw) == 1 {
		goto bX
	}
	goto aw
eQ:
	hP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = hP
	FP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555]))) = FP
	FQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556]))) = FQ
	hQ = 4693607331278094336
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = hP
	uE = Fn10130(m, a+4720, a+4704)
	b = m.M
	if uE == 0 {
		goto b
	}
	goto l
bY:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hG
	hH = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = hH
	hI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = hF
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = hI
	Fn9303(m, a+16096, a+4064, a+4048, -1892672149)
	b = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	FF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = FF
	FG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = FG
	FH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = FH
	FI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = FI
	Fn10157(m, a+16096, a+4032, 594416, 4896672)
	b = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = hJ
	Fn10157(m, a+16096, a+4016, 183536, 4896744)
	b = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = hL
	Fn10157(m, a+16096, a+4000, 111736, 4896816)
	b = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hO
	FJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = FJ
	FK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = FK
	FL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = FL
	FM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = FM
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = hN
	Fn9870(m, a+16096, a+3984, a+3968, a+3952)
	b = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	FN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = FN
	FO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = FO
	goto bp
eR:
	if gN == 0 {
		goto Y
	}
	FD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = FD
	FE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = FE
	uy = Fn10003(m, a+4080)
	b = m.M
	if uy == 0 {
		goto Y
	}
	goto bY
aI:
	Fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = Fp
	Fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = Fq
	Fn8778(m, a+12400, a+3504)
	b = m.M
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564])))
	if 1 < uint64(hu+-1) {
		goto eS
	}
	rt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[565])))
	ru = float64(0)
	if base.F64_gt(rt, ru)|base.F64_lt(rt, ru) == 1 {
		goto bZ
	}
	goto ar
eT:
	hs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = hs
	Fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = Fn
	Fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = Fo
	ht = 4693607468717047808
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = hs
	ur = Fn10130(m, a+3536, a+3520)
	b = m.M
	if ur == 0 {
		goto b
	}
	goto aI
i:
	E7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = E7
	E8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = E8
	Fn8778(m, a+12592, a+2816)
	b = m.M
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568])))
	if 1 < uint64(hj+-1) {
		goto eU
	}
	rr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[569])))
	rs = float64(0)
	if base.F64_gt(rr, rs)|base.F64_lt(rr, rs) == 1 {
		goto b0
	}
	goto am
eV:
	hh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570]))) = hh
	E5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = E5
	E6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = E6
	hi = 4693608155911815168
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571]))) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hh
	uk = Fn10130(m, a+2880, a+2864)
	b = m.M
	if uk == 0 {
		goto b
	}
	goto i
dd:
	if w != 195 {
		goto eW
	}
	uc = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dX = uc
eX:
	if dX != 67 {
		goto b
	}
	g9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = g9
	EU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = EU
	EV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = EV
	ha = 4693608843106582528
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = g9
	ue = Fn10130(m, a+9648, a+9632)
	b = m.M
	if ue == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = rk
	hb = int64(*(*uint8)(unsafe.Add(b, uint32(bj)+1120)))
	YQ = *(*float64)(unsafe.Add(b, uint32(bj)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = YQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = hb
	EW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = EW
	Fn10157(m, a+16096, a+9616, 592584, 4902072)
	b = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hc
	EX = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[580]))) = EX
	EY = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581]))) = EY
	Fn10157(m, a+16096, a+9600, 128032, 4902144)
	b = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = he
	dY = 2
	Fn9120(m, a+16096, dY)
	b = m.M
	EZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = EZ
	E0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = E0
	YR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aw = c + base.I32_trunc_sat_f64_u(YR)
	uh = 195
	*(*uint8)(unsafe.Add(b, uint32(aw)+16)) = uint8(uh)
	*(*int64)(unsafe.Add(b, uint32(aw)+24)) = 4693883995891433472
	YS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(aw)+32)) = YS
	E1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*uint8)(unsafe.Add(b, uint32(aw)+17)) = uint8(E1)
	*(*uint16)(unsafe.Add(b, uint32(aw))) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[582])))
	if dZ != 0 {
		goto eJ
	}
	ui = Fn10115(m, 656256)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = base.F64_convert_i32_u(ui)
	hg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = hg
	E2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586]))) = E2
	E3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = E3
	E4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = E4
	Fn9394(m, a+16096, a+9584, 2411520, a+9568)
	b = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto bT
df:
	if w != 195 {
		goto eY
	}
	t9 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dW = t9
eZ:
	if dW != 77 {
		goto b
	}
	g7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589]))) = g7
	ES = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[590]))) = ES
	ET = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[591]))) = ET
	g8 = 4693609049265012736
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593]))) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594]))) = g7
	ub = Fn10130(m, a+9504, a+9488)
	b = m.M
	if ub != 0 {
		goto l
	}
	goto b
dc:
	if w != 195 {
		goto e0
	}
	t2 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dU = t2
e1:
	if dU != 77 {
		goto b
	}
	g1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595]))) = g1
	EM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[596]))) = EM
	EN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[597]))) = EN
	g2 = 4693609599020826624
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[598]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[599]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = g1
	t4 = Fn10130(m, a+9440, a+9424)
	b = m.M
	if t4 != 0 {
		goto aI
	}
	g3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = g3
	EO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = EO
	EP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[603]))) = EP
	g4 = 4693609736459780096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = g3
	t5 = Fn10130(m, a+9408, a+9392)
	b = m.M
	if t5 != 0 {
		goto aI
	}
	goto b
da:
	if w != 195 {
		goto e2
	}
	tZ = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dT = tZ
e3:
	if dT != 67 {
		goto b
	}
	gZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = gZ
	EK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = EK
	EL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = EL
	g0 = 4693608293350768640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = gZ
	t1 = Fn10130(m, a+9376, a+9360)
	b = m.M
	if t1 != 0 {
		goto i
	}
	goto b
c8:
	if w != 195 {
		goto e4
	}
	tV = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dS = tV
e5:
	if dS != 65 {
		goto b
	}
	gU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613]))) = gU
	EE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614]))) = EE
	EF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = EF
	gV = 4693607743594954752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = gU
	tX = Fn10130(m, a+9344, a+9328)
	b = m.M
	if tX != 0 {
		goto i
	}
	gW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[619]))) = gW
	EG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[620]))) = EG
	EH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[621]))) = EH
	gX = 4693607881033908224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[622]))) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[623]))) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[624]))) = gW
	tY = Fn10130(m, a+9312, a+9296)
	b = m.M
	if tY == 0 {
		goto b
	}
	EI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[625]))) = EI
	EJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[626]))) = EJ
	Fn8778(m, a+11712, a+9280)
	b = m.M
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	if 1 < uint64(gY+-1) {
		goto eK
	}
	rp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[528])))
	rq = float64(0)
	if base.F64_gt(rp, rq)|base.F64_lt(rp, rq) == 1 {
		goto bU
	}
	goto ad
de:
	if w != 195 {
		goto e6
	}
	tR = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dR = tR
e7:
	switch dR&65535 + -73 {
	case 0:
		goto e8
	default:
		goto b
	case 4:
		goto e9
	}
c9:
	if w != 195 {
		goto fa
	}
	tN = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dQ = tN
fb:
	cd = dQ & 65535
	switch cd + -65 {
	case 0:
		goto fc
	case 1, 3, 4, 6, 7:
		goto b
	case 2:
		goto eL
	case 5:
		goto eN
	case 8:
		goto eT
	default:
	}
	if cd == 77 {
		goto eQ
	}
	if cd != 82 {
		goto b
	}
	gL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = gL
	Eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = Eu
	Ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[629]))) = Ev
	gM = 4693607606156001280
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[630]))) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[631]))) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[632]))) = gL
	tP = Fn10130(m, a+4128, a+4112)
	b = m.M
	if tP == 0 {
		goto b
	}
	Ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[633]))) = Ew
	Ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[634]))) = Ex
	Fn8778(m, a+12272, a+4096)
	b = m.M
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562])))
	if 1 < uint64(gN+-1) {
		goto eR
	}
	rn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[563])))
	ro = float64(0)
	if base.F64_gt(rn, ro)|base.F64_lt(rn, ro) == 1 {
		goto bY
	}
	goto Y
db:
	if w != 195 {
		goto fd
	}
	tK = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	dO = tK
fe:
	dP = dO & 65535
	if dP == 67 {
		goto eV
	}
	if dP != 77 {
		goto b
	}
	gJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[635]))) = gJ
	Es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = Es
	Et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = Et
	gK = 4693608018472861696
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[636]))) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gJ
	tM = Fn10130(m, a+2848, a+2832)
	b = m.M
	if tM != 0 {
		goto i
	}
	goto b
fd:
	tL = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dO = tL
	goto fe
fa:
	tO = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dQ = tO
	goto fb
fc:
	gO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[637]))) = gO
	Ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = Ey
	Ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = Ez
	gP = 4693606918961233920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[638]))) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = gO
	tQ = Fn10130(m, a+2912, a+2896)
	b = m.M
	if tQ != 0 {
		goto i
	}
	goto b
e6:
	tS = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dR = tS
	goto e7
e9:
	gS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[639]))) = gS
	EC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[640]))) = EC
	ED = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[641]))) = ED
	gT = 4693608636948152320
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[642]))) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[643]))) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[644]))) = gS
	tU = Fn10130(m, a+6336, a+6320)
	b = m.M
	if tU != 0 {
		goto l
	}
	goto b
e8:
	gQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[645]))) = gQ
	EA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[646]))) = EA
	EB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[647]))) = EB
	gR = 4693608430789722112
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[650]))) = gQ
	tT = Fn10130(m, a+6304, a+6288)
	b = m.M
	if tT != 0 {
		goto i
	}
	goto b
e4:
	tW = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dS = tW
	goto e5
e2:
	t0 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dT = t0
	goto e3
e0:
	t3 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dU = t3
	goto e1
dg:
	t7 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dV = t7
	goto dh
eY:
	ua = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dW = ua
	goto eZ
eW:
	ud = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	dX = ud
	goto eX
b0:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hl
	hm = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[651]))) = hm
	hn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[652]))) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hn
	Fn9303(m, a+16096, a+2784, a+2768, -1892672149)
	b = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	Fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Fb
	Fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Fc
	Fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = Fd
	Fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = Fe
	Fn10157(m, a+16096, a+2752, 248384, 4894944)
	b = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ho
	Fn10157(m, a+13728, a+2736, 183536, 4895016)
	b = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	Ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = Ff
	Fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = Fg
	Fn10157(m, a+16096, a+2720, 111736, 4895088)
	b = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hr
	Fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = Fh
	Fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = Fi
	Fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = Fj
	Fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = Fk
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hq
	Fn9870(m, a+16096, a+2704, a+2688, a+2672)
	b = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	Fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Fl
	Fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Fm
	goto bx
eU:
	if hj == 0 {
		goto am
	}
	E9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = E9
	Fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = Fa
	ul = Fn10003(m, a+2800)
	b = m.M
	if ul == 0 {
		goto am
	}
	goto b0
bZ:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hw
	hx = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[653]))) = hx
	hy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[654]))) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = hx
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = hy
	Fn9303(m, a+16096, a+3472, a+3456, -1892672149)
	b = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	Ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Ft
	Fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Fu
	Fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = Fv
	Fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = Fw
	Fn10157(m, a+16096, a+3440, 594416, 4895952)
	b = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = hz
	Fn10157(m, a+16096, a+3424, 183536, 4896024)
	b = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = hB
	Fn10157(m, a+16096, a+3408, 111736, 4896096)
	b = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hE
	Fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = Fx
	Fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Fy
	Fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Fz
	FA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = FA
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = hD
	Fn9870(m, a+16096, a+3392, a+3376, a+3360)
	b = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	FB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = FB
	FC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = FC
	goto bE
eS:
	if hu == 0 {
		goto ar
	}
	Fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = Fr
	Fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = Fs
	us = Fn10003(m, a+3488)
	b = m.M
	if us == 0 {
		goto ar
	}
	goto bZ
bX:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hT
	hU = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[655]))) = hU
	hV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[656]))) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[657]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[658]))) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[659]))) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = hV
	Fn9303(m, a+16096, a+4656, a+4640, -1892672149)
	b = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	FV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = FV
	FW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = FW
	FX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = FX
	FY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[662]))) = FY
	Fn10157(m, a+16096, a+4624, 3152, 4897248)
	b = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[663]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[664]))) = hW
	Fn10157(m, a+16096, a+4608, 183536, 4897320)
	b = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[665]))) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[666]))) = hY
	Fn10157(m, a+16096, a+4592, 111736, 4897392)
	b = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = h1
	FZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[667]))) = FZ
	F0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[668]))) = F0
	F1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[669]))) = F1
	F2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670]))) = F2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[672]))) = h0
	Fn9870(m, a+16096, a+4576, a+4560, a+4544)
	b = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	F3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = F3
	F4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = F4
	goto bH
eP:
	if hR == 0 {
		goto aw
	}
	FT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = FT
	FU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[674]))) = FU
	uF = Fn10003(m, a+4672)
	b = m.M
	if uF == 0 {
		goto aw
	}
	goto bX
bW:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = h6
	h7 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[675]))) = h7
	h8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[676]))) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[677]))) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[678]))) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[679]))) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[680]))) = h8
	Fn9303(m, a+16096, a+5584, a+5568, -1892672149)
	b = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	Gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Gb
	Gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Gc
	Gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[681]))) = Gd
	Ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[682]))) = Ge
	Fn10157(m, a+16096, a+5552, 3152, 4897824)
	b = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[683]))) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[684]))) = h9
	Fn10157(m, a+16096, a+5536, 183536, 4897896)
	b = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[685]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[686]))) = ib
	Fn10157(m, a+16096, a+5520, 111736, 4897968)
	b = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = ie
	Gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[687]))) = Gf
	Gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[688]))) = Gg
	Gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[689]))) = Gh
	Gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[690]))) = Gi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[691]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[692]))) = id
	Fn9870(m, a+16096, a+5504, a+5488, a+5472)
	b = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	Gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Gj
	Gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Gk
	goto bK
eO:
	if h4 == 0 {
		goto aC
	}
	F9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[693]))) = F9
	Ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[694]))) = Ga
	uM = Fn10003(m, a+5600)
	b = m.M
	if uM == 0 {
		goto aC
	}
	goto bW
bV:
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ik
	il = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[695]))) = il
	im = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[696]))) = im
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[697]))) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[698]))) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[699]))) = il
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[700]))) = im
	Fn9303(m, a+16096, a+6208, a+6192, -1892672149)
	b = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	Gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Gr
	Gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Gs
	Gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[701]))) = Gt
	Gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[702]))) = Gu
	Fn10157(m, a+16096, a+6176, 624312, 4898832)
	b = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = io
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[703]))) = io
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[704]))) = in
	Fn10157(m, a+16096, a+6160, 183536, 4898904)
	b = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = iq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[705]))) = iq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[706]))) = ip
	Fn10157(m, a+16096, a+6144, 111736, 4898976)
	b = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = is
	Gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[707]))) = Gv
	Gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[708]))) = Gw
	Gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[709]))) = Gx
	Gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[710]))) = Gy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[711]))) = is
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[712]))) = ir
	Fn9870(m, a+16096, a+6128, a+6112, a+6096)
	b = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	Gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Gz
	GA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = GA
	goto bQ
eM:
	if ii == 0 {
		goto aH
	}
	Gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[713]))) = Gp
	Gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[714]))) = Gq
	uT = Fn10003(m, a+6224)
	b = m.M
	if uT == 0 {
		goto aH
	}
	goto bV
di:
	GW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = GW
	GX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = GX
	Fn9072(m, a+16096, a+1904)
	b = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	goto dj
aE:
	iZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = iZ
	goto aF
aD:
	Hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if Hg != 0 {
		goto ff
	}
	YV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(YV) == 0 {
		e = j
		goto c
	}
ff:
	Fn10117(m)
	b = m.M
	Hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[715]))) = Hh
	Hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[716]))) = Hi
	Fn9116(m, a+16096, a+5936)
	b = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	e = j
	goto c
eD:
	Ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[717]))) = Ha
	Hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[718]))) = Hb
	Fn9207(m, a+16096, a+5968)
	b = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	Hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = Hc
	Hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = Hd
	YU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	cf = c + base.I32_trunc_sat_f64_u(YU)
	vj = *(*int32)(unsafe.Add(b, uint32(cf)))
	if uint32(vj) < 3 {
		goto aJ
	}
	vk = *(*int32)(unsafe.Add(b, uint32(cf)+8))
	if uint32(vk) <= 2 {
		goto aJ
	}
	vl = *(*int32)(unsafe.Add(b, uint32(cf)+4))
	V = *(*int64)(unsafe.Add(b, uint32(c+vl)+16))
	if V == 0 {
		goto aJ
	}
	if 18444492273895866367 < uint64(V) {
		goto fg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[720]))) = V
aK:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719])))
	if 1 < uint64(iY+-1) {
		goto fh
	}
	rB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[720])))
	rC = float64(0)
	if base.F64_gt(rB, rC)|base.F64_lt(rB, rC) != 1 {
		aW = a + 13488
		aX = p
		goto aG
	}
	goto aD
eE:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto aF
aJ:
	iX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719]))) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[720]))) = iX
	goto aK
fg:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[720]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[720]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto aK
fh:
	d5 = a + 13488
	if iY == 0 {
		aW = d5
		aX = p
		goto aG
	}
	He = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[721]))) = He
	Hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[720])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[722]))) = Hf
	vm = Fn10003(m, a+5952)
	b = m.M
	if vm == 0 {
		aW = d5
		aX = p
		goto aG
	}
	goto aD
eG:
	HL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = HL
	HM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = HM
	HN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[723]))) = HN
	HO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[724]))) = HO
	Fn10157(m, a+16096, a+5760, 3152, 4899408)
	b = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = je
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = je
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = jd
	HP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[725]))) = HP
	HQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[726]))) = HQ
	Fn10157(m, a+16096, a+5744, 592328, 4899480)
	b = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = jf
	d8 = 4
	Fn9120(m, a+16096, d8)
	b = m.M
	HR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = HR
	HS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = HS
	Y1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	y = c + base.I32_trunc_sat_f64_u(Y1)
	vz = 195
	*(*uint8)(unsafe.Add(b, uint32(y)+16)) = uint8(vz)
	*(*int64)(unsafe.Add(b, uint32(y)+24)) = 4693607056400187392
	Y2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(y)+32)) = Y2
	HT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*uint8)(unsafe.Add(b, uint32(y)+17)) = uint8(HT)
	Y3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(y)+40)) = Y3
	HU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(y)+18)) = uint8(HU)
	Y4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(y)+48)) = Y4
	HV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(y)+19)) = uint8(HV)
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(d8)
	d9 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[727])))
	if d9 != 0 {
		goto fi
	}
	vA = Fn10115(m, 655936)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[728]))) = base.F64_convert_i32_u(vA)
	jh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[729]))) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[730]))) = jh
	HW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[731]))) = HW
	HX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[732]))) = HX
	HY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[728])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[733]))) = HY
	Fn9394(m, a+16096, a+5728, 2411160, a+5712)
	b = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
fj:
	bk = Fn10049(m, av, 72)
	b = m.M
	bl = c + bk
	*(*int64)(unsafe.Add(b, uint32(bl)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bl)+4)) = bk + 16
	ea = 0
	*(*int32)(unsafe.Add(b, uint32(bl))) = ea
	HZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[734]))) = HZ
	H0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[735]))) = H0
	Fn10109(m, bk, ea, a+5696)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bl))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[736]))) = base.F64_convert_i32_u(bk)
	ji = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[737]))) = ji
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[738]))) = ji
	H1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[739]))) = H1
	H2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[740]))) = H2
	H3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[736])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[741]))) = H3
	Fn9301(m, a+16096, a+5680, a+5664)
	b = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	H4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = H4
	H5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = H5
	p = aX
	goto bS
eH:
	*(*uint16)(unsafe.Add(b, uint32(x)+6)) = uint16(d7)
	goto eI
fi:
	*(*uint16)(unsafe.Add(b, uint32(y)+6)) = uint16(d9)
	goto fj
ay:
	ju = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = ju
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ju
	goto az
ax:
	Il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if Il != 0 {
		goto fk
	}
	Y7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(Y7) == 0 {
		e = j
		goto c
	}
fk:
	Fn10117(m)
	b = m.M
	Im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[742]))) = Im
	In = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[743]))) = In
	Fn9116(m, a+16096, a+5312)
	b = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	e = j
	goto c
es:
	If = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[744]))) = If
	Ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[745]))) = Ig
	Fn9207(m, a+16096, a+5344)
	b = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	Ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = Ih
	Ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = Ii
	Y6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	ch = c + base.I32_trunc_sat_f64_u(Y6)
	vM = *(*int32)(unsafe.Add(b, uint32(ch)))
	if uint32(vM) < 3 {
		goto aL
	}
	vN = *(*int32)(unsafe.Add(b, uint32(ch)+8))
	if uint32(vN) <= 2 {
		goto aL
	}
	vO = *(*int32)(unsafe.Add(b, uint32(ch)+4))
	X = *(*int64)(unsafe.Add(b, uint32(c+vO)+16))
	if X == 0 {
		goto aL
	}
	if 18444492273895866367 < uint64(X) {
		goto fl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[747]))) = X
aM:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746])))
	if 1 < uint64(jt+-1) {
		goto fm
	}
	rD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[747])))
	rE = float64(0)
	if base.F64_gt(rD, rE)|base.F64_lt(rD, rE) != 1 {
		aY = a + 13488
		aZ = q
		goto aA
	}
	goto ax
et:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto az
aL:
	js = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746]))) = js
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[747]))) = js
	goto aM
fl:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[747]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[747]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto aM
fm:
	ef = a + 13488
	if jt == 0 {
		aY = ef
		aZ = q
		goto aA
	}
	Ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[748]))) = Ij
	Ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[747])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[749]))) = Ik
	vP = Fn10003(m, a+5328)
	b = m.M
	if vP == 0 {
		aY = ef
		aZ = q
		goto aA
	}
	goto ax
bN:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jz
	jA = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[750]))) = jA
	jB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[751]))) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[752]))) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[753]))) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[754]))) = jA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[755]))) = jB
	Fn9303(m, a+16096, a+5248, a+5232, -1535856657)
	b = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	Iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Iw
	Ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Ix
	Iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[756]))) = Iy
	Iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[757]))) = Iz
	Fn10157(m, a+16096, a+5216, 183536, 4898256)
	b = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[758]))) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[759]))) = jC
	Fn10157(m, a+16096, a+5200, 111736, 4898328)
	b = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = jF
	IA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[760]))) = IA
	IB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[761]))) = IB
	IC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[762]))) = IC
	ID = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[763]))) = ID
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[764]))) = jF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[765]))) = jE
	Fn9870(m, a+16096, a+5184, a+5168, a+5152)
	b = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	IE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = IE
	IF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = IF
	goto ew
ev:
	if jx == 0 {
		goto bO
	}
	Iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[766]))) = Iu
	Iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[767]))) = Iv
	vS = Fn10003(m, a+5264)
	b = m.M
	if vS == 0 {
		goto bO
	}
	goto bN
bP:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = rk
	jL = int64(*(*uint8)(unsafe.Add(b, uint32(bj)+1120)))
	Y8 = *(*float64)(unsafe.Add(b, uint32(bj)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Y8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[768]))) = jL
	IO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[769]))) = IO
	Fn10157(m, a+16096, a+5056, 592584, 4898544)
	b = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = jM
	IP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[770]))) = IP
	IQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[771]))) = IQ
	Fn10157(m, a+16096, a+5040, 128032, 4898616)
	b = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = jP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = jP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = jO
	eg = 2
	Fn9120(m, a+16096, eg)
	b = m.M
	IR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = IR
	IS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = IS
	Y9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	ax = c + base.I32_trunc_sat_f64_u(Y9)
	v3 = 195
	*(*uint8)(unsafe.Add(b, uint32(ax)+16)) = uint8(v3)
	*(*int64)(unsafe.Add(b, uint32(ax)+24)) = 4693879872722829312
	Za = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(b, uint32(ax)+32)) = Za
	IT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(b, uint32(ax)+17)) = uint8(IT)
	*(*uint16)(unsafe.Add(b, uint32(ax))) = uint16(eg)
	eh = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[772])))
	if eh != 0 {
		goto fn
	}
	v4 = Fn10115(m, 655776)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[773]))) = base.F64_convert_i32_u(v4)
	jQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[774]))) = jQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[775]))) = jQ
	IU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[776]))) = IU
	IV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[777]))) = IV
	IW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[773])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[778]))) = IW
	Fn9394(m, a+16096, a+5024, 2410872, a+5008)
	b = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
fo:
	IX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[779]))) = IX
	IY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[780]))) = IY
	IZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[781]))) = IZ
	I0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[782]))) = I0
	I1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[783]))) = I1
	I2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[784]))) = I2
	Fn9870(m, a+16096, a+4992, a+4976, a+4960)
	b = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	goto aB
ex:
	if jK == 0 {
		goto aB
	}
	IM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[785]))) = IM
	IN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[786]))) = IN
	v0 = Fn10003(m, a+5072)
	b = m.M
	if v0 == 0 {
		goto aB
	}
	goto bP
fn:
	*(*uint16)(unsafe.Add(b, uint32(ax)+6)) = uint16(eh)
	goto fo
ey:
	Jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Jo
	Jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Jp
	Jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[787]))) = Jq
	Jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[788]))) = Jr
	Fn10157(m, a+16096, a+4816, 592328, 4898760)
	b = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = jZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = jZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = jY
	ek = 3
	Fn9120(m, a+16096, ek)
	b = m.M
	Js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Js
	Jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Jt
	Zf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	D = c + base.I32_trunc_sat_f64_u(Zf)
	wf = 195
	*(*uint8)(unsafe.Add(b, uint32(D)+16)) = uint8(wf)
	*(*int64)(unsafe.Add(b, uint32(D)+24)) = 4693607193839140864
	Zg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(D)+32)) = Zg
	Ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*uint8)(unsafe.Add(b, uint32(D)+17)) = uint8(Ju)
	Zh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(D)+40)) = Zh
	Jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(D)+18)) = uint8(Jv)
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(ek)
	el = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[789])))
	if el != 0 {
		goto fp
	}
	wg = Fn10115(m, 655848)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[790]))) = base.F64_convert_i32_u(wg)
	j0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[791]))) = j0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[792]))) = j0
	Jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[793]))) = Jw
	Jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[794]))) = Jx
	Jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[790])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[795]))) = Jy
	Fn9394(m, a+16096, a+4800, 2411016, a+4784)
	b = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
fq:
	bm = Fn10049(m, av, 72)
	b = m.M
	bn = c + bm
	*(*int64)(unsafe.Add(b, uint32(bn)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bn)+4)) = bm + 16
	em = 0
	*(*int32)(unsafe.Add(b, uint32(bn))) = em
	Jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[796]))) = Jz
	JA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[797]))) = JA
	Fn10109(m, bm, em, a+4768)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bn))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[798]))) = base.F64_convert_i32_u(bm)
	j1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[799]))) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[800]))) = j1
	JB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[801]))) = JB
	JC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[802]))) = JC
	JD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[798])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[803]))) = JD
	Fn9301(m, a+16096, a+4752, a+4736)
	b = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	JE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = JE
	JF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = JF
	q = aZ
	goto bM
ez:
	*(*uint16)(unsafe.Add(b, uint32(C)+6)) = uint16(ej)
	goto eA
fp:
	*(*uint16)(unsafe.Add(b, uint32(D)+6)) = uint16(el)
	goto fq
at:
	kd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = kd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = kd
	goto au
as:
	JV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if JV != 0 {
		goto fr
	}
	Zk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(Zk) == 0 {
		e = j
		goto c
	}
fr:
	Fn10117(m)
	b = m.M
	JW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[804]))) = JW
	JX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[805]))) = JX
	Fn9116(m, a+16096, a+4384)
	b = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	e = j
	goto c
ek:
	JP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[806]))) = JP
	JQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[807]))) = JQ
	Fn9207(m, a+16096, a+4416)
	b = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	JR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = JR
	JS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = JS
	Zj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	cj = c + base.I32_trunc_sat_f64_u(Zj)
	ws = *(*int32)(unsafe.Add(b, uint32(cj)))
	if uint32(ws) < 3 {
		goto aN
	}
	wt = *(*int32)(unsafe.Add(b, uint32(cj)+8))
	if uint32(wt) <= 2 {
		goto aN
	}
	wu = *(*int32)(unsafe.Add(b, uint32(cj)+4))
	Z = *(*int64)(unsafe.Add(b, uint32(c+wu)+16))
	if Z == 0 {
		goto aN
	}
	if 18444492273895866367 < uint64(Z) {
		goto fs
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[809]))) = Z
aO:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808])))
	if 1 < uint64(kc+-1) {
		goto ft
	}
	rJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[809])))
	rK = float64(0)
	if base.F64_gt(rJ, rK)|base.F64_lt(rJ, rK) != 1 {
		a0 = a + 13488
		a1 = r
		goto av
	}
	goto as
el:
	if Y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto au
aN:
	kb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808]))) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[809]))) = kb
	goto aO
fs:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[809]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[809]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto aO
ft:
	er = a + 13488
	if kc == 0 {
		a0 = er
		a1 = r
		goto av
	}
	JT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[810]))) = JT
	JU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[811]))) = JU
	wv = Fn10003(m, a+4400)
	b = m.M
	if wv == 0 {
		a0 = er
		a1 = r
		goto av
	}
	goto as
en:
	Kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[812]))) = Kn
	Ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[813]))) = Ko
	Fn10157(m, a+16096, a+4224, 139696, 4897752)
	b = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = kp
	Kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Kp
	Kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Kq
	eu = 2
	Fn9120(m, a+16096, eu)
	b = m.M
	Kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Kr
	Ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Ks
	Zp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	az = c + base.I32_trunc_sat_f64_u(Zp)
	Zq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(az)+24)) = Zq
	Kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(az)+16)) = uint8(Kt)
	Zr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(az)+32)) = Zr
	Ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(az)+17)) = uint8(Ku)
	*(*uint16)(unsafe.Add(b, uint32(az))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[814])))
	if ev != 0 {
		goto fu
	}
	wF = Fn10115(m, 655696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[815]))) = base.F64_convert_i32_u(wF)
	kr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[816]))) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[817]))) = kr
	Kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[818]))) = Kv
	Kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[819]))) = Kw
	Kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[820]))) = Kx
	Fn9394(m, a+16096, a+4208, 2410800, a+4192)
	b = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
fv:
	bo = Fn10049(m, av, 72)
	b = m.M
	bp = c + bo
	*(*int64)(unsafe.Add(b, uint32(bp)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bp)+4)) = bo + 16
	ew = 0
	*(*int32)(unsafe.Add(b, uint32(bp))) = ew
	Ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[821]))) = Ky
	Kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[822]))) = Kz
	Fn10109(m, bo, ew, a+4176)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bp))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[823]))) = base.F64_convert_i32_u(bo)
	ks = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[824]))) = ks
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[825]))) = ks
	KA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[826]))) = KA
	KB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[827]))) = KB
	KC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[828]))) = KC
	Fn9301(m, a+16096, a+4160, a+4144)
	b = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	KD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = KD
	KE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = KE
	r = a1
	goto bJ
eo:
	*(*uint16)(unsafe.Add(b, uint32(ay)+6)) = uint16(et)
	goto ep
fu:
	*(*uint16)(unsafe.Add(b, uint32(az)+6)) = uint16(ev)
	goto fv
ao:
	kE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = kE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = kE
	goto ap
an:
	KS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if KS != 0 {
		goto fw
	}
	Zu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(Zu) == 0 {
		e = j
		goto c
	}
fw:
	Fn10117(m)
	b = m.M
	KT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = KT
	KU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = KU
	Fn9116(m, a+16096, a+3200)
	b = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	e = j
	goto c
ec:
	KO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = KO
	KP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = KP
	Fn9207(m, a+13488, a+3232)
	b = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	Zt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	cl = c + base.I32_trunc_sat_f64_u(Zt)
	wR = *(*int32)(unsafe.Add(b, uint32(cl)))
	if uint32(wR) < 3 {
		goto aP
	}
	wS = *(*int32)(unsafe.Add(b, uint32(cl)+8))
	if uint32(wS) <= 2 {
		goto aP
	}
	wT = *(*int32)(unsafe.Add(b, uint32(cl)+4))
	ab = *(*int64)(unsafe.Add(b, uint32(c+wT)+16))
	if ab == 0 {
		goto aP
	}
	if 18444492273895866367 < uint64(ab) {
		goto fx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[830]))) = ab
aQ:
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829])))
	if 1 < uint64(kD+-1) {
		goto fy
	}
	rL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[830])))
	rM = float64(0)
	if base.F64_gt(rL, rM)|base.F64_lt(rL, rM) != 1 {
		a2 = a + 13488
		a3 = s
		goto aq
	}
	goto an
ed:
	if aa&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto ap
aP:
	kC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829]))) = kC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[830]))) = kC
	goto aQ
fx:
	if ab&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[830]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto aQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[830]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto aQ
fy:
	eB = a + 13488
	if kD == 0 {
		a2 = eB
		a3 = s
		goto aq
	}
	KQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = KQ
	KR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = KR
	wU = Fn10003(m, a+3216)
	b = m.M
	if wU == 0 {
		a2 = eB
		a3 = s
		goto aq
	}
	goto an
ef:
	Ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = Ln
	Lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = Lo
	Fn10157(m, a+16096, a+3024, 139696, 4896528)
	b = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = kS
	Lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Lp
	Lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Lq
	Lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = Lr
	Ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = Ls
	Fn10157(m, a+16096, a+3008, 268376, 4896600)
	b = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = kV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = kV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = kU
	eE = 3
	Fn9120(m, a+16096, eE)
	b = m.M
	Lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = Lt
	Lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = Lu
	ZA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	F = c + base.I32_trunc_sat_f64_u(ZA)
	ZB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(F)+24)) = ZB
	Lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(F)+16)) = uint8(Lv)
	ZC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(F)+32)) = ZC
	Lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(F)+17)) = uint8(Lw)
	ZD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(F)+40)) = ZD
	Lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(F)+18)) = uint8(Lx)
	*(*uint16)(unsafe.Add(b, uint32(F))) = uint16(eE)
	eF = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[831])))
	if eF != 0 {
		goto fz
	}
	w6 = Fn10115(m, 655560)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[832]))) = base.F64_convert_i32_u(w6)
	kW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[833]))) = kW
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = kW
	Ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = Ly
	Lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = Lz
	LA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = LA
	Fn9394(m, a+16096, a+2992, 2410512, a+2976)
	b = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
fA:
	bq = Fn10049(m, av, 72)
	b = m.M
	br = c + bq
	*(*int64)(unsafe.Add(b, uint32(br)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(br)+4)) = bq + 16
	eG = 0
	*(*int32)(unsafe.Add(b, uint32(br))) = eG
	LB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = LB
	LC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = LC
	Fn10109(m, bq, eG, a+2960)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(br))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[834]))) = base.F64_convert_i32_u(bq)
	kX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[835]))) = kX
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = kX
	LD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = LD
	LE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = LE
	LF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = LF
	Fn9301(m, a+16096, a+2944, a+2928)
	b = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	LG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = LG
	LH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = LH
	s = a3
	goto bG
eg:
	*(*uint16)(unsafe.Add(b, uint32(E)+6)) = uint16(eD)
	goto eh
fz:
	*(*uint16)(unsafe.Add(b, uint32(F)+6)) = uint16(eF)
	goto fA
bz:
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = k6
	k7 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[836]))) = k7
	k8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[837]))) = k8
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = k6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = k5
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = k7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = k8
	Fn9303(m, a+16096, a+2544, a+2528, -1892672149)
	b = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	LT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = LT
	LU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = LU
	LV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = LV
	LW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = LW
	Fn10157(m, a+16096, a+2512, 624312, 4895376)
	b = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = la
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = la
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = k9
	Fn10157(m, a+16096, a+2496, 183536, 4895448)
	b = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = lc
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = lc
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = lb
	Fn10157(m, a+16096, a+2480, 111736, 4895520)
	b = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = le
	LX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = LX
	LY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = LY
	LZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = LZ
	L0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = L0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = le
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ld
	Fn9870(m, a+16096, a+2464, a+2448, a+2432)
	b = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	L2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = L2
	L3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = L3
	goto dX
dW:
	if k4 == 0 {
		goto bA
	}
	LR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = LR
	LS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = LS
	xd = Fn10003(m, a+2560)
	b = m.M
	if xd == 0 {
		goto bA
	}
	goto bz
af:
	lr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = lr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = lr
	goto ag
ae:
	Mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if Mn != 0 {
		goto fB
	}
	ZG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(ZG) == 0 {
		e = j
		goto c
	}
fB:
	Fn10117(m)
	b = m.M
	Mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = Mo
	Mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = Mp
	Fn9116(m, a+16096, a+2272)
	b = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	e = j
	goto c
d0:
	Mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = Mh
	Mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = Mi
	Fn9207(m, a+16096, a+2304)
	b = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	Mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Mj
	Mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Mk
	ZF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	cn = c + base.I32_trunc_sat_f64_u(ZF)
	xs = *(*int32)(unsafe.Add(b, uint32(cn)))
	if uint32(xs) < 3 {
		goto aR
	}
	xt = *(*int32)(unsafe.Add(b, uint32(cn)+8))
	if uint32(xt) <= 2 {
		goto aR
	}
	xu = *(*int32)(unsafe.Add(b, uint32(cn)+4))
	ad = *(*int64)(unsafe.Add(b, uint32(c+xu)+16))
	if ad == 0 {
		goto aR
	}
	if 18444492273895866367 < uint64(ad) {
		goto fC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[839]))) = ad
aS:
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838])))
	if 1 < uint64(lq+-1) {
		goto fD
	}
	rP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[839])))
	rQ = float64(0)
	if base.F64_gt(rP, rQ)|base.F64_lt(rP, rQ) != 1 {
		a4 = a + 13696
		a5 = t
		goto ah
	}
	goto ae
d1:
	if ac&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto ag
aR:
	lp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838]))) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[839]))) = lp
	goto aS
fC:
	if ad&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[839]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838]))) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[839]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto aS
fD:
	eN = a + 13696
	if lq == 0 {
		a4 = eN
		a5 = t
		goto ah
	}
	Ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = Ml
	Mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = Mm
	xv = Fn10003(m, a+2288)
	b = m.M
	if xv == 0 {
		a4 = eN
		a5 = t
		goto ah
	}
	goto ae
aj:
	lB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = lB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = lB
	goto ak
ai:
	MD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if MD != 0 {
		goto fE
	}
	ZJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(ZJ) == 0 {
		t = a5
		goto bC
	}
fE:
	Fn10117(m)
	b = m.M
	ME = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ME
	MF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = MF
	Fn9116(m, a+16096, a+2176)
	b = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	t = a5
	goto bC
d4:
	Mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = Mx
	My = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = My
	Fn9207(m, a+16096, a+2208)
	b = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	Mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Mz
	MA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = MA
	ZI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	cp = c + base.I32_trunc_sat_f64_u(ZI)
	xC = *(*int32)(unsafe.Add(b, uint32(cp)))
	if uint32(xC) < 3 {
		goto aT
	}
	xD = *(*int32)(unsafe.Add(b, uint32(cp)+8))
	if uint32(xD) <= 2 {
		goto aT
	}
	xE = *(*int32)(unsafe.Add(b, uint32(cp)+4))
	af = *(*int64)(unsafe.Add(b, uint32(c+xE)+16))
	if af == 0 {
		goto aT
	}
	if 18444492273895866367 < uint64(af) {
		goto fF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[841]))) = af
aU:
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840])))
	if 1 < uint64(lA+-1) {
		goto fG
	}
	rR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[841])))
	rS = float64(0)
	if base.F64_gt(rR, rS)|base.F64_lt(rR, rS) != 1 {
		a6 = u
		goto al
	}
	goto ai
d5:
	if ae&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto ak
aT:
	lz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840]))) = lz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[841]))) = lz
	goto aU
fF:
	if af&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[841]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840]))) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[841]))) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto aU
fG:
	if lA == 0 {
		a6 = u
		goto al
	}
	MB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = MB
	MC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = MC
	xF = Fn10003(m, a+2192)
	b = m.M
	if xF == 0 {
		a6 = u
		goto al
	}
	goto ai
d7:
	M1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = M1
	M2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = M2
	Fn10157(m, a+13536, a+2016, 139696, 4895880)
	b = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = be
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = do
	M3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = M3
	M4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = M4
	M5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = M5
	M6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = M6
	eS = 3
	Fn9120(m, a+13472, eS)
	b = m.M
	ZO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	H = c + base.I32_trunc_sat_f64_u(ZO)
	ZP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(b, uint32(H)+24)) = ZP
	M7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(b, uint32(H)+16)) = uint8(M7)
	ZQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(H)+32)) = ZQ
	M8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(H)+17)) = uint8(M8)
	*(*uint8)(unsafe.Add(b, uint32(H)+18)) = uint8(be)
	*(*float64)(unsafe.Add(b, uint32(H)+40)) = do
	*(*uint16)(unsafe.Add(b, uint32(H))) = uint16(eS)
	eT = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[842])))
	if eT != 0 {
		goto fH
	}
	xP = Fn10115(m, 655480)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[843]))) = base.F64_convert_i32_u(xP)
	lK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[844]))) = lK
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = lK
	M9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = M9
	Na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = Na
	Nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[843])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = Nb
	Fn9394(m, a+16096, a+2000, 2410368, a+1984)
	b = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
fI:
	bs = Fn10049(m, av, 72)
	b = m.M
	bt = c + bs
	*(*int64)(unsafe.Add(b, uint32(bt)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bt)+4)) = bs + 16
	eU = 0
	*(*int32)(unsafe.Add(b, uint32(bt))) = eU
	Nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = Nc
	Nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = Nd
	Fn10109(m, bs, eU, a+1968)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bt))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[845]))) = base.F64_convert_i32_u(bs)
	lL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[846]))) = lL
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = lL
	Ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = Ne
	Nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = Nf
	Ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[845])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = Ng
	Fn9301(m, a+16096, a+1952, a+1936)
	b = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	Nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Nh
	Ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Ni
	u = a6
	goto bD
d8:
	*(*uint16)(unsafe.Add(b, uint32(G)+6)) = uint16(eR)
	goto d9
fH:
	*(*uint16)(unsafe.Add(b, uint32(H)+6)) = uint16(eT)
	goto fI
d:
	I = 1
	J = A
	goto g
fJ:
	cq = 1
	if base.I32_wrap_i64(c2) != cq {
		I = cq
		J = aS
		goto g
	}
	if base.I32_trunc_sat_f64_u(rU) != 1 {
		I = cq
		J = aS
		goto g
	}
	goto dC
dA:
	Nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[847]))) = Nq
	Nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[848]))) = Nr
	Fn9872(m, a+16096, a+9040)
	b = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c2
	Ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Ns
	rU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if c2 != 1 {
		goto fJ
	}
	rV = rU
	goto dB
bt:
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = lU
	lV = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[849]))) = lV
	lW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[850]))) = lW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[851]))) = lU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[852]))) = lT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[853]))) = lV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[854]))) = lW
	Fn9303(m, a+16096, a+8992, a+8976, -1892672149)
	b = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	Nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Nx
	Ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Ny
	Nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[855]))) = Nz
	NA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[856]))) = NA
	Fn10157(m, a+16096, a+8960, 96600, 4899984)
	b = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[857]))) = lY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[858]))) = lX
	Fn10157(m, a+16096, a+8944, 183536, 4900056)
	b = m.M
	x2 = m.ExcPending
	if x2 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = lZ
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = l9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[859]))) = l9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[860]))) = lZ
	Fn10157(m, a+16096, a+8928, 111736, 4900128)
	b = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = mb
	NB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[861]))) = NB
	NC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[862]))) = NC
	ND = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[863]))) = ND
	NE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[864]))) = NE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[865]))) = mb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[866]))) = ma
	Fn9870(m, a+16096, a+8912, a+8896, a+8880)
	b = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	NF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = NF
	NG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = NG
	goto dE
dD:
	if lS == 0 {
		goto bu
	}
	Nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[867]))) = Nv
	Nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[868]))) = Nw
	xZ = Fn10003(m, a+9008)
	b = m.M
	if xZ == 0 {
		goto bu
	}
	goto bt
fK:
	cr = 1
	if base.I32_wrap_i64(c3) != cr {
		I = cr
		J = aT
		goto g
	}
	if base.I32_trunc_sat_f64_u(rZ) != 1 {
		I = cr
		J = aT
		goto g
	}
	goto dI
dG:
	NO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[869]))) = NO
	NP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[870]))) = NP
	Fn9872(m, a+16096, a+8784)
	b = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c3
	NQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = NQ
	rZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if c3 != 1 {
		goto fK
	}
	r0 = rZ
	goto dH
bv:
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = mk
	ml = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[871]))) = ml
	mm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[872]))) = mm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[873]))) = mk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[874]))) = mj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[875]))) = ml
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[876]))) = mm
	Fn9303(m, a+16096, a+8736, a+8720, -1892672149)
	b = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	NV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = NV
	NW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = NW
	NX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[877]))) = NX
	NY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[878]))) = NY
	Fn10157(m, a+16096, a+8704, 624312, 4900416)
	b = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = mo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[879]))) = mo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[880]))) = mn
	Fn10157(m, a+16096, a+8688, 183536, 4900488)
	b = m.M
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = mq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[881]))) = mq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[882]))) = mp
	Fn10157(m, a+16096, a+8672, 111736, 4900560)
	b = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = ms
	NZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[883]))) = NZ
	N0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[884]))) = N0
	N1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[885]))) = N1
	N2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[886]))) = N2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[887]))) = ms
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[888]))) = mr
	Fn9870(m, a+16096, a+8656, a+8640, a+8624)
	b = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	N3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = N3
	N4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = N4
	goto dK
dJ:
	if mi == 0 {
		goto bw
	}
	NT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[889]))) = NT
	NU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[890]))) = NU
	yc = Fn10003(m, a+8752)
	b = m.M
	if yc == 0 {
		goto bw
	}
	goto bv
fL:
	cs = 1
	if base.I32_wrap_i64(c4) != cs {
		I = cs
		J = bf
		goto g
	}
	if base.I32_trunc_sat_f64_u(r4) != 1 {
		I = cs
		J = bf
		goto g
	}
	goto dO
dM:
	Oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[891]))) = Oc
	Od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[892]))) = Od
	Fn9872(m, a+16096, a+8528)
	b = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c4
	Oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Oe
	r4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if c4 != 1 {
		goto fL
	}
	r5 = r4
	goto dN
e:
	Rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if Rc != 0 {
		goto fM
	}
	Z2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(Z2) == 0 {
		goto fN
	}
fM:
	Fn10117(m)
	b = m.M
	Rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[893]))) = Rd
	Re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[894]))) = Re
	Fn9116(m, a+16096, a+7104)
	b = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
fN:
	if z != 0 {
		A = l
		goto d
	}
	Z3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	zL = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Z3))+12))
	if zL == 0 {
		goto fO
	}
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = n5
	n6 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[895]))) = n6
	n7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[896]))) = n7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[897]))) = n5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[898]))) = n4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[899]))) = n6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[900]))) = n7
	Fn9303(m, a+16096, a+7088, a+7072, -378767545)
	b = m.M
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	Rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Rf
	Rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Rg
	Rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[901]))) = Rh
	Ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[902]))) = Ri
	Fn10157(m, a+16096, a+7056, 646912, 4901784)
	b = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = n9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = n9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = n8
	if aB != 72 {
		goto fP
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(b, _consts[81]))
	cD = ff + aA
	zO = *(*int32)(unsafe.Add(b, uint32(cD)))
	if uint32(zO) <= uint32(fe) {
		goto fQ
	}
	zP = *(*int32)(unsafe.Add(b, uint32(cD)+8))
	if uint32(fe) < uint32(zP) {
		goto fR
	}
fQ:
	oa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oa
m:
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = oc
	Rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Rj
	if base.I32_wrap_i64(oc) != 0 {
		goto fS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[903]))) = base.F64_convert_i32_u(aA)
	od = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[904]))) = od
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[905]))) = od
	Rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[903])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[906]))) = Rk
	Fn9424(m, a+16096, a+6976, 0)
	b = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	Rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Rl
	Rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Rm
fS:
	Rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Rn
	Ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Ro
b1:
	Rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Rx
	Ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Ry
	Rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Rz
	RA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = RA
	if aD != 72 {
		goto fT
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(b, _consts[81]))
	cE = fh + aC
	zU = *(*int32)(unsafe.Add(b, uint32(cE)))
	if uint32(zU) <= uint32(fg) {
		goto fU
	}
	zV = *(*int32)(unsafe.Add(b, uint32(cE)+8))
	if uint32(fg) < uint32(zV) {
		goto fV
	}
fU:
	oi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oi
n:
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = ok
	RB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = RB
	if base.I32_wrap_i64(ok) != 0 {
		goto fW
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[907]))) = base.F64_convert_i32_u(aC)
	ol = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[908]))) = ol
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[909]))) = ol
	RC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[907])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[910]))) = RC
	Fn9424(m, a+16096, a+6896, 0)
	b = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	RD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = RD
	RE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = RE
fW:
	RF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = RF
	RG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = RG
b2:
	RP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = RP
	RQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = RQ
	if aF != 72 {
		goto fX
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(b, _consts[81]))
	cF = fj + aE
	z0 = *(*int32)(unsafe.Add(b, uint32(cF)))
	if uint32(z0) <= uint32(fi) {
		goto fY
	}
	z1 = *(*int32)(unsafe.Add(b, uint32(cF)+8))
	if uint32(fi) < uint32(z1) {
		goto fZ
	}
fY:
	oq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oq
o:
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = os
	RR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = RR
	if base.I32_wrap_i64(os) != 0 {
		goto f0
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[911]))) = base.F64_convert_i32_u(aE)
	ot = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[912]))) = ot
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[913]))) = ot
	RS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[911])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[914]))) = RS
	Fn9424(m, a+16096, a+6816, 0)
	b = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	RT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = RT
	RU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = RU
f0:
	RV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = RV
	RW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = RW
b3:
	R5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = R5
	R6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = R6
	R7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[915]))) = R7
	R8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[916]))) = R8
	Fn10157(m, a+16096, a+6800, 624496, 4901856)
	b = m.M
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = oz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = oz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = oy
	Z4 = *(*float64)(unsafe.Add(b, uint32(l8)))
	R9 = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	fk = 8
	Fn9120(m, a+16096, fk)
	b = m.M
	Sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = Sa
	Sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = Sb
	Z5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	h = c + base.I32_trunc_sat_f64_u(Z5)
	z7 = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(z7)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4693607881033908224
	Z6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = Z6
	Sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(Sc)
	Z7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = Z7
	Sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(Sd)
	Z8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(h)+48)) = Z8
	Se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(h)+19)) = uint8(Se)
	Z9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(h)+56)) = Z9
	Sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(h)+20)) = uint8(Sf)
	aaa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(h)+64)) = aaa
	Sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(h)+21)) = uint8(Sg)
	aab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(h)+72)) = aab
	Sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(b, uint32(h)+22)) = uint8(Sh)
	*(*uint8)(unsafe.Add(b, uint32(h)+23)) = uint8(R9)
	*(*float64)(unsafe.Add(b, uint32(h)+80)) = Z4
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(fk)
	fl = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[917])))
	if fl != 0 {
		goto f1
	}
	z8 = Fn10115(m, 656048)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[918]))) = base.F64_convert_i32_u(z8)
	oA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[919]))) = oA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[920]))) = oA
	Si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[921]))) = Si
	Sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[922]))) = Sj
	Sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[918])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[923]))) = Sk
	Fn9394(m, a+16096, a+6784, 2411376, a+6768)
	b = m.M
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
f2:
	Sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[924]))) = Sl
	Sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[925]))) = Sm
	Sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[926]))) = Sn
	So = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[927]))) = So
	Sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[928]))) = Sp
	Sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[929]))) = Sq
	Fn9870(m, a+16096, a+6752, a+6736, a+6720)
	b = m.M
	Aa = m.ExcPending
	if Aa != 0 {
		goto a
	}
	Sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Sr
	Ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Ss
	e = j
	cW = l
	goto c
Z:
	l = cW
	z = 0
	goto e
aa:
	mF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = mF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = mF
	goto ab
dQ:
	Oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[930]))) = Oj
	Ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[931]))) = Ok
	Fn9207(m, a+16096, a+8464)
	b = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	Ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = Ol
	Om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = Om
	ZV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	cu = c + base.I32_trunc_sat_f64_u(ZV)
	yv = *(*int32)(unsafe.Add(b, uint32(cu)))
	if uint32(yv) < 3 {
		goto aV
	}
	yw = *(*int32)(unsafe.Add(b, uint32(cu)+8))
	if uint32(yw) <= 2 {
		goto aV
	}
	yx = *(*int32)(unsafe.Add(b, uint32(cu)+4))
	ah = *(*int64)(unsafe.Add(b, uint32(c+yx)+16))
	if ah == 0 {
		goto aV
	}
	if 18444492273895866367 < uint64(ah) {
		goto f3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[933]))) = ah
aW:
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932])))
	if 1 < uint64(mE+-1) {
		goto f4
	}
	r6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[933])))
	r7 = float64(0)
	if base.F64_gt(r6, r7)|base.F64_lt(r6, r7) == 1 {
		goto Z
	}
	a7 = a + 13488
	B = k
	goto ac
dR:
	if ag&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto ab
aV:
	mD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932]))) = mD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[933]))) = mD
	goto aW
f3:
	if ah&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[933]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932]))) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[933]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto aW
f4:
	eZ = a + 13488
	if mE == 0 {
		a7 = eZ
		B = k
		goto ac
	}
	On = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[932])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[934]))) = On
	Oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[933])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[935]))) = Oo
	yy = Fn10003(m, a+8448)
	b = m.M
	if yy != 0 {
		goto Z
	}
	a7 = eZ
	B = k
	goto ac
dT:
	OG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[936]))) = OG
	OH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[937]))) = OH
	Fn10157(m, a+16096, a+8256, 139696, 4900992)
	b = m.M
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = mS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[938]))) = mS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[939]))) = mR
	yH = Fn10129(m, a+8240, 102208, 10)
	b = m.M
	if yH == 0 {
		goto f5
	}
	OI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[940]))) = OI
	OJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[941]))) = OJ
	Fn8778(m, a+11552, a+8224)
	b = m.M
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[942])))
	if 1 < uint64(mT+-1) {
		goto f6
	}
	r8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[943])))
	r9 = float64(0)
	if base.F64_gt(r8, r9)|base.F64_lt(r8, r9) == 1 {
		goto b4
	}
b5:
	Qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[944]))) = Qj
	Qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[945]))) = Qk
	Fn10157(m, a+16096, a+8080, 183536, 4901208)
	b = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = nH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[946]))) = nH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[947]))) = nG
	Fn10157(m, a+16096, a+8064, 111736, 4901280)
	b = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = nJ
	Ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[948]))) = Ql
	Qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[949]))) = Qm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[950]))) = nJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[951]))) = nI
	Fn8757(m, a+16096, a+8048, a+8032)
	b = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	Qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Qn
	Qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Qo
f7:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bZ
	Qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = Qp
	cz = 1
	if base.B2i32(bZ == 0) == 0 {
		goto f8
	}
	fa = cz
f9:
	l = 7
	z = fa
	goto e
dU:
	bu = Fn10049(m, aU, 72)
	b = m.M
	bv = c + bu
	*(*int64)(unsafe.Add(b, uint32(bv)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bv)+4)) = bu + 16
	e0 = 0
	*(*int32)(unsafe.Add(b, uint32(bv))) = e0
	Oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[952]))) = Oz
	OA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[953]))) = OA
	Fn10109(m, bu, e0, a+8304)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bv))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[954]))) = base.F64_convert_i32_u(bu)
	mQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[955]))) = mQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[956]))) = mQ
	OB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[957]))) = OB
	OC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[958]))) = OC
	OD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[954])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[959]))) = OD
	Fn9301(m, a+16096, a+8288, a+8272)
	b = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	OE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = OE
	OF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = OF
	k = B
	goto h
f8:
	bh = 7
	Z1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	aL = base.I32_trunc_sat_f64_u(Z1)
	if bZ != bh {
		goto ga
	}
	if aL == 0 {
		l = bh
		z = cz
		goto e
	}
ga:
	aM = base.I32_wrap_i64(bZ)
	zq = base.B2i32(aM != 72)
	if aM != 72 {
		goto gb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	zr = *(*int32)(unsafe.Add(b, uint32(c+aL)))
	sf = base.F64_convert_i32_u(zr)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = sf
	sh = sf
gc:
	if base.F64_ne(sh, float64(1)) != 0 {
		l = bh
		z = cz
		goto e
	}
	zt = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if zt != 0 {
		goto b6
	}
	if aM != 72 {
		goto b7
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(b, _consts[81]))
	cA = fc + aL
	zu = *(*int32)(unsafe.Add(b, uint32(cA)))
	if uint32(zu) <= uint32(fb) {
		goto gd
	}
	zv = *(*int32)(unsafe.Add(b, uint32(cA)+8))
	if uint32(fb) < uint32(zv) {
		goto ge
	}
gd:
	nK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nK
p:
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = nM
	Qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Qt
	if base.I32_wrap_i64(nM) != 0 {
		goto gf
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[960]))) = base.F64_convert_i32_u(aL)
	nN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[961]))) = nN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[962]))) = nN
	Qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[960])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[963]))) = Qu
	Fn9424(m, a+16096, a+7776, 0)
	b = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	Qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = Qv
	Qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Qw
gf:
	Qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Qx
	Qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Qy
b8:
	by = Fn10049(m, aU, 72)
	b = m.M
	bz = c + by
	*(*int64)(unsafe.Add(b, uint32(bz)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bz)+4)) = by + 16
	fd = 0
	*(*int32)(unsafe.Add(b, uint32(bz))) = fd
	QR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[964]))) = QR
	QS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[965]))) = QS
	Fn10109(m, by, fd, a+7760)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bz))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[966]))) = base.F64_convert_i32_u(by)
	n0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[967]))) = n0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[968]))) = n0
	QT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[969]))) = QT
	QU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[970]))) = QU
	QV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[966])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[971]))) = QV
	Fn9301(m, a+16096, a+7744, a+7728)
	b = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	QW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = QW
	QX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = QX
	k = B
	goto h
f5:
	OW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[972]))) = OW
	OX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[973]))) = OX
	Fn8778(m, a+11392, a+7712)
	b = m.M
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[974])))
	if 1 < uint64(m2+-1) {
		goto gg
	}
	sa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[975])))
	sb = float64(0)
	if base.F64_gt(sa, sb)|base.F64_lt(sa, sb) == 1 {
		goto b9
	}
ca:
	Pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[976]))) = Pa
	Pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[977]))) = Pb
	Fn10157(m, a+16096, a+7552, 594416, 4901568)
	b = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ne
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[978]))) = ne
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[979]))) = nd
	Fn10157(m, a+16096, a+7536, 183536, 4901640)
	b = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = ng
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[980]))) = ng
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[981]))) = nf
	Fn10157(m, a+16096, a+7520, 111736, 4901712)
	b = m.M
	yV = m.ExcPending
	if yV != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = ni
	Pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[982]))) = Pc
	Pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[983]))) = Pd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[984]))) = ni
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[985]))) = nh
	Fn8757(m, a+16096, a+7504, a+7488)
	b = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto a
	}
	Pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Pe
	Pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Pf
gh:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = bY
	Pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = Pg
	cv = 1
	if bY == 0 {
		fa = cv
		goto f9
	}
	bg = 7
	ZW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	aH = base.I32_trunc_sat_f64_u(ZW)
	if bY != bg {
		goto gi
	}
	if aH == 0 {
		l = bg
		z = cv
		goto e
	}
gi:
	aI = base.I32_wrap_i64(bY)
	yX = base.B2i32(aI != 72)
	if aI != 72 {
		goto gj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	yY = *(*int32)(unsafe.Add(b, uint32(c+aH)))
	sc = base.F64_convert_i32_u(yY)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = sc
	se = sc
gk:
	if base.F64_ne(se, float64(1)) != 0 {
		l = bg
		z = cv
		goto e
	}
	y0 = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if y0 != 0 {
		goto cb
	}
	if aI != 72 {
		goto cc
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(b, _consts[81]))
	cw = e2 + aH
	y1 = *(*int32)(unsafe.Add(b, uint32(cw)))
	if uint32(y1) <= uint32(e1) {
		goto gl
	}
	y2 = *(*int32)(unsafe.Add(b, uint32(cw)+8))
	if uint32(e1) < uint32(y2) {
		goto gm
	}
gl:
	nj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nj
q:
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = nl
	Pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Pk
	if base.I32_wrap_i64(nl) != 0 {
		goto gn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[986]))) = base.F64_convert_i32_u(aH)
	nm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[987]))) = nm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[988]))) = nm
	Pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[986])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[989]))) = Pl
	Fn9424(m, a+16096, a+7200, 0)
	b = m.M
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	Pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = Pm
	Pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Pn
gn:
	Po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Po
	Pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Pp
cd:
	P4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = P4
	P5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = P5
	e7 = 2
	Fn9120(m, a+16096, e7)
	b = m.M
	P6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = P6
	P7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = P7
	ZZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	aK = c + base.I32_trunc_sat_f64_u(ZZ)
	zj = 195
	*(*uint8)(unsafe.Add(b, uint32(aK)+16)) = uint8(zj)
	*(*int64)(unsafe.Add(b, uint32(aK)+24)) = 4693371692192366592
	Z0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(aK)+32)) = Z0
	P8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(aK)+17)) = uint8(P8)
	*(*uint16)(unsafe.Add(b, uint32(aK))) = uint16(e7)
	e8 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[990])))
	if e8 != 0 {
		goto gp
	}
	zk = Fn10115(m, 656016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[991]))) = base.F64_convert_i32_u(zk)
	nE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[992]))) = nE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[993]))) = nE
	P9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[994]))) = P9
	Qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[995]))) = Qa
	Qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[991])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[996]))) = Qb
	Fn9394(m, a+16096, a+7184, 2411304, a+7168)
	b = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
gq:
	bw = Fn10049(m, aU, 72)
	b = m.M
	bx = c + bw
	*(*int64)(unsafe.Add(b, uint32(bx)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bx)+4)) = bw + 16
	e9 = 0
	*(*int32)(unsafe.Add(b, uint32(bx))) = e9
	Qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[997]))) = Qc
	Qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[998]))) = Qd
	Fn10109(m, bw, e9, a+7152)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bx))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[999]))) = base.F64_convert_i32_u(bw)
	nF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1000]))) = nF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1001]))) = nF
	Qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1002]))) = Qe
	Qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1003]))) = Qf
	Qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[999])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1004]))) = Qg
	Fn9301(m, a+16096, a+7136, a+7120)
	b = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	Qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Qh
	Qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Qi
	k = B
	goto h
b4:
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = mV
	mW = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1005]))) = mW
	mX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1006]))) = mX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1007]))) = mV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1008]))) = mU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1009]))) = mW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1010]))) = mX
	Fn9303(m, a+16096, a+8192, a+8176, -1892672149)
	b = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	OM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = OM
	ON = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = ON
	OO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1011]))) = OO
	OP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1012]))) = OP
	Fn10157(m, a+16096, a+8160, 183536, 4901064)
	b = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = mZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1013]))) = mZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1014]))) = mY
	Fn10157(m, a+16096, a+8144, 111736, 4901136)
	b = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = m1
	OQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1015]))) = OQ
	OR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1016]))) = OR
	OS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1017]))) = OS
	OT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1018]))) = OT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1019]))) = m1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1020]))) = m0
	Fn9870(m, a+16096, a+8128, a+8112, a+8096)
	b = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	OU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = OU
	OV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = OV
	goto f7
f6:
	if mT == 0 {
		goto b5
	}
	OK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[942])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1021]))) = OK
	OL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[943])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1022]))) = OL
	yI = Fn10003(m, a+8208)
	b = m.M
	if yI == 0 {
		goto b5
	}
	goto b4
b9:
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = m4
	m5 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1023]))) = m5
	m6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1024]))) = m6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1025]))) = m4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1026]))) = m3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1027]))) = m5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1028]))) = m6
	Fn9303(m, a+16096, a+7680, a+7664, -1892672149)
	b = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	O0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = O0
	O1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = O1
	O2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1029]))) = O2
	O3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1030]))) = O3
	Fn10157(m, a+16096, a+7648, 594416, 4901352)
	b = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = m8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1031]))) = m8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1032]))) = m7
	Fn10157(m, a+16096, a+7632, 183536, 4901424)
	b = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = na
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1033]))) = na
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1034]))) = m9
	Fn10157(m, a+16096, a+7616, 111736, 4901496)
	b = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = nc
	O4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1035]))) = O4
	O5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1036]))) = O5
	O6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1037]))) = O6
	O7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1038]))) = O7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1039]))) = nc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1040]))) = nb
	Fn9870(m, a+16096, a+7600, a+7584, a+7568)
	b = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	O8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = O8
	O9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = O9
	goto gh
gg:
	if m2 == 0 {
		goto ca
	}
	OY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[974])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1041]))) = OY
	OZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[975])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1042]))) = OZ
	yN = Fn10003(m, a+7696)
	b = m.M
	if yN == 0 {
		goto ca
	}
	goto b9
cc:
	if aI&-129 != 67 {
		goto gr
	}
	nA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1043]))) = nA
	nB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1044]))) = nB
	PW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1045]))) = PW
	PX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1046]))) = PX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1047]))) = nA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1048]))) = nB
	Fn9060(m, a+16096, a+7232, a+7216)
	b = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	PY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = PY
	PZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = PZ
	goto cd
cb:
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = no
	np = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1049]))) = np
	nq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1050]))) = nq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1051]))) = no
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1052]))) = nn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1053]))) = np
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1054]))) = nq
	Fn9303(m, a+16096, a+7456, a+7440, -378767545)
	b = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	Pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = Pq
	Pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Pr
	if aI != 72 {
		goto gs
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(b, _consts[81]))
	cy = e4 + aH
	y7 = *(*int32)(unsafe.Add(b, uint32(cy)))
	if uint32(y7) <= uint32(e3) {
		goto gt
	}
	y8 = *(*int32)(unsafe.Add(b, uint32(cy)+8))
	if uint32(e3) < uint32(y8) {
		goto gu
	}
gt:
	nr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nr
r:
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = nt
	Ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = Ps
	if base.I32_wrap_i64(nt) != 0 {
		goto gv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1055]))) = base.F64_convert_i32_u(aH)
	nu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1056]))) = nu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1057]))) = nu
	Pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1055])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1058]))) = Pt
	Fn9424(m, a+16096, a+7360, 0)
	b = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	Pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = Pu
	Pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = Pv
gv:
	Pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = Pw
	Px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = Px
ce:
	PG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = PG
	PH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = PH
	e5 = 2
	Fn9120(m, a+16096, e5)
	b = m.M
	PI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = PI
	PJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = PJ
	ZX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	aJ = c + base.I32_trunc_sat_f64_u(ZX)
	zd = 195
	*(*uint8)(unsafe.Add(b, uint32(aJ)+16)) = uint8(zd)
	*(*int64)(unsafe.Add(b, uint32(aJ)+24)) = 4693371692192366592
	ZY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(aJ)+32)) = ZY
	PK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(aJ)+17)) = uint8(PK)
	*(*uint16)(unsafe.Add(b, uint32(aJ))) = uint16(e5)
	e6 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1059])))
	if e6 != 0 {
		goto gw
	}
	ze = Fn10115(m, 655984)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1060]))) = base.F64_convert_i32_u(ze)
	nz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1061]))) = nz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1062]))) = nz
	PL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1063]))) = PL
	PM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1064]))) = PM
	PN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1060])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1065]))) = PN
	Fn9394(m, a+16096, a+7344, 2411232, a+7328)
	b = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
gx:
	PO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1066]))) = PO
	PP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1067]))) = PP
	PQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1068]))) = PQ
	PR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1069]))) = PR
	PS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1070]))) = PS
	PT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1071]))) = PT
	Fn9870(m, a+16096, a+7312, a+7296, a+7280)
	b = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	PU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = PU
	PV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = PV
	k = B
	goto h
gy:
	cx = 1
	if base.I32_wrap_i64(c8) != cx {
		l = bg
		z = cx
		goto e
	}
	if base.I32_trunc_sat_f64_u(sd) != 1 {
		l = bg
		z = cx
		goto e
	}
	y5 = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if y5 == 0 {
		goto cc
	}
	goto cb
gj:
	Ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1072]))) = Ph
	Pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1073]))) = Pi
	Fn9872(m, a+16096, a+7472)
	b = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c8
	Pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Pj
	sd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if c8 != 1 {
		goto gy
	}
	se = sd
	goto gk
gm:
	y3 = *(*int32)(unsafe.Add(b, uint32(cw)+4))
	ai = *(*int64)(unsafe.Add(b, uint32(e2+y3+0)))
	if ai == 0 {
		nk = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nk
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nk
		goto q
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ai
		goto q
	}
	if ai&4398046511104 != 0 {
		Fn9998(m, a+16096, ai)
		b = m.M
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto q
gs:
	if aI&-129 != 67 {
		goto gz
	}
	nv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1074]))) = nv
	nw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1075]))) = nw
	Py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1076]))) = Py
	Pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1077]))) = Pz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1078]))) = nv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1079]))) = nw
	Fn9060(m, a+16096, a+7392, a+7376)
	b = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	PA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = PA
	PB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = PB
	goto ce
gu:
	y9 = *(*int32)(unsafe.Add(b, uint32(cy)+4))
	aj = *(*int64)(unsafe.Add(b, uint32(e4+y9+0)))
	if aj == 0 {
		ns = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = ns
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ns
		goto r
	}
	if !(18444492273895866367 < uint64(aj)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = aj
		goto r
	}
	if aj&4398046511104 != 0 {
		Fn9998(m, a+16096, aj)
		b = m.M
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(aj)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aj))
	goto r
gz:
	nx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1080]))) = nx
	ny = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1081]))) = ny
	PC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1082]))) = PC
	PD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1083]))) = PD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1084]))) = nx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1085]))) = ny
	Fn9878(m, a+16096, a+7424, a+7408)
	b = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	PE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = PE
	PF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = PF
	goto ce
gw:
	*(*uint16)(unsafe.Add(b, uint32(aJ)+6)) = uint16(e6)
	goto gx
gr:
	nC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1086]))) = nC
	nD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1087]))) = nD
	P0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1088]))) = P0
	P1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1089]))) = P1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1090]))) = nC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1091]))) = nD
	Fn9878(m, a+16096, a+7264, a+7248)
	b = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	P2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = P2
	P3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = P3
	goto cd
gp:
	*(*uint16)(unsafe.Add(b, uint32(aK)+6)) = uint16(e8)
	goto gq
aX:
	Q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1092]))) = Q4
	Q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1093]))) = Q5
	Q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1094]))) = Q6
	Q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1095]))) = Q7
	Q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1096]))) = Q8
	Q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1097]))) = Q9
	Fn9870(m, a+16096, a+7888, a+7872, a+7856)
	b = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	Ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Ra
	Rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Rb
	k = B
	goto h
s:
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = n2
	QY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = QY
	if base.I32_wrap_i64(n2) != 0 {
		goto gA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1098]))) = base.F64_convert_i32_u(aL)
	n3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1099]))) = n3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1100]))) = n3
	QZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1098])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1101]))) = QZ
	Fn9424(m, a+16096, a+7904, 0)
	b = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	Q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = Q0
	Q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = Q1
gA:
	Q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = Q2
	Q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = Q3
	goto aX
aY:
	n1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = n1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = n1
	goto s
b7:
	if aM&-129 != 67 {
		goto gB
	}
	nW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1102]))) = nW
	nX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1103]))) = nX
	QJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1104]))) = QJ
	QK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1105]))) = QK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1106]))) = nW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1107]))) = nX
	Fn9060(m, a+16096, a+7808, a+7792)
	b = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	QL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = QL
	QM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = QM
	goto b8
b6:
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = nP
	nQ = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1108]))) = nQ
	nR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1109]))) = nR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1110]))) = nP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1111]))) = nO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1112]))) = nQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1113]))) = nR
	Fn9303(m, a+16096, a+8000, a+7984, -378767545)
	b = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	Qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = Qz
	QA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = QA
	if aM != 72 {
		goto gC
	}
	cC = c + aL
	zA = *(*int32)(unsafe.Add(b, uint32(cC)))
	if zA == 0 {
		goto aY
	}
	zB = *(*int32)(unsafe.Add(b, uint32(cC)+8))
	if zB == 0 {
		goto aY
	}
	zC = *(*int32)(unsafe.Add(b, uint32(cC)+4))
	al = *(*int64)(unsafe.Add(b, uint32(c+zC)))
	if al == 0 {
		goto aY
	}
	if 18444492273895866367 < uint64(al) {
		goto gD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = al
	goto s
gE:
	cB = 1
	if base.I32_wrap_i64(c9) != cB {
		l = bh
		z = cB
		goto e
	}
	if base.I32_trunc_sat_f64_u(sg) != 1 {
		l = bh
		z = cB
		goto e
	}
	zy = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if zy == 0 {
		goto b7
	}
	goto b6
gb:
	Qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1114]))) = Qq
	Qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1115]))) = Qr
	Fn9872(m, a+16096, a+8016)
	b = m.M
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c9
	Qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Qs
	sg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if c9 != 1 {
		goto gE
	}
	sh = sg
	goto gc
ge:
	zw = *(*int32)(unsafe.Add(b, uint32(cA)+4))
	ak = *(*int64)(unsafe.Add(b, uint32(fc+zw+0)))
	if ak == 0 {
		nL = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nL
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nL
		goto p
	}
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ak
		goto p
	}
	if ak&4398046511104 != 0 {
		Fn9998(m, a+16096, ak)
		b = m.M
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ak)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ak))
	goto p
gC:
	if aM&-129 != 67 {
		goto gF
	}
	nS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1116]))) = nS
	nT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1117]))) = nT
	QB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1118]))) = QB
	QC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1119]))) = QC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1120]))) = nS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1121]))) = nT
	Fn9060(m, a+16096, a+7936, a+7920)
	b = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	QD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = QD
	QE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = QE
	goto aX
gD:
	if al&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	goto s
gF:
	nU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1122]))) = nU
	nV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1123]))) = nV
	QF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1124]))) = QF
	QG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1125]))) = QG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1126]))) = nU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1127]))) = nV
	Fn9878(m, a+16096, a+7968, a+7952)
	b = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	QH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = QH
	QI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = QI
	goto aX
gB:
	nY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1128]))) = nY
	nZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1129]))) = nZ
	QN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1130]))) = QN
	QO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1131]))) = QO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1132]))) = nY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1133]))) = nZ
	Fn9878(m, a+16096, a+7840, a+7824)
	b = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	QP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = QP
	QQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = QQ
	goto b8
fO:
	St = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1134]))) = St
	Su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1135]))) = Su
	Fn10157(m, a+16096, a+6704, 646912, 4901928)
	b = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = oC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = oC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = oB
	if aB != 72 {
		goto gG
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(b, _consts[81]))
	cG = fn + aA
	Ac = *(*int32)(unsafe.Add(b, uint32(cG)))
	if uint32(Ac) <= uint32(fm) {
		goto gH
	}
	Ad = *(*int32)(unsafe.Add(b, uint32(cG)+8))
	if uint32(fm) < uint32(Ad) {
		goto gI
	}
gH:
	oD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oD
t:
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = oF
	Sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Sv
	if base.I32_wrap_i64(oF) != 0 {
		goto gJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1136]))) = base.F64_convert_i32_u(aA)
	oG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1137]))) = oG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1138]))) = oG
	Sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1136])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1139]))) = Sw
	Fn9424(m, a+16096, a+6624, 0)
	b = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	Sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = Sx
	Sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = Sy
gJ:
	Sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = Sz
	SA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = SA
cf:
	SJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = SJ
	SK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = SK
	SL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = SL
	SM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = SM
	if aD != 72 {
		goto gK
	}
	fo = 0
	fp = *(*int32)(unsafe.Add(b, _consts[81]))
	cH = fp + aC
	Ai = *(*int32)(unsafe.Add(b, uint32(cH)))
	if uint32(Ai) <= uint32(fo) {
		goto gL
	}
	Aj = *(*int32)(unsafe.Add(b, uint32(cH)+8))
	if uint32(fo) < uint32(Aj) {
		goto gM
	}
gL:
	oL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oL
u:
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = oN
	SN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = SN
	if base.I32_wrap_i64(oN) != 0 {
		goto gN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1140]))) = base.F64_convert_i32_u(aC)
	oO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1141]))) = oO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1142]))) = oO
	SO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1140])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1143]))) = SO
	Fn9424(m, a+16096, a+6544, 0)
	b = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
	SP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = SP
	SQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = SQ
gN:
	SR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = SR
	SS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = SS
cg:
	S1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = S1
	S2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = S2
	if aF != 72 {
		goto gO
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(b, _consts[81]))
	cI = fr + aE
	Ao = *(*int32)(unsafe.Add(b, uint32(cI)))
	if uint32(Ao) <= uint32(fq) {
		goto gP
	}
	Ap = *(*int32)(unsafe.Add(b, uint32(cI)+8))
	if uint32(fq) < uint32(Ap) {
		goto gQ
	}
gP:
	oT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oT
v:
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = oV
	S3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = S3
	if base.I32_wrap_i64(oV) != 0 {
		goto gR
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1144]))) = base.F64_convert_i32_u(aE)
	oW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1145]))) = oW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1146]))) = oW
	S4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1144])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1147]))) = S4
	Fn9424(m, a+16096, a+6464, 0)
	b = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	S5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = S5
	S6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = S6
gR:
	S7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = S7
	S8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = S8
ch:
	Th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = Th
	Ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = Ti
	Tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1148]))) = Tj
	Tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1149]))) = Tk
	Fn10157(m, a+16096, a+6448, 624496, 4902000)
	b = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = o2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = o2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = o1
	Tl = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = Tl
	Tm = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = Tm
	fs = 8
	Fn9120(m, a+16096, fs)
	b = m.M
	Tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = Tn
	To = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = To
	aac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	i = c + base.I32_trunc_sat_f64_u(aac)
	Av = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(Av)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693607881033908224
	aad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = aad
	Tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(Tp)
	aae = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = aae
	Tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(Tq)
	aaf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(i)+48)) = aaf
	Tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*uint8)(unsafe.Add(b, uint32(i)+19)) = uint8(Tr)
	aag = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(i)+56)) = aag
	Ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(i)+20)) = uint8(Ts)
	aah = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(i)+64)) = aah
	Tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(i)+21)) = uint8(Tt)
	aai = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(i)+72)) = aai
	Tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*uint8)(unsafe.Add(b, uint32(i)+22)) = uint8(Tu)
	aaj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(i)+80)) = aaj
	Tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(b, uint32(i)+23)) = uint8(Tv)
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(fs)
	ft = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1150])))
	if ft != 0 {
		goto gS
	}
	Aw = Fn10115(m, 656128)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1151]))) = base.F64_convert_i32_u(Aw)
	o3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1152]))) = o3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1153]))) = o3
	Tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1154]))) = Tw
	Tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1155]))) = Tx
	Ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1151])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1156]))) = Ty
	Fn9394(m, a+16096, a+6432, 2411448, a+6416)
	b = m.M
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
gT:
	bA = Fn10049(m, aU, 72)
	b = m.M
	bB = c + bA
	*(*int64)(unsafe.Add(b, uint32(bB)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bB)+4)) = bA + 16
	fu = 0
	*(*int32)(unsafe.Add(b, uint32(bB))) = fu
	Tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1157]))) = Tz
	TA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1158]))) = TA
	Fn10109(m, bA, fu, a+6400)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bB))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1159]))) = base.F64_convert_i32_u(bA)
	o4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1160]))) = o4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1161]))) = o4
	TB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1162]))) = TB
	TC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1163]))) = TC
	TD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1164]))) = TD
	Fn9301(m, a+16096, a+6384, a+6368)
	b = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	TE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = TE
	TF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = TF
	e = j
	cW = l
	goto c
fP:
	if aB&-129 != 67 {
		goto gU
	}
	oe = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1165]))) = oe
	of = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1166]))) = of
	Rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1167]))) = Rp
	Rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1168]))) = Rq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1169]))) = oe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1170]))) = of
	Fn9060(m, a+16096, a+7008, a+6992)
	b = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	Rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Rr
	Rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Rs
	goto b1
fR:
	zQ = *(*int32)(unsafe.Add(b, uint32(cD)+4))
	am = *(*int64)(unsafe.Add(b, uint32(ff+zQ+0)))
	if am == 0 {
		ob = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = ob
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ob
		goto m
	}
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = am
		goto m
	}
	if am&4398046511104 != 0 {
		Fn9998(m, a+16096, am)
		b = m.M
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(am)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(am))
	goto m
gU:
	og = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1171]))) = og
	oh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1172]))) = oh
	Rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1173]))) = Rt
	Ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1174]))) = Ru
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1175]))) = og
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1176]))) = oh
	Fn9878(m, a+16096, a+7040, a+7024)
	b = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	Rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Rv
	Rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Rw
	goto b1
fT:
	if aD&-129 != 67 {
		goto gV
	}
	om = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1177]))) = om
	on = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1178]))) = on
	RH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1179]))) = RH
	RI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1180]))) = RI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1181]))) = om
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1182]))) = on
	Fn9060(m, a+16096, a+6928, a+6912)
	b = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	RJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = RJ
	RK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = RK
	goto b2
fV:
	zW = *(*int32)(unsafe.Add(b, uint32(cE)+4))
	an = *(*int64)(unsafe.Add(b, uint32(fh+zW+0)))
	if an == 0 {
		oj = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oj
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oj
		goto n
	}
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = an
		goto n
	}
	if an&4398046511104 != 0 {
		Fn9998(m, a+16096, an)
		b = m.M
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(an)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(an))
	goto n
gV:
	oo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1183]))) = oo
	op = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1184]))) = op
	RL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1185]))) = RL
	RM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1186]))) = RM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1187]))) = oo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1188]))) = op
	Fn9878(m, a+16096, a+6960, a+6944)
	b = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	RN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = RN
	RO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = RO
	goto b2
fX:
	if aF&-129 != 67 {
		goto gW
	}
	ou = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1189]))) = ou
	ov = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1190]))) = ov
	RX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1191]))) = RX
	RY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1192]))) = RY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1193]))) = ou
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1194]))) = ov
	Fn9060(m, a+16096, a+6848, a+6832)
	b = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	RZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = RZ
	R0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = R0
	goto b3
fZ:
	z2 = *(*int32)(unsafe.Add(b, uint32(cF)+4))
	ao = *(*int64)(unsafe.Add(b, uint32(fj+z2+0)))
	if ao == 0 {
		or = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = or
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = or
		goto o
	}
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ao
		goto o
	}
	if ao&4398046511104 != 0 {
		Fn9998(m, a+16096, ao)
		b = m.M
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto o
gW:
	ow = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1195]))) = ow
	ox = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1196]))) = ox
	R1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1197]))) = R1
	R2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1198]))) = R2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1199]))) = ow
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1200]))) = ox
	Fn9878(m, a+16096, a+6880, a+6864)
	b = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	R3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = R3
	R4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = R4
	goto b3
f1:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(fl)
	goto f2
gG:
	if aB&-129 != 67 {
		goto gX
	}
	oH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1201]))) = oH
	oI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1202]))) = oI
	SB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1203]))) = SB
	SC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1204]))) = SC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1205]))) = oH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1206]))) = oI
	Fn9060(m, a+16096, a+6656, a+6640)
	b = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	SD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = SD
	SE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = SE
	goto cf
gI:
	Ae = *(*int32)(unsafe.Add(b, uint32(cG)+4))
	ap = *(*int64)(unsafe.Add(b, uint32(fn+Ae+0)))
	if ap == 0 {
		oE = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oE
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oE
		goto t
	}
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ap
		goto t
	}
	if ap&4398046511104 != 0 {
		Fn9998(m, a+16096, ap)
		b = m.M
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ap)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ap))
	goto t
gX:
	oJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1207]))) = oJ
	oK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1208]))) = oK
	SF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1209]))) = SF
	SG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1210]))) = SG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1211]))) = oJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1212]))) = oK
	Fn9878(m, a+16096, a+6688, a+6672)
	b = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	SH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = SH
	SI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = SI
	goto cf
gK:
	if aD&-129 != 67 {
		goto gY
	}
	oP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1213]))) = oP
	oQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1214]))) = oQ
	ST = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1215]))) = ST
	SU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1216]))) = SU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1217]))) = oP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1218]))) = oQ
	Fn9060(m, a+16096, a+6576, a+6560)
	b = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	SV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = SV
	SW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = SW
	goto cg
gM:
	Ak = *(*int32)(unsafe.Add(b, uint32(cH)+4))
	aq = *(*int64)(unsafe.Add(b, uint32(fp+Ak+0)))
	if aq == 0 {
		oM = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oM
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oM
		goto u
	}
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = aq
		goto u
	}
	if aq&4398046511104 != 0 {
		Fn9998(m, a+16096, aq)
		b = m.M
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(aq)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aq))
	goto u
gY:
	oR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1219]))) = oR
	oS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1220]))) = oS
	SX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1221]))) = SX
	SY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1222]))) = SY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1223]))) = oR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1224]))) = oS
	Fn9878(m, a+16096, a+6608, a+6592)
	b = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	SZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = SZ
	S0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = S0
	goto cg
gO:
	if aF&-129 != 67 {
		goto gZ
	}
	oX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1225]))) = oX
	oY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1226]))) = oY
	S9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1227]))) = S9
	Ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1228]))) = Ta
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1229]))) = oX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1230]))) = oY
	Fn9060(m, a+16096, a+6496, a+6480)
	b = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	Tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Tb
	Tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Tc
	goto ch
gQ:
	Aq = *(*int32)(unsafe.Add(b, uint32(cI)+4))
	ar = *(*int64)(unsafe.Add(b, uint32(fr+Aq+0)))
	if ar == 0 {
		oU = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = oU
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = oU
		goto v
	}
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = ar
		goto v
	}
	if ar&4398046511104 != 0 {
		Fn9998(m, a+16096, ar)
		b = m.M
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(ar)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ar))
	goto v
gZ:
	oZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1231]))) = oZ
	o0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1232]))) = o0
	Td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1233]))) = Td
	Te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1234]))) = Te
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1235]))) = oZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1236]))) = o0
	Fn9878(m, a+16096, a+6528, a+6512)
	b = m.M
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	Tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Tf
	Tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Tg
	goto ch
gS:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(ft)
	goto gT
V:
	pg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = pg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = pg
	goto W
U:
	TV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if TV != 0 {
		goto g0
	}
	aam = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(aam) == 0 {
		e = j
		goto c
	}
g0:
	Fn10117(m)
	b = m.M
	TW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = TW
	TX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = TX
	Fn9116(m, a+16096, a+3792)
	b = m.M
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	e = j
	goto c
dt:
	TP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = TP
	TQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = TQ
	Fn9207(m, a+16096, a+3824)
	b = m.M
	AH = m.ExcPending
	if AH != 0 {
		goto a
	}
	TR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = TR
	TS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = TS
	aal = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	cK = c + base.I32_trunc_sat_f64_u(aal)
	AI = *(*int32)(unsafe.Add(b, uint32(cK)))
	if uint32(AI) < 3 {
		goto aZ
	}
	AJ = *(*int32)(unsafe.Add(b, uint32(cK)+8))
	if uint32(AJ) <= 2 {
		goto aZ
	}
	AK = *(*int32)(unsafe.Add(b, uint32(cK)+4))
	at = *(*int64)(unsafe.Add(b, uint32(c+AK)+16))
	if at == 0 {
		goto aZ
	}
	if 18444492273895866367 < uint64(at) {
		goto g1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238]))) = at
a0:
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237])))
	if 1 < uint64(pf+-1) {
		goto g2
	}
	si = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238])))
	sj = float64(0)
	if base.F64_gt(si, sj)|base.F64_lt(si, sj) != 1 {
		a8 = a + 13488
		a9 = v
		goto X
	}
	goto U
du:
	if as&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(as)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(as)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(as))
	goto W
aZ:
	pe = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237]))) = pe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238]))) = pe
	goto a0
g1:
	if at&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(at)), float64(2.251799813685248e+15))
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237]))) = int64(uint64(at)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238]))) = base.F64_convert_i32_u(base.I32_wrap_i64(at))
	goto a0
g2:
	fz = a + 13488
	if pf == 0 {
		a8 = fz
		a9 = v
		goto X
	}
	TT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1237])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = TT
	TU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1238])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = TU
	AL = Fn10003(m, a+3808)
	b = m.M
	if AL == 0 {
		a8 = fz
		a9 = v
		goto X
	}
	goto U
dw:
	Un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = Un
	Uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = Uo
	Fn10157(m, a+16096, a+3632, 139696, 4897176)
	b = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = pt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ps
	Up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Up
	Uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Uq
	fC = 2
	Fn9120(m, a+16096, fC)
	b = m.M
	Ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = Ur
	Us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = Us
	aar = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	aO = c + base.I32_trunc_sat_f64_u(aar)
	aas = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(aO)+24)) = aas
	Ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(aO)+16)) = uint8(Ut)
	aat = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(aO)+32)) = aat
	Uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(aO)+17)) = uint8(Uu)
	*(*uint16)(unsafe.Add(b, uint32(aO))) = uint16(fC)
	fD = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1239])))
	if fD != 0 {
		goto g3
	}
	AV = Fn10115(m, 655632)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1240]))) = base.F64_convert_i32_u(AV)
	pu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1241]))) = pu
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = pu
	Uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = Uv
	Uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = Uw
	Ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1240])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = Ux
	Fn9394(m, a+16096, a+3616, 2410656, a+3600)
	b = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
g4:
	bC = Fn10049(m, av, 72)
	b = m.M
	bD = c + bC
	*(*int64)(unsafe.Add(b, uint32(bD)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bD)+4)) = bC + 16
	fE = 0
	*(*int32)(unsafe.Add(b, uint32(bD))) = fE
	Uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = Uy
	Uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = Uz
	Fn10109(m, bC, fE, a+3584)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bD))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1242]))) = base.F64_convert_i32_u(bC)
	pv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1243]))) = pv
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = pv
	UA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = UA
	UB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = UB
	UC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1242])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = UC
	Fn9301(m, a+16096, a+3568, a+3552)
	b = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	UD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = UD
	UE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = UE
	v = a9
	goto br
dx:
	*(*uint16)(unsafe.Add(b, uint32(aN)+6)) = uint16(fB)
	goto dy
g3:
	*(*uint16)(unsafe.Add(b, uint32(aO)+6)) = uint16(fD)
	goto g4
do:
	UI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = UI
	UJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = UJ
	goto y
bn:
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = pF
	pG = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1244]))) = pG
	pH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1245]))) = pH
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = pF
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = pE
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = pG
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = pH
	Fn9303(m, a+16096, a+1712, a+1696, 1512546099)
	b = m.M
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	UY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = UY
	UZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = UZ
	U0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = U0
	U1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = U1
	Fn10157(m, a+16096, a+1680, 183536, 4894512)
	b = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = pJ
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = pJ
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = pI
	Fn10157(m, a+16096, a+1664, 111736, 4894584)
	b = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = pL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = pK
	fF = 0
	cL = Fn10106(m, fF, 2)
	b = m.M
	U2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = U2
	U3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = U3
	Fn10109(m, cL, fF, a+1648)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cL))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_u(cL)
	pM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = pM
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = pM
	U4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = U4
	U5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = U5
	U6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = U6
	U7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = U7
	U8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = U8
	U9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = U9
	Va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = Va
	Fn9876(m, a+16096, a+1632, a+1616, a+1600, a+1584)
	b = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	Vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Vb
	Vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Vc
	o = ba
	goto bm
cZ:
	if pD == 0 {
		goto bo
	}
	UW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = UW
	UX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = UX
	A2 = Fn10003(m, a+1728)
	b = m.M
	if A2 == 0 {
		goto bo
	}
	goto bn
bk:
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = pZ
	p0 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1246]))) = p0
	p1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1247]))) = p1
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = pZ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = pY
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = p0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = p1
	Fn9303(m, a+16096, a+1424, a+1408, 1512546099)
	b = m.M
	Bc = m.ExcPending
	if Bc != 0 {
		goto a
	}
	Vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Vw
	Vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Vx
	Vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = Vy
	Vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Vz
	Fn10157(m, a+16096, a+1392, 183536, 4894080)
	b = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = p3
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = p3
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = p2
	Fn10157(m, a+16096, a+1376, 111736, 4894152)
	b = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = p5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = p5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = p4
	fH = 0
	cN = Fn10106(m, fH, 2)
	b = m.M
	VA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = VA
	VB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = VB
	Fn10109(m, cN, fH, a+1360)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cN))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(cN)
	p6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = p6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p6
	VC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = VC
	VD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = VD
	VE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = VE
	VF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = VF
	VG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = VG
	VH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = VH
	VI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = VI
	Fn9876(m, a+16096, a+1344, a+1328, a+1312, a+1296)
	b = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	VJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = VJ
	VK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = VK
	n = bc
	goto bj
cQ:
	if pX == 0 {
		goto bl
	}
	Vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Vu
	Vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Vv
	Bb = Fn10003(m, a+1440)
	b = m.M
	if Bb == 0 {
		goto bl
	}
	goto bk
cL:
	V2 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1248]))) = V2
	V3 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1249]))) = V3
	V4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1250]))) = V4
	V5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1251]))) = V5
	Fn9878(m, a+16096, a+10000, a+9984)
	b = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	V6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = V6
	V7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = V7
	goto B
f:
	g = base.F64_add(g, float64(1))
	goto cx
ci:
	XO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1252])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = XO
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1253])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = qF
	if base.I32_wrap_i64(qF) != 72 {
		goto g5
	}
	aaz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	BR = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aaz))+12))
	if BR == 0 {
		goto g6
	}
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = qH
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = qH
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = qG
	Fn10157(m, a+13712, a+400, 111680, 4893432)
	b = m.M
	BS = m.ExcPending
	if BS != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = qJ
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = qJ
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = qI
	XP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = XP
	XQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = XQ
	XR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = XR
	XS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = XS
	Fn9870(m, a+13744, a+384, a+368, a+352)
	b = m.M
	BT = m.ExcPending
	if BT != 0 {
		goto a
	}
g7:
	X0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = X0
	X1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = X1
g8:
	X8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = X8
	X9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = X9
	Fn10157(m, a+16096, a+288, 139696, 4893504)
	b = m.M
	BX = m.ExcPending
	if BX != 0 {
		goto a
	}
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = qQ
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = qQ
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = qP
	BY = Fn10129(m, a+272, 596568, 6)
	b = m.M
	if BY == 0 {
		goto f
	}
	Ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Ya
	Yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Yb
	Fn10157(m, a+16096, a+256, 594416, 4893576)
	b = m.M
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = qS
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = qS
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = qR
	Fn5533(m, a+16096, a, a+240)
	b = m.M
	B0 = m.ExcPending
	if B0 != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	if qT == 0 {
		goto f
	}
	if qT != 7 {
		goto g9
	}
	aaA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	if base.I32_trunc_sat_f64_u(aaA) == 0 {
		goto f
	}
g9:
	Yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Yc
	Yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Yd
	Fn8778(m, a+13120, a+224)
	b = m.M
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1254])))
	if 1 < uint64(qU+-1) {
		goto ha
	}
	ss = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1255])))
	st = float64(0)
	if base.F64_gt(ss, st)|base.F64_lt(ss, st) == 1 {
		goto a1
	}
cj:
	Yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Yq
	Yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Yr
	Fn10157(m, a+16096, a+64, 594416, 4893864)
	b = m.M
	B7 = m.ExcPending
	if B7 != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = q6
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q6
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q5
	Fn10157(m, a+16096, a+48, 183536, 4893936)
	b = m.M
	B8 = m.ExcPending
	if B8 != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = q8
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q8
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q7
	Fn10157(m, a+16096, a+32, 111736, 4894008)
	b = m.M
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ra
	Ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Ys
	Yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Yt
	*(*int64)(unsafe.Add(b, uint32(a))) = ra
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q9
	Fn8871(m, a+16096, a+16, a)
	b = m.M
	Ca = m.ExcPending
	if Ca != 0 {
		goto a
	}
	Yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Yu
	Yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Yv
	goto f
a2:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = b2
	XE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1256])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = XE
	XF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1257])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = XF
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b2
	Fn9881(m, a+16096, a+544, a+528)
	b = m.M
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	XG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = XG
	XH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = XH
	XI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = XI
	XJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = XJ
	XK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = XK
	XL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = XL
	Fn9901(m, a+16048, a+512, a+496, a+480)
	b = m.M
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	XM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1252]))) = XM
	XN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1253]))) = XN
	goto ci
hb:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = g
	if bF != 72 {
		goto hc
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ck
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ck
	}
	L = base.I32_trunc_sat_f64_u(g)
hd:
	if 2147483646 < uint32(L) {
		goto cl
	}
	if base.F64_ne(g, base.F64_convert_i32_u(L)) != 0 {
		goto cl
	}
	fK = *(*int32)(unsafe.Add(b, _consts[81]))
	cQ = fK + bE
	BE = *(*int32)(unsafe.Add(b, uint32(cQ)))
	if uint32(BE) <= uint32(L) {
		goto he
	}
	BF = *(*int32)(unsafe.Add(b, uint32(cQ)+8))
	if uint32(L) < uint32(BF) {
		goto hf
	}
he:
	qu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = qu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = qu
w:
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = qw
	WM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = WM
	if base.I32_wrap_i64(qw) != 0 {
		goto hg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1258]))) = base.F64_convert_i32_u(bE)
	qx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1259]))) = qx
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = qx
	WN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1258])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = WN
	Fn9424(m, a+16096, a+928, L)
	b = m.M
	BH = m.ExcPending
	if BH != 0 {
		goto a
	}
	WO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = WO
	WP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = WP
hg:
	WQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = WQ
	WR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = WR
a3:
	Xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = Xa
	Xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = Xb
	Xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Xc
	Xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Xd
	Fn8778(m, a+13072, a+912)
	b = m.M
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1260])))
	if 1 < uint64(qy+-1) {
		goto hh
	}
	sq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1261])))
	sr = float64(0)
	if base.F64_gt(sq, sr)|base.F64_lt(sq, sr) == 1 {
		goto cm
	}
cn:
	fM = 0
	cS = Fn10106(m, fM, 2)
	b = m.M
	Xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Xv
	Xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Xw
	Fn10109(m, cS, fM, a+768)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cS))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(cS)
	qE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = qE
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = qE
	Xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Xx
	Xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Xy
	Xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Xz
	XA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = XA
	XB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = XB
	Fn8759(m, a+16096, a+752, a+736, a+720)
	b = m.M
	BO = m.ExcPending
	if BO != 0 {
		goto a
	}
	XC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = XC
	XD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = XD
	goto f
cD:
	We = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = We
	Wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = Wf
	Fn9872(m, a+16096, a+1104)
	b = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	Wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Wg
	Wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Wh
	goto cE
bf:
	Wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Wo
	Wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Wp
	Fn10157(m, a+16096, a+1056, 139696, 4893072)
	b = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = qk
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = qk
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = qj
	Bu = Fn10129(m, a+1040, 596568, 6)
	b = m.M
	if Bu == 0 {
		goto hb
	}
	goto k
be:
	Wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Wk
	Wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = Wl
	Wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Wm
	Wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Wn
	Br = Fn10149(m, a+1088, a+1072)
	b = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	if uint32(Br) < 2 {
		goto k
	}
	goto bf
bg:
	Wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Wt
	Wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Wu
	Fn10157(m, a+16096, a+688, 139696, 4893216)
	b = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = qm
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = qm
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ql
	Bx = Fn10129(m, a+672, 102208, 10)
	b = m.M
	if Bx != 0 {
		cP = a + 13776
		goto hi
	}
	Wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Wv
	Ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Ww
	Fn10157(m, a+13888, a+656, 594416, 4893288)
	b = m.M
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	cP = a + 13888
hi:
	Wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Wx
	Wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Wy
	qn = *(*int64)(unsafe.Add(b, uint32(cP)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(cP)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = qo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = qo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = qn
	Wz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Wz
	WA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = WA
	Fn10157(m, a+16096, a+640, 158320, 4893360)
	b = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = qq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = qq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = qp
	BA = Fn10113(m, s8+8038, 0)
	b = m.M
	qr = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = qr
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(BA)
	WB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1256]))) = WB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1257]))) = qr
	WC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = WC
	WD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = WD
	WE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = WE
	WF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = WF
	qs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = qs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = qs
	Fn9886(m, a+16080, a+624, a+608)
	b = m.M
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	if 1 < uint64(qt+-1) {
		goto hj
	}
	so = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	sp = float64(0)
	if base.F64_gt(so, sp)|base.F64_lt(so, sp) != 1 {
		goto a2
	}
hk:
	WI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = WI
	WJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = WJ
	WK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = WK
	WL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = WL
	Fn9900(m, a+13152, a+576, a+560)
	b = m.M
	BD = m.ExcPending
	if BD != 0 {
		goto a
	}
	goto ci
hj:
	if qt == 0 {
		goto a2
	}
	WG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = WG
	WH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = WH
	BC = Fn10003(m, a+592)
	b = m.M
	if BC == 0 {
		goto a2
	}
	goto hk
hc:
	if bF&-129 != 67 {
		goto hl
	}
	WY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = WY
	WZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = WZ
	W0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = W0
	W1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = W1
	Fn9060(m, a+16096, a+992, a+976)
	b = m.M
	BJ = m.ExcPending
	if BJ != 0 {
		goto a
	}
	W2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = W2
	W3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = W3
	goto a3
ck:
	if base.F64_gt(g, float64(0)) != 0 {
		goto hm
	}
	fJ = 0
hn:
	L = fJ
	goto hd
hm:
	fJ = -1
	goto hn
cl:
	WS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = WS
	WT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = WT
	WU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = WU
	WV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = WV
	Fn9878(m, a+16096, a+960, a+944)
	b = m.M
	BI = m.ExcPending
	if BI != 0 {
		goto a
	}
	WW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = WW
	WX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = WX
	goto a3
hf:
	BG = *(*int32)(unsafe.Add(b, uint32(cQ)+4))
	au = *(*int64)(unsafe.Add(b, uint32(fK+BG+L<<3)))
	if au == 0 {
		qv = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = qv
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = qv
		goto w
	}
	if !(18444492273895866367 < uint64(au)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = au
		goto w
	}
	if au&4398046511104 != 0 {
		Fn9998(m, a+16096, au)
		b = m.M
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(au)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(au))
	goto w
hl:
	W4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = W4
	W5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W5
	W6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W6
	W7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W7
	Fn9878(m, a+16096, a+1024, a+1008)
	b = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	W8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = W8
	W9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = W9
	goto a3
cm:
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = qA
	qB = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1262]))) = qB
	qC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1263]))) = qC
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = qA
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = qz
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = qB
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = qC
	Fn9303(m, a+16096, a+880, a+864, 1512546099)
	b = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	Xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Xg
	Xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Xh
	Xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Xi
	Xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Xj
	fL = 0
	cR = Fn10106(m, fL, 2)
	b = m.M
	Xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Xk
	Xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Xl
	Fn10109(m, cR, fL, a+848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cR))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = base.F64_convert_i32_u(cR)
	qD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = qD
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = qD
	Xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Xm
	Xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Xn
	Xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Xo
	Xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Xp
	Xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = Xq
	Xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Xr
	Xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Xs
	Fn9876(m, a+16096, a+832, a+816, a+800, a+784)
	b = m.M
	BN = m.ExcPending
	if BN != 0 {
		goto a
	}
	Xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Xt
	Xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Xu
	goto f
hh:
	if qy == 0 {
		goto cn
	}
	Xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1260])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Xe
	Xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1261])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = Xf
	BL = Fn10003(m, a+896)
	b = m.M
	if BL == 0 {
		goto cn
	}
	goto cm
g5:
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = qM
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = qM
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = qL
	Fn10157(m, a+13568, a+464, 111680, 6275040)
	b = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = qO
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = qO
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = qN
	X2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = X2
	X3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = X3
	X4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = X4
	X5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = X5
	Fn9870(m, a+16096, a+448, a+432, a+416)
	b = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	X6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = X6
	X7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = X7
	goto g8
g6:
	bG = Fn10049(m, aU, 72)
	b = m.M
	bH = c + bG
	*(*int64)(unsafe.Add(b, uint32(bH)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bH)+4)) = bG + 16
	fN = 0
	*(*int32)(unsafe.Add(b, uint32(bH))) = fN
	XT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = XT
	XU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = XU
	Fn10109(m, bG, fN, a+336)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bH))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[1264]))) = base.F64_convert_i32_u(bG)
	qK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1265]))) = qK
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = qK
	XV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = XV
	XW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = XW
	XX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1264])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = XX
	Fn9301(m, a+16096, a+320, a+304)
	b = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	XY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = XY
	XZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = XZ
	goto g7
a1:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = qW
	qX = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1266]))) = qX
	qY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1267]))) = qY
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = qW
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = qV
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = qX
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = qY
	Fn9303(m, a+16096, a+192, a+176, -130334799)
	b = m.M
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	Yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Yg
	Yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Yh
	Yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Yi
	Yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Yj
	Fn10157(m, a+16096, a+160, 594416, 4893648)
	b = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = q0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = qZ
	Fn10157(m, a+16096, a+144, 183536, 4893720)
	b = m.M
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = q2
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q2
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = q1
	Fn10157(m, a+16096, a+128, 111736, 4893792)
	b = m.M
	B5 = m.ExcPending
	if B5 != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = q4
	Yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Yk
	Yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Yl
	Ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Ym
	Yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Yn
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q4
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q3
	Fn9870(m, a+16096, a+112, a+96, a+80)
	b = m.M
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	Yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Yo
	Yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Yp
	goto f
ha:
	if qU == 0 {
		goto cj
	}
	Ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1254])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Ye
	Yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1255])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Yf
	B1 = Fn10003(m, a+208)
	b = m.M
	if B1 == 0 {
		goto cj
	}
	goto a1
	goto a1
}
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bM, a, bN, bO, d, ac, s, w, bP, e, ad, bQ, bR, bS, bT, bU int32
	var bV, bW, ae, F, af, o, bX, ag, bY, bZ, b0, b1, b2, b3, G, ah int32
	var H, h, ai, b4, b5, aj, b6, I, b7, b8, b9, ak, ca, cb, cc, cd int32
	var J, t, ce, al, cf, cg, am, K, ch, ci, cj, an, ck, cl, cm, ao int32
	var cn, co, cp, ap, L, f, aq, cq, cr, ar, cs, N, ct, cu, cv, as int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, u, cR, cS, at, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var c, au, dv, dw, dx, dy, dz, av, dA, dB, dC, dD, dE, dF, dG, dH int64
	var aw, ax, dI, dJ, dK, ay, dL, dM, dN, dO, dP, dQ, dR, dS, dT, az int64
	var aA, dU, aB, dV, dW, aC, aD, i, dX, dY, dZ, d0, j, aE, aF, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, aG, O, d9, aH, ea, aI, eb, aJ, P int64
	var Q, aK, ec, ed, aL, aM, R, aN, ee, ef, eg, eh, ei, x, k, S int64
	var aO, ej, ek, aP, aQ, aR, el, em, en, eo, aS, aT, ep, aU, eq, er int64
	var es, T, et, aV, aW, eu, ev, ew, ex, U, aX, aY, aZ, ey, ez, eA int64
	var eB, l, eC, eD, eE, eF, n, a0, a1, eG, eH, eI, eJ, eK, eL, eM int64
	var a2, a3, a4, a5, eN, eO, eP, eQ, eR, eS, V, eT, p, a6, a7, a8 int64
	var eU, W, eV, eW, eX, eY, eZ, e0, a9, ba, bb, bc, y, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, bd, be, bf, bg, fd, fe, ff int64
	var fg, z, fh, fi, fj, fk, fl, bh, bi, fm, bj, fn, X, Y, bk, bl int64
	var fo, fp, fq, fr, q, Z, A, bm, bn, fs, aa, ft, fu, fv, fw, fx int64
	var fy, bo, bp, fz, fA, B, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bq, br int64
	var bs, bt, fZ, f0, f1, f2, bu, bv, f3, f4, f5, f6, C, f7, f8, f9 int64
	var ga, gb, r, bw, bx, gc, ab, gd, ge, gf, gg, gh, gi, by, bz, bA int64
	var bB, D, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var bC, bD, gy, gz, gA, gB, E, gC, gD, gE, gF, gG int64
	var gH, gI, bE, bF, gJ, gK, gL, gM, bG, bH, gN, bI, gO, gP, gQ, bJ float64
	var gR, gS, bK, bL, gT, v, gU, g, gV, gW float64
	_ = cT
	bM = m.G0
	a = bM - 4496
	m.G0 = a
	if 33030144 <= uint32(a+2448) {
		goto u
	}
	bN = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bN-(a+2448)) < 131073 {
		goto u
	}
	Fn8678(m, a+2448)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 37
	d = *(*int32)(unsafe.Add(b, _consts[81]))
	ac = d + l1
	au = int64(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[1268]))))
	gH = *(*float64)(unsafe.Add(b, uint32(ac)+uint32(_consts[1269])))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = au
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dv
	s = a + 2096
	w = a + 1712
	bP = m.G0
	e = bP - 48
	m.G0 = e
	ad = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if ad == 6 {
		goto E
	}
	if ad != 33 {
		goto F
	}
	dw = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = dx
	Fn8721(m, e+32, e+16)
	b = m.M
	dy = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = dz
	Fn8779(m, s, e)
	b = m.M
v:
	m.G0 = e + 48
	av = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if 1 < uint64(av+-1) {
		goto G
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	bQ = *(*int32)(unsafe.Add(b, _consts[81]))
	gI = *(*float64)(unsafe.Add(b, uint32(w)))
	bR = *(*int32)(unsafe.Add(b, uint32(bQ+base.I32_trunc_sat_f64_u(gI))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(bR)+uint32(_consts[1270]))))
	*(*float64)(unsafe.Add(b, uint32(s))) = base.F64_convert_i32_u(int32(uint32(bS)>>4) & 1)
	goto v
F:
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(s))) = 0
	goto v
w:
	Fn9120(m, a+2384, 4)
	b = m.M
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dD
	Fn10157(m, a+2368, a+1680, 376, 5148168)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dH
	Fn9306(m, a+2080, a+1664, a+1648)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = -2251799813685248
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ax
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ax
	Fn9895(m, a+2080, a+1632, a+1616, a+1600, 0, a+2072)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	ae = 0
	F = 2
	af = Fn10106(m, ae, F)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+af))) = ae
	Fn9120(m, a+2352, F)
	b = m.M
	gK = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	o = d + base.I32_trunc_sat_f64_u(gK)
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(dK)
	bX = 72
	*(*uint8)(unsafe.Add(b, uint32(o)+17)) = uint8(bX)
	*(*float64)(unsafe.Add(b, uint32(o)+32)) = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = gJ
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(F)
	ag = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[1271])))
	if ag != 0 {
		goto H
	}
	bY = Fn10115(m, 677792)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2056)) = base.F64_convert_i32_u(bY)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ay
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dN
	Fn9394(m, a+2080, a+1584, 2434128, a+1568)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
I:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dR
	Fn10157(m, a+2416, a+1552, 127048, 5148240)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dT
	Fn10157(m, a+2400, a+1536, 622128, 5148312)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aA
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dU
	aB = aA & 4294967295
	if aB == 72 {
		goto J
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dW
	Fn9115(m, a+2080, a+1520)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aC
	Fn10116(m, a+1504)
	b = m.M
J:
	b3 = 0
	G = *(*int32)(unsafe.Add(b, _consts[144]))
	gL = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	ah = base.I32_trunc_sat_f64_u(gL)
	H = d + ah
	h = b3
y:
	if aB != 72 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(b, uint32(H)))
	if ai <= h {
		goto c
	}
	if uint32(ai) <= uint32(h) {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(b4) <= uint32(h) {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(H)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+b5+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i
e:
	O = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = O
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d9
	if base.I32_wrap_i64(O) != 0 {
		aJ = O
		goto M
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2040)) = base.F64_convert_i32_u(ah)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aH
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ea
	Fn9424(m, a+2080, a+1424, h)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aI
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eb
	aJ = aI
M:
	P = aJ
	J = h + 1
N:
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = bI
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = P
	t = base.I32_wrap_i64(P)
	if uint32(t+-80) < 12 {
		S = Q
		goto z
	}
	aK = 0
	if t == 72 {
		x = aK
		goto f
	}
	if t == 195 {
		x = aK
		goto f
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ed
	Fn9115(m, a+2080, a+1408)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aL
	Fn10116(m, a+1392)
	b = m.M
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	al = base.I32_trunc_sat_f64_u(gO)
	R = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	aN = R & 4294967295
	if aN != 0 {
		goto O
	}
	if al == 0 {
		x = R
		goto f
	}
O:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ef
	Fn8912(m, a+2080, a+1360)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eh
	Fn9207(m, a+2080, a+1344)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	ao = base.B2i32(aN == 0) | base.B2i32(al != 0)
	aV = ei
	bJ = gP
	aW = R
P:
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aV
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = bJ
	if aW != 0 {
		goto Q
	}
	if ao == 0 {
		goto R
	}
Q:
	Fn10117(m)
	b = m.M
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ev
	Fn9116(m, a+2080, a+1264)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
R:
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ex
	Fn10157(m, a+2080, a+1248, 622176, 5148384)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = U
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aX
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aX
	aZ = U & 4294967295
	if aZ == 72 {
		goto S
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ez
	Fn9115(m, a+2272, a+1232)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eB
	Fn10116(m, a+1216)
	b = m.M
S:
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	ap = base.I32_trunc_sat_f64_u(gR)
	L = d + ap
	f = 0
A:
	if aZ != 72 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(b, uint32(L)))
	if aq <= f {
		goto g
	}
	if uint32(aq) <= uint32(f) {
		goto h
	}
	cq = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(cq) <= uint32(f) {
		goto h
	}
	cr = *(*int32)(unsafe.Add(b, uint32(L)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cr+f<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = l
i:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bi
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fm
	if base.I32_wrap_i64(bi) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1960)) = base.F64_convert_i32_u(ap)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bj
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fn
	Fn9424(m, a+2240, a+768, f)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
V:
	u = f + 1
j:
	X = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = X
	Fn10157(m, a+2080, a+752, 111736, 5150400)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bk
	fo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	fp = *(*int64)(unsafe.Add(b, uint32(l3)))
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fo
	Fn650(m, a+2080, a+736, a+720, a+704)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = q
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	A = Z + -1
	at = base.I32_wrap_i64(A)
	g = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	cT = base.B2i32(3 < uint64(A))
	if 3 < uint64(A) {
		goto k
	}
	switch at {
	default:
	case 1, 2:
		goto k
	case 3:
		goto W
	}
	bm = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bm) {
		goto X
	}
	bn = bm
Y:
	aa = bn
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aa
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fy
	Fn9927(m, a+2080, 2, G+7351, a+688, l1, a+672, a+656, 1, a+1888)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bo
	Fn9115(m, a+2208, a+640)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fA
	Fn10116(m, a+624)
	b = m.M
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = B
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fC
	cW = Fn9956(m, a+608, a+592, 0)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto Z
	}
aa:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fE
	Fn9957(m, a+2192, a+576)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fG
	cZ = Fn9958(m, a+560)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto ab
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fI
	Fn9477(m, a+2080, a+544)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fK
ab:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fM
	Fn10157(m, a+2176, a+528, 3152, 5150472)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fO
	Fn10157(m, a+2160, a+512, 139696, 5150544)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fQ
	c4 = Fn10129(m, a+496, 98552, 18)
	b = m.M
	if c4 != 0 {
		goto ac
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fS
	Fn10157(m, a+2144, a+480, 3152, 5150616)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fU
	Fn10157(m, a+2128, a+464, 139696, 5150688)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fW
	c7 = Fn10129(m, a+448, 98512, 12)
	b = m.M
	if c7 == 0 {
		goto ad
	}
ac:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fY
	Fn10157(m, a+2080, a+432, 183536, 5150760)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bq
	Fn10157(m, a+2080, a+416, 97528, 5150832)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bs
	Fn10157(m, a+2112, a+400, 139696, 5150904)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f0
	db = Fn10129(m, a+384, 595928, 9)
	b = m.M
	if db != 0 {
		goto ae
	}
ad:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f2
	Fn10157(m, a+2080, a+368, 111736, 5151192)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bu
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f6
	Fn986(m, a+2080, l1, a+352, a+336, a+320)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
ae:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = C
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	de = Fn9956(m, a+304, a+288, 0)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto aa
	}
Z:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if f9 != 0 {
		goto af
	}
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	if base.I32_trunc_sat_f64_u(gV) == 0 {
		goto ag
	}
af:
	Fn10117(m)
	b = m.M
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gb
	Fn9116(m, a+2080, a+272)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
ag:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = r
	if 3 < uint64(A) {
		goto l
	}
	switch at {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ah
	}
	bw = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bw) {
		goto ai
	}
	bx = bw
aj:
	ab = bx
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ab
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gi
	Fn9927(m, a+2080, 2, G+7349, a+256, l1, a+240, a+224, 1, a+1816)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = by
	Fn9115(m, a+2080, a+208)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bA
	Fn10116(m, a+192)
	b = m.M
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gk
	dj = Fn9956(m, a+176, a+160, 0)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto ak
	}
al:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gm
	Fn9957(m, a+2080, a+144)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gr
	dm = Fn9958(m, a+128)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		goto am
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gt
	Fn9477(m, a+2080, a+112)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gv
am:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gx
	Fn10157(m, a+2080, a+96, 111736, 5151264)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bC
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gB
	Fn986(m, a+2080, l1, a+80, a+64, a+48)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gD
	dr = Fn9956(m, a+32, a+16, 0)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto al
	}
ak:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if gE != 0 {
		goto an
	}
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	if base.I32_trunc_sat_f64_u(gW) == 0 {
		f = u
		goto A
	}
an:
	Fn10117(m)
	b = m.M
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gG
	Fn9116(m, a+2080, a)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	f = u
	goto A
G:
	if av == 0 {
		goto x
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dB
	bT = Fn10003(m, a+1696)
	b = m.M
	if bT == 0 {
		goto x
	}
	goto w
H:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(ag)
	goto I
d:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aG
	goto e
c:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if d4 != 0 {
		goto ao
	}
	gN = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(gN) == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	b = m.M
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d6
	Fn9116(m, a+2080, a+1456)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ap:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d8
	Fn10157(m, l0, a+1440, 677760, 2434272)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.G0 = a + 4496
	return
K:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dY
	Fn9207(m, a+2080, a+1488)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d0
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	I = d + base.I32_trunc_sat_f64_u(gM)
	b7 = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(b7) < 3 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(b8) <= 2 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(I)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+b9)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = j
n:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	if 1 < uint64(aF+-1) {
		goto ar
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2024))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto o
	}
	goto c
L:
	if i&4398046511104 != 0 {
		aj = a + 2080
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
m:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aE
	goto n
aq:
	if j&4398046511104 != 0 {
		ak = a + 2024
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2024)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
o:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	P = d3
	J = h
	goto N
ar:
	if aF == 0 {
		goto o
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d2
	ca = Fn10003(m, a+1472)
	b = m.M
	if ca != 0 {
		goto c
	}
	goto o
p:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	ao = 0
	aV = et
	bJ = gQ
	aW = T
	goto P
b:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aT
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ep
	if base.I32_wrap_i64(aT) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2008)) = base.F64_convert_i32_u(am)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aU
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eq
	Fn9424(m, a+2288, a+1376, 1)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
as:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = es
	T = x
	goto p
q:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aS
	goto b
z:
	if t&-129 != 67 {
		goto at
	}
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aO
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ek
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aO
	Fn9060(m, a+2304, a+1296, a+1280)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	T = S
	goto p
f:
	if t != 72 {
		S = x
		goto z
	}
	am = base.I32_trunc_sat_f64_u(bI)
	K = d + am
	ch = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(ch) < 2 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(ci) <= 1 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(b, uint32(K)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cj)+8))
	if k == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2080)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		an = a + 2080
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
at:
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aR
	el = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aR
	Fn9878(m, a+2080, a+1328, a+1312)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eo
	T = S
	goto p
h:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bh
	goto i
g:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if eI != 0 {
		goto au
	}
	gT = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		goto av
	}
au:
	Fn10117(m)
	b = m.M
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eK
	Fn9116(m, a+2080, a+1168)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
av:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eM
	Fn10157(m, a+2080, a+1152, 622144, 5151336)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = a2
	Fn10157(m, a+2080, a+1136, 111736, 5151408)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a4
	eN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	eO = *(*int64)(unsafe.Add(b, uint32(l3)))
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eN
	Fn650(m, a+2080, a+1120, a+1104, a+1088)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eS
	Fn10157(m, a+2080, a+1072, 622144, 5151480)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = V
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eT
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = p
	v = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	a6 = V + -1
	if 3 < uint64(a6) {
		goto r
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aw
	}
	a7 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(a7) {
		goto ax
	}
	a8 = a7
ay:
	W = a8
D:
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = W
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e0
	Fn9927(m, a+2080, 2, G+7374, a+1056, l1, a+1040, a+1024, 1, a+1744)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a9
	Fn9115(m, a+2080, a+1008)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bb
	Fn10116(m, a+992)
	b = m.M
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e2
	cE = Fn9956(m, a+976, a+960, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto az
	}
aA:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e4
	Fn9957(m, a+2256, a+944)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e6
	cH = Fn9958(m, a+928)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto aB
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = e8
	Fn9477(m, a+2080, a+912)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fa
aB:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fc
	Fn10157(m, a+2080, a+896, 622144, 5151552)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bd
	Fn10157(m, a+2080, a+880, 111736, 5151624)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bf
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fg
	Fn986(m, a+2080, l1, a+864, a+848, a+832)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = z
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fi
	cN = Fn9956(m, a+816, a+800, 0)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto aA
	}
az:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if fj != 0 {
		goto aC
	}
	gU = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	if base.I32_trunc_sat_f64_u(gU) == 0 {
		h = J
		goto y
	}
aC:
	Fn10117(m)
	b = m.M
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fl
	Fn9116(m, a+2080, a+784)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	h = J
	goto y
T:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eD
	Fn9207(m, a+2080, a+1200)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eF
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	N = d + base.I32_trunc_sat_f64_u(gS)
	ct = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(ct) < 3 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(cu) <= 2 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(b, uint32(N)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cv)+16))
	if n == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(n) {
		goto aD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = n
t:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	if 1 < uint64(a1+-1) {
		goto aE
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+1944))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		u = f
		goto j
	}
	goto g
U:
	if l&4398046511104 != 0 {
		ar = a + 2080
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
s:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a0
	goto t
aD:
	if n&4398046511104 != 0 {
		as = a + 1944
		*(*int64)(unsafe.Add(b, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1944)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto t
aE:
	if a1 == 0 {
		u = f
		goto j
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eH
	cw = Fn10003(m, a+1184)
	b = m.M
	if cw == 0 {
		u = f
		goto j
	}
	goto g
r:
	W = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto D
aw:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
aF:
	eU = Fn9997(m, v)
	b = m.M
	W = eU
	goto D
ax:
	a8 = 9221120237041090560
	goto ay
k:
	aa = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto B
W:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aG:
	fs = Fn9997(m, g)
	b = m.M
	aa = fs
	goto B
X:
	bn = 9221120237041090560
	goto Y
l:
	ab = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto C
ah:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
aH:
	gc = Fn9997(m, g)
	b = m.M
	ab = gc
	goto C
ai:
	bx = 9221120237041090560
	goto aj
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var c int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn10067(m, b, c)
	a = m.M
	return
}
