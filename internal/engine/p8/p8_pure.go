package p8

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p7"
	"unsafe"
)

func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var qm, b, qn, qo, qp, qq, qr, qs, U, qt, bP, qu, qv, d, dS, bQ int32
	var qw, qx, qy, dT, qz, qA, qB, bR, qC, T, dU, qD, dV, bS, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, dW, dX, bT, bf, qM, qN, qO, qP, bg, qQ int32
	var qR, bh, dY, dZ, d0, qS, qT, qU, d1, qV, bU, d2, d3, qW, d4, qX int32
	var bV, d5, d6, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra int32
	var rb, rc, rd, re, rf, d7, d8, bW, bi, rg, rh, ri, rj, bj, rk, rl int32
	var bk, d9, ea, eb, rm, rn, ro, rp, bX, rq, rr, e, ec, bY, rs, rt int32
	var ru, ed, rv, rw, rx, ry, rz, rA, rB, rC, ee, rD, rE, f, ef, bZ int32
	var rF, rG, rH, eg, rI, rJ, rK, rL, rM, rN, eh, rO, rP, g, ei, b0 int32
	var rQ, rR, rS, ej, rT, rU, ek, rV, rW, h, el, b1, rX, rY, rZ, em int32
	var r0, r1, r2, en, r3, r4, i, eo, b2, r5, r6, r7, ep, r8, eq, r9 int32
	var er, sa, sb, j, es, b3, sc, sd, se, et, sf, eu, sg, sh, si, ev int32
	var sj, sk, k, ew, b4, sl, sm, sn, ex, so, sp, sq, sr, ey, ss, st int32
	var l, ez, b5, su, sv, sw, eA, sx, sy, sz, sA, eB, eC, eD, sB, eE int32
	var sC, sD, sE, sF, b6, sG, sH, sI, sJ, sK, eF, sL, sM, n, eG, b7 int32
	var sN, sO, sP, eH, sQ, sR, sS, sT, eI, eJ, eK, sU, bl, sV, sW, sX int32
	var sY, sZ, s0, s1, eL, V, b8, s2, s3, o, eM, b9, s4, s5, s6, eN int32
	var s7, s8, s9, ta, bm, tb, tc, p, eO, ca, td, te, tf, eP, tg, th int32
	var eQ, ti, tj, q, eR, cb, tk, tl, tm, eS, tn, to, eT, eU, tp, ba int32
	var tq, tr, eV, ts, tt, r, eW, cc, tu, tv, tw, eX, tx, eY, ty, eZ int32
	var tz, tA, s, e0, cd, tB, tC, tD, e1, tE, e2, tF, tG, e3, e4, tH int32
	var bn, tI, tJ, tK, tL, tM, tN, tO, ce, tP, tQ, e5, e6, tR, cf, tS int32
	var tT, tU, t, e7, cg, tV, tW, tX, e8, tY, tZ, t0, ch, t1, t2, t3 int32
	var t4, t5, e9, t6, t7, u, fa, ci, t8, t9, ua, fb, ub, fc, uc, fd int32
	var ud, ue, v, fe, cj, uf, ug, uh, ff, ui, fg, uj, uk, fh, ul, um int32
	var w, fi, ck, un, uo, up, fj, uq, ur, us, ut, fk, uu, uv, x, fl int32
	var cl, uw, ux, uy, fm, uz, uA, uB, uC, fn, uD, uE, y, fo, cm, uF int32
	var uG, uH, fp, uI, uJ, uK, uL, fq, fr, fs, uM, uN, uO, uP, uQ, uR int32
	var uS, uT, uU, uV, ft, W, cn, uW, uX, z, fu, co, uY, uZ, u0, fv int32
	var u1, u2, u3, u4, bo, u5, u6, A, fw, cp, u7, u8, u9, fx, va, vb int32
	var fy, vc, vd, B, fz, cq, ve, vf, vg, fA, vh, vi, vj, fB, vk, vl int32
	var C, fC, cr, vm, vn, vo, fD, vp, fE, vq, fF, vr, vs, D, fG, cs int32
	var vt, vu, vv, fH, vw, fI, vx, fJ, fK, vy, bp, fL, fM, vz, bq, vA int32
	var vB, vC, vD, vE, vF, vG, ct, vH, vI, fN, fO, vJ, fP, fQ, vK, cu int32
	var vL, vM, vN, Z, fR, fS, vO, br, vP, vQ, vR, vS, vT, E, fT, cv int32
	var vU, vV, vW, fU, vX, vY, vZ, cw, v0, v1, v2, v3, v4, v5, v6, v7 int32
	var v8, v9, fV, wa, wb, F, fW, cx, wc, wd, we, fX, wf, fY, wg, fZ int32
	var wh, wi, G, f0, cy, wj, wk, wl, f1, wm, f2, wn, wo, f3, wp, wq int32
	var H, f4, cz, wr, ws, wt, f5, wu, wv, ww, wx, f6, wy, wz, I, f7 int32
	var cA, wA, wB, wC, f8, wD, wE, wF, wG, f9, wH, wI, J, ga, cB, wJ int32
	var wK, wL, gb, wM, wN, wO, wP, gc, gd, ge, wQ, wR, gf, wS, wT, K int32
	var gg, cC, wU, wV, wW, gh, wX, gi, wY, wZ, w0, gj, gk, gl, w1, w2 int32
	var w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, gm, xp, xq, L, gn, cD, xr, xs, xt, gp int32
	var xu, gq, xv, gr, gs, xw, bs, xx, xy, aa, gt, gu, xz, bt, xA, xB int32
	var xC, xD, gv, gw, gx, xE, xF, gy, xG, xH, N, gz, cE, xI, xJ, xK int32
	var gA, xL, gB, xM, gC, gD, xN, bu, xO, xP, ab, gE, gF, xQ, bv, xR int32
	var xS, xT, xU, gG, gH, gI, xV, xW, xX, xY, xZ, bw, x0, x1, x2, x3 int32
	var x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, gJ, ye, yf, O, gK, cF int32
	var yg, yh, yi, gL, yj, gM, yk, yl, ac, gN, gO, ym, bb, yn, yo, ad int32
	var gP, gQ, yp, bx, yq, yr, ys, yt, gR, gS, gT, yu, yv, gU, yw, yx int32
	var P, gV, cG, yy, yz, yA, gW, yB, gX, yC, yD, ae, gY, gZ, yE, bc int32
	var yF, yG, af, g0, g1, yH, by, yI, yJ, yK, yL, g2, g3, g4, yM, yN int32
	var yO, yP, g5, yQ, yR, Q, g6, cH, yS, yT, yU, g7, yV, yW, yX, yY int32
	var g8, g9, ha, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, za, zb int32
	var zc, zd, ze, zf, zg, hb, zh, zi, R, hc, cI, zj, zk, zl, hd, zm int32
	var zn, zo, zp, he, hf, hg, zq, zr, zs, zt, zu, zv, hh, hi, hj, hk int32
	var bz, zw, cJ, zx, zy, cK, zz, zA, S, hl, cL, zB, zC, zD, hm, hn int32
	var zE, zF, zG, zH, zI, zJ, zK, ho, hp, hq, hr, zL, zM, hs, zN, bA int32
	var zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3 int32
	var z4 int32
	var c, z5, z6, z7, z8, z9, Aa, Ab, bB, ht, Ac, Ad, hu, ag, hv, hw int64
	var Ae, Af, Ag, Ah, Ai, Aj, hx, cM, Ak, Al, Am, hy, bC, An, Ao, Ap int64
	var Aq, Ar, As, At, Au, Av, hz, ah, hA, hB, hC, hD, Aw, Ax, Ay, Az int64
	var AA, AB, AC, AD, hE, hF, hG, hH, hI, cN, hJ, hK, hL, hM, hN, cO int64
	var hO, hP, AE, AF, hQ, hR, AG, AH, hS, AI, AJ, AK, hT, AL, AM, AN int64
	var AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3 int64
	var A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, cP, hU, Bh int64
	var Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx int64
	var By, Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, hV, bD, BL int64
	var BM, BN, BO, hW, ai, hX, hY, BP, BQ, BR, BS, BT, hZ, bE, BU, BV int64
	var BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb int64
	var Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, cQ, h0, Ck, Cl, h1, aj, h2, h3 int64
	var Cm, Cn, Co, Cp, Cq, Cr, h4, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA int64
	var CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, h5, CM, CN, CO, h6 int64
	var ak, h7, h8, CP, CQ, CR, CS, CT, h9, CU, CV, CW, ia, CX, CY, CZ int64
	var ib, al, ic, id, C0, C1, C2, C3, C4, ie, C5, cR, C6, C7, C8, C9 int64
	var Da, ig, Db, Dc, Dd, ih, am, ii, ij, De, Df, Dg, Dh, Di, Dj, ik int64
	var Dk, Dl, Dm, Dn, il, an, im, in, Do, Dp, Dq, Dr, Ds, io, Dt, Du int64
	var Dv, cS, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, ip, ao, iq int64
	var ir, DH, DI, DJ, DK, DL, DM, is, DN, DO, DP, DQ, DR, DS, DT, DU int64
	var it, DV, DW, DX, iu, ap, iv, iw, DY, DZ, D0, D1, D2, D3, ix, D4 int64
	var D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, iy, iz, Ee, Ef, Eg, Eh, iA int64
	var Ei, Ej, Ek, El, Em, iB, iC, En, Eo, Ep, Eq, Er, Es, Et, Eu, Ev int64
	var Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, iD, EF, EG, EH, EI, EJ, EK int64
	var EL, EM, EN, EO, EP, EQ, iE, ER, ES, ET, iF, aq, iG, iH, EU, EV int64
	var EW, EX, EY, EZ, iI, iJ, iK, E0, E1, E2, E3, E4, iL, E5, E6, E7 int64
	var E8, E9, cT, Fa, Fb, iM, iN, Fc, Fd, cU, cV, Fe, Ff, Fg, Fh, Fi int64
	var Fj, Fk, Fl, Fm, Fn, iO, iP, Fo, Fp, iQ, bF, Fq, Fr, Fs, iR, ar int64
	var iS, iT, Ft, Fu, Fv, Fw, Fx, Fy, iU, cW, Fz, FA, FB, iV, bG, FC int64
	var FD, FE, FF, FG, cX, iW, FH, FI, iX, as, iY, iZ, FJ, FK, FL, FM int64
	var FN, i0, FO, FP, FQ, i1, FR, FS, FT, i2, at, i3, i4, FU, FV, FW int64
	var FX, FY, i5, FZ, F0, F1, F2, F3, cY, F4, i6, F5, F6, F7, F8, F9 int64
	var cZ, Ga, Gb, Gc, Gd, i7, Ge, Gf, Gg, i8, au, i9, ja, Gh, Gi, Gj int64
	var Gk, Gl, Gm, jb, Gn, Go, jc, Gp, Gq, Gr, jd, av, je, jf, Gs, Gt int64
	var Gu, Gv, Gw, jg, Gx, Gy, Gz, c0, GA, GB, GC, c1, GD, GE, GF, jh int64
	var ji, GG, GH, GI, GJ, c2, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT int64
	var GU, GV, GW, jj, jk, GX, GY, GZ, G1, G2, G3, G4, G5, G6, G7, G8 int64
	var G9, Ha, Hb, Hc, Hd, jl, He, Hf, jm, jn, jo, jp, Hg, Hh, Hi, Hj int64
	var Hk, Hl, Hm, Hn, jq, aw, jr, js, Ho, Hp, Hq, Hr, Hs, Ht, jt, Hu int64
	var Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, c3, c4, HE, HF, HG, HH, HI int64
	var HJ, HK, HL, HM, HN, HO, HP, HQ, HR, HS, HT, c5, HU, HV, HW, c6 int64
	var HX, HY, HZ, H0, H1, ju, H2, H3, H4, jv, ax, jw, jx, H5, H6, H7 int64
	var H8, H9, Ia, jy, Ib, Ic, Id, Ie, jz, ay, jA, jB, If, Ig, Ih, Ii int64
	var Ij, jC, Ik, Il, Im, c7, In, Io, Ip, Iq, Ir, jD, Is, It, Iu, jE int64
	var az, jF, jG, Iv, Iw, Ix, Iy, Iz, IA, jH, IB, IC, jI, jJ, ID, IE int64
	var IF, IG, IH, II, jK, IJ, IK, IL, jL, aA, jM, jN, IM, IN, IO, IP int64
	var IQ, IR, jO, IS, IT, jP, jQ, IU, IV, IW, IX, IY, IZ, I0, I1, jR int64
	var I2, I3, I4, jS, aB, jT, jU, I5, I6, I7, I8, I9, Ja, jV, jW, jX int64
	var Jb, Jc, jY, Jd, Je, Jf, jZ, Jg, Jh, Ji, j0, j1, Jj, Jk, j2, j3 int64
	var Jl, Jm, Jn, Jo, Jp, Jq, c8, c9, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy int64
	var Jz, JA, j4, j5, JB, JC, j6, j7, JD, JE, bH, j8, JF, JG, JH, j9 int64
	var aC, ka, kb, JI, JJ, JK, JL, JM, JN, kc, da, JO, JP, JQ, kd, bI int64
	var JR, JS, JT, JU, JV, JW, JX, db, ke, JY, JZ, kf, aD, kg, kh, J0 int64
	var J1, J2, J3, J4, ki, J5, J6, J7, kj, J8, J9, Ka, kk, aE, kl, km int64
	var Kb, Kc, Kd, Ke, Kf, kn, Kg, bJ, ko, Kh, Ki, Kj, Kk, kp, Kl, Km int64
	var Kn, kq, aF, kr, ks, Ko, Kp, Kq, Kr, Ks, Kt, kt, Ku, Kv, ku, Kw int64
	var Kx, Ky, kv, aG, kw, kx, Kz, KA, KB, KC, KD, ky, KE, KF, KG, dc int64
	var KH, KI, KJ, kz, kA, KK, KL, KM, KN, kB, kC, KO, KP, KQ, KR, dd int64
	var KS, KT, KU, KV, KW, KX, KY, KZ, K0, K1, K2, K3, K4, kD, kE, K5 int64
	var K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, kF int64
	var Ll, Lm, kG, kH, kI, kJ, Ln, Lo, Lp, Lq, kK, kL, Lr, Ls, Lt, Lu int64
	var Lv, Lw, Lx, Ly, kM, kN, kO, kP, kQ, Lz, LA, LB, LC, LD, LE, LF int64
	var kR, kS, kT, LG, LH, LI, LJ, kU, aH, kV, kW, LK, LL, LM, LN, LO int64
	var LP, kX, LQ, LR, LS, LT, LU, LV, LW, LX, LY, LZ, de, df, L0, L2 int64
	var L3, L5, L6, L7, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, dg, Mk int64
	var Ml, Mm, Mn, Mo, Mp, kY, dh, Mq, Mr, Ms, Mt, Mu, kZ, k0, Mv, Mw int64
	var di, Mx, My, Mz, dj, MA, MB, MC, MD, ME, k1, MF, MG, MH, k2, aI int64
	var k3, k4, MI, MJ, MK, ML, MM, MN, k5, MO, MP, k6, MQ, MR, MS, k7 int64
	var aJ, k8, k9, MT, MU, MV, MW, MX, la, MY, MZ, M0, dk, M1, M2, M3 int64
	var M4, M5, lb, M6, M7, M8, lc, aK, ld, le, M9, Na, Nb, Nc, Nd, Ne int64
	var lf, lg, lh, dl, dm, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np int64
	var Nq, li, Nr, Ns, Nt, lj, aL, lk, ll, Nu, Nv, Nw, Nx, Ny, Nz, lm int64
	var ln, lo, dn, do, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL int64
	var NM, NN, lp, NO, NP, NQ, lq, aM, lr, ls, NR, NS, NT, NU, NV, NW int64
	var lt, lu, lv, NX, NY, lw, NZ, N0, N1, lx, N2, N3, N4, ly, lz, N5 int64
	var N6, lA, N7, N8, N9, lB, aN, lC, lD, Oa, Ob, Oc, Od, Oe, Of, lE int64
	var lF, lG, Og, Oh, lH, Oi, Oj, Ok, lI, Ol, Om, On, Oo, Op, Oq, Or int64
	var Os, Ot, Ou, Ov, Ow, Ox, lJ, Oy, Oz, OA, lK, aO, lL, lM, OB, OC int64
	var OD, OE, OF, lN, OG, OH, OI, OJ, OK, dp, OL, lO, OM, ON, OO, OP int64
	var OQ, OR, OS, OT, lP, lQ, OU, OV, lR, OW, OX, OY, OZ, O0, O1, O2 int64
	var dq, O3, O4, O5, lS, lT, O6, O7, lU, O8, O9, Pa, lV, Pb, Pc, Pd int64
	var lW, lX, Pe, Pf, lY, Pg, Ph, Pi, lZ, aP, l7, l8, Pj, Pk, Pl, Pm int64
	var Pn, l9, Po, Pp, Pq, Pr, Ps, dr, Pt, ma, Pu, Pv, Pw, Px, Py, Pz int64
	var PA, PB, PC, PD, PE, PF, mb, PG, PH, PI, PJ, PK, PL, PM, ds, PN int64
	var PO, PP, mc, md, PQ, PR, me, PS, PT, PU, mf, PV, PW, PX, mg, mh int64
	var PY, PZ, P0, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd int64
	var Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt int64
	var mi, mj, Qu, Qv, mk, Qw, Qx, Qy, ml, aQ, mm, mn, Qz, QA, QB, QC int64
	var QD, mo, QE, QF, QG, QH, QI, mp, mq, QJ, QK, mr, QL, QM, QN, QO int64
	var QP, QQ, QR, QS, QT, ms, mt, QU, QV, mu, QW, QX, QY, QZ, Q0, Q1 int64
	var Q2, dt, Q3, Q4, Q5, mv, mw, Q6, Q7, mx, Q8, Q9, Ra, my, Rb, Rc int64
	var Rd, mz, mA, Re, Rf, mB, Rg, Rh, Ri, mC, aR, mD, mE, Rj, Rk, Rl int64
	var Rm, Rn, mF, Ro, Rp, Rq, Rr, Rs, mG, mH, Rt, Ru, mI, Rv, Rw, Rx int64
	var Ry, Rz, RA, RB, RC, RD, mJ, mK, RE, RF, mL, RG, RH, RI, RJ, RK int64
	var RL, RM, du, RN, RO, RP, mM, mN, RQ, RR, mO, RS, RT, RU, mP, RV int64
	var RW, RX, mQ, mR, mS, mT, RY, RZ, mU, R0, R1, R2, mV, aS, mW, mX int64
	var R3, R4, R5, R6, R7, R8, mY, mZ, m0, R9, Sa, m1, Sb, Sc, Sd, m2 int64
	var Se, Sf, Sg, m3, m4, Sh, Si, Sj, Sk, Sl, Sm, Sn, So, Sp, Sq, Sr int64
	var Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH int64
	var SI, SJ, SK, SL, SM, m5, m6, SN, SO, m7, SP, SQ, SR, m8, aT, m9 int64
	var na, SS, ST, SU, SV, SW, SX, nb, nc, nd, SY, SZ, ne, S0, S1, S2 int64
	var nf, S3, S4, S5, ng, nh, ni, nj, S6, S7, S8, S9, Ta, Tb, Tc, Td int64
	var Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, Tm, nk, Tn, To, Tp, Tq, nl, nm int64
	var Tr, Ts, nn, Tt, Tu, Tv, no, aU, np, nq, Tw, Tx, Ty, Tz, TA, TB int64
	var TC, TD, TE, TF, TG, TH, TI, TJ, TK, nr, ns, TL, TM, TN, TO, nt int64
	var nu, TP, TQ, nv, TR, TS, TT, nw, TU, TV, TW, TX, TY, nx, ny, TZ int64
	var T0, T1, nz, nA, aV, nB, T2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub int64
	var Uc, Ud, Ue, Uf, Ug, Uh, nC, aW, nD, Ui, Uj, Uk, Ul, Um, Un, Uo int64
	var Up, Uq, Ur, Us, Ut, Uu, nE, nF, Uv, Uw, Ux, Uy, Uz, UA, UB, UC int64
	var UD, UE, UF, UG, UH, UI, UJ, UK, UL, UM, UN, UO, UP, UQ, nG, nH int64
	var UR, US int64
	var UT, aX, UU, UV, UW, nI, UX, UY, nJ, nK, UZ, U0, U1, nL, nM, X float64
	var Y, U2, U3, U4, U5, U6, dv, U7, U8, U9, Va, Vb, nN, nO, Vc, Vd float64
	var Ve, nP, bK, nQ, Vf, Vg, nR, nS, nT, nU, Vh, Vi, Vj, Vk, Vl, nV float64
	var nW, Vm, Vn, nX, nY, Vo, Vp, Vq, nZ, n0, Vr, bL, bM, n1, n2, Vs float64
	var dw, n3, n4, Vt, Vu, n5, n6, Vv, aY, n7, dx, n8, Vw, bd, Vx, Vy float64
	var Vz, n9, VA, VB, oa, ob, VC, VD, VE, oc, bN, od, VF, VG, oe, of float64
	var og, oh, oi, oj, VH, VI, VJ, VK, VL, ok, ol, om, on, oo, op, oq float64
	var or, VM, dy, os, ot, ou, ov, dz, ow, VN, VO, ox, oy, VP, VQ, oz float64
	var oA, oB, oC, oD, oE, VR, VS, VT, VU, VV, oF, oG, VW, VX, oH, oI float64
	var VY, VZ, V0, oJ, oK, V1, V2, V3, oL, oM, V4, aZ, oN, dA, oO, be float64
	var V5, V6, V7, oP, V8, V9, oQ, oR, Wa, Wb, Wc, oS, bO, oT, Wd, We float64
	var oU, oV, oW, oX, Wf, Wg, Wh, Wi, Wj, oY, oZ, o0, o1, dB, o2, o3 float64
	var o4, o5, o6, Wk, dC, o7, o8, o9, pa, pb, pc, dD, pd, Wl, Wm, Wn float64
	var Wo, pe, pf, Wp, Wq, pg, ph, Wr, Ws, pi, pj, pk, pl, pm, Wt, pn float64
	var po, pp, pq, pr, ps, Wu, Wv, Ww, Wx, Wy, pt, pu, Wz, WA, pv, pw float64
	var WB, WC, WD, px, py, WE, WF, WG, pz, pA, WH, a0, pB, dE, pC, WI float64
	var WJ, pD, pE, WK, a1, pF, dF, pG, WL, WM, dG, pH, pI, pJ, WN, WO float64
	var WP, WQ, pK, pL, a2, pM, dH, pN, WR, WS, dI, pO, pP, pQ, WT, WU float64
	var WV, WW, pR, pS, a3, pT, dJ, pU, WX, WY, dK, pV, WZ, W0, W1, W2 float64
	var W3, W4, W5, W6, pW, pX, a4, pY, dL, pZ, W7, W8, dM, p0, W9, Xa float64
	var Xb, Xc, Xd, Xe, Xf, Xg, p1, p2, a5, p3, dN, p4, Xh, Xi, p5, p6 float64
	var Xj, a6, p7, dO, p8, Xk, Xl, p9, qa, Xm, a7, qb, dP, qc, a8, qd float64
	var dQ, qe, qf, qg, Xn, Xo, qh, qi, a9, qj, dR, qk, Xp, ql, Xq, Xr float64
	_ = sB
	qm = m.G0
	b = qm - 11344
	m.G0 = b
	if 33030144 <= uint32(b+9280) {
		goto aU
	}
	qn = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(qn-(b+9280)) < 131073 {
		goto aU
	}
	Fn935(m, b+9280)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
aU:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	z5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = z6
	Fn111(m, b+11328, l1, b+7568)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = z8
	Fn2643(m, b+9264, b+7552, 87856, 1424960)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if qr != 7 {
		goto aV
	}
	UT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if base.I32_trunc_sat_f64_u(UT) != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	aX = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aX
	qs = *(*int32)(unsafe.Add(a, _consts[67]))
	U = qs + l1
	z9 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = z9
	UU = *(*float64)(unsafe.Add(a, uint32(U)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = UU
	Aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Ab
	Fn2643(m, b+11328, b+2480, 110656, 1425032)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bB
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ht
	bP = base.I32_wrap_i64(bB)
	if bP != 33 {
		goto co
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Ad
	qu = 0
	qv = m.G0
	d = qv - 48
	m.G0 = d
	dS = *(*int32)(unsafe.Add(a, _consts[67]))
	UV = *(*float64)(unsafe.Add(a, uint32(b+2464)))
	bQ = dS + base.I32_trunc_sat_f64_u(UV)
	qw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if qw == qu {
		goto cp
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if qx != 0 {
		goto cq
	}
cp:
	hu = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hu
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hu
h:
	hw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hw
	Ae = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Ae
	dT = base.I32_wrap_i64(hw)
	if dT == 33 {
		goto cr
	}
	if dT != 6 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 4665034322607079424
aW:
	m.G0 = d + 48
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = Ai
	qz = Fn2624(m, b+2448, 7576, 6)
	a = m.M
	nI = base.F64_convert_i32_s(qz)
ct:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nI
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Aj
	hx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hx
	UX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(UX, float64(0)) != 0 {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	UY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bB&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(UY) != 0))
cu:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cM
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ak
	if 1 < uint64(cM+-1) {
		goto cv
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	nK = float64(0)
	if base.F64_gt(nJ, nK)|base.F64_lt(nJ, nK) == 1 {
		goto aX
	}
X:
	As = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = As
	At = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = At
	Au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Av
	bR = b + 2368
	qC = m.G0
	T = qC - 48
	m.G0 = T
	dU = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if dU == 6 {
		goto cw
	}
	if dU != 33 {
		goto cx
	}
	qD = 0
	dV = *(*int32)(unsafe.Add(a, _consts[67]))
	U0 = *(*float64)(unsafe.Add(a, uint32(bR)))
	bS = dV + base.I32_trunc_sat_f64_u(U0)
	qE = *(*int32)(unsafe.Add(a, uint32(bS)))
	if qE == qD {
		goto cy
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if qF != 0 {
		goto cz
	}
cy:
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = hz
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = hz
i:
	hB = *(*int64)(unsafe.Add(a, uint32(T)+40))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = hC
	*(*int64)(unsafe.Add(a, uint32(T))) = hC
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = hB
	Fn1252(m, b+8736, T)
	a = m.M
aY:
	m.G0 = T + 48
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if 1 < uint64(hD+-1) {
		goto cA
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	nM = float64(0)
	if base.F64_gt(nL, nM)|base.F64_lt(nL, nM) == 1 {
		goto aZ
	}
a0:
	Fn2532(m, 42, 68104)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
cB:
	Fn2532(m, 42, 67560)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn2532(m, 42, 67560)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	Fn2532(m, 42, 67560)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn2532(m, 42, 67560)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	UR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = UR
	US = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = US
	m.G0 = b + 11344
	return
a2:
	zI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zI == 0 {
		goto cE
	}
	nt = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = nt
	nu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = nu
	TP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = TQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nu
	Fn1170(m, b+11328, b+512, b+496, -1554927784)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = nv
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = TR
	if nv == 1 {
		ho = b + 8784
		goto cF
	}
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = TT
	Fn1032(m, b+8496, b+480)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	ho = b + 8496
cF:
	a9 = *(*float64)(unsafe.Add(a, uint32(ho)))
	if base.F64_lt(base.F64_abs(a9), float64(9.223372036854776e+18)) == 0 {
		goto cG
	}
	hq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
cH:
	nw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = nw
	hr = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_convert_i32_s(hq | hr)
	TU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = TW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nw
	Fn1562(m, b+11328, b+464, 32800, b+448, 1439864, hr)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = TY
	if bz == 0 {
		goto a3
	}
	zM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Xp = *(*float64)(unsafe.Add(a, uint32(l2)))
	hs = 0
	if base.B2i32(zM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Xp) != hs) == hs {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ny
	ql = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ql
	zN = *(*int32)(unsafe.Add(a, _consts[67]))
	bA = zN + l1
	TZ = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+3424)))
	Xq = *(*float64)(unsafe.Add(a, uint32(bA)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Xq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T1
	Fn2643(m, b+11328, b+368, 87840, 1439936)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nA
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aV
	nB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	T6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T7
	Fn2471(m, b+11328, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = T9
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if zQ == 0 {
		goto cD
	}
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ud
	Fn1562(m, b+11328, b+256, 87840, b+240, 1440008, 1)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Uf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ql
	Ug = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Uh
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+3424)))
	Xr = *(*float64)(unsafe.Add(a, uint32(bA)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Xr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nC
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nC
	nD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = aW
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ui
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Uj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Uk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Uk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Uj
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Uo
	Fn2471(m, b+11328, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Uq
	zT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if zT == 0 {
		goto cC
	}
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Uu
	Fn1562(m, b+11328, b+128, 87840, b+112, 1440080, 1)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nE
a4:
	UD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = UG
	Fn2643(m, b+11328, b+96, 97256, 1440152)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = UI
	zX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if zX == 0 {
		goto cB
	}
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = UM
	Fn1562(m, b+11328, b+80, 87936, b+64, 1440224, 1)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = UQ
	Fn2643(m, b+11328, b+48, 87840, 1440296)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nH
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = nG
	*(*int64)(unsafe.Add(a, uint32(l2))) = nH
	goto a1
Y:
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = TK
	Fn2643(m, b+11328, b+560, 69848, 1439792)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nr
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = TM
	Fn1724(m, b+11328, b+544, b+528)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = TN
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = TO
	goto a2
cI:
	Fn2532(m, 42, 67560)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Tb
	Fn137(m, b+11328, b, b+720, b+704)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zs != 9 {
		goto cJ
	}
	Tc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Td
	Fn1130(m, b+11328, b+672)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Tf
cK:
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if Tk == 1 {
		hh = b + 9264
		goto cL
	}
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Tm
	Fn1032(m, b+11328, b+656)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	hh = b + 11328
cL:
	a8 = *(*float64)(unsafe.Add(a, uint32(hh)))
	if base.F64_lt(base.F64_abs(a8), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	hj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
cN:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	hk = 1
	bz = int32(uint32(hj)>>7) & hk
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(bz)
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(nk+-1) {
		goto cO
	}
	qf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	qg = float64(0)
	cJ = base.F64_gt(qf, qg) | base.F64_lt(qf, qg) ^ 1
a5:
	if cJ == 0 {
		goto cP
	}
	if bz == 0 {
		goto cQ
	}
cP:
	Tp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Tq
	Fn2643(m, b+11328, b+624, 87856, 1439648)
	a = m.M
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nl
	if bz == 0 {
		goto Y
	}
	Tr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Ts
	Fn2643(m, b+11328, b+608, 91592, 1439720)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nn
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Tt
	cK = base.I32_wrap_i64(nn)
	if cK != 33 {
		goto cR
	}
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Tv
	zz = 0
	zA = m.G0
	S = zA - 48
	m.G0 = S
	hl = *(*int32)(unsafe.Add(a, _consts[67]))
	Xn = *(*float64)(unsafe.Add(a, uint32(b+592)))
	cL = hl + base.I32_trunc_sat_f64_u(Xn)
	zB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if zB == zz {
		goto cS
	}
	zC = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if zC != 0 {
		goto cT
	}
cS:
	no = 0
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = no
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = no
j:
	nq = *(*int64)(unsafe.Add(a, uint32(S)+40))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = nq
	Tw = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = Tw
	hm = base.I32_wrap_i64(nq)
	if hm == 33 {
		goto cU
	}
	if hm != 6 {
		goto cV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4665034322607079424
a6:
	m.G0 = S + 48
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = TA
	hn = Fn2624(m, b+576, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	if hn != 0 {
		goto cW
	}
	qh = float64(1)
cX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qh
	if hn == 0 {
		goto a7
	}
	goto Y
Z:
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = SO
	Fn2643(m, b+11328, b+3600, 99008, 1435040)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = m7
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = SP
	hb = base.I32_wrap_i64(m7)
	if hb != 33 {
		goto cY
	}
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = SR
	zh = 0
	zi = m.G0
	R = zi - 48
	m.G0 = R
	hc = *(*int32)(unsafe.Add(a, _consts[67]))
	Xk = *(*float64)(unsafe.Add(a, uint32(b+3584)))
	cI = hc + base.I32_trunc_sat_f64_u(Xk)
	zj = *(*int32)(unsafe.Add(a, uint32(cI)))
	if zj == zh {
		goto cZ
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if zk != 0 {
		goto c0
	}
cZ:
	m8 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = m8
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = m8
k:
	na = *(*int64)(unsafe.Add(a, uint32(R)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = na
	SS = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = SS
	hd = base.I32_wrap_i64(na)
	if hd == 33 {
		goto c1
	}
	if hd != 6 {
		goto c2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 4665034322607079424
a8:
	m.G0 = R + 48
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = SW
	zm = Fn2624(m, b+3568, 7560, 8)
	a = m.M
	qa = base.F64_convert_i32_s(zm)
c3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qa
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = SX
	nb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nb
	Xm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(Xm, float64(0)) != 0 {
		goto c4
	}
	zn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zn == 0 {
		goto cI
	}
	nc = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = nc
	nd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = nd
	SY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = SZ
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nd
	Fn1170(m, b+11328, b+3552, b+3536, -1554927784)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ne
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = S0
	if ne == 1 {
		he = b + 8784
		goto c5
	}
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = S2
	Fn1032(m, b+8496, b+3520)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	he = b + 8496
c5:
	a7 = *(*float64)(unsafe.Add(a, uint32(he)))
	if base.F64_lt(base.F64_abs(a7), float64(9.223372036854776e+18)) == 0 {
		goto c6
	}
	hg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
c7:
	nf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_convert_i32_s(hg | 4194308)
	S3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = S5
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nf
	Fn1562(m, b+11328, b+3504, 32800, b+3488, 1435112, 1)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ng
c4:
	ni = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ni
	nj = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ni
	goto d
c8:
	Fn2532(m, 42, 67560)
	a = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn2532(m, 42, 67560)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn2532(m, 42, 67560)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn2532(m, 42, 67560)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn2532(m, 42, 67560)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn2532(m, 42, 67560)
	a = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Su
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if y4 == 0 {
		goto da
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Sy
	Fn1562(m, b+11328, b+2576, 67544, b+2560, 1434824, 1)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = SA
	y6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if y6 == 0 {
		goto c9
	}
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = SE
	Fn1562(m, b+11328, b+2544, 97256, b+2528, 1434896, 1)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = SG
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if y8 == 0 {
		goto c8
	}
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = SI
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = SK
	Fn1562(m, b+11328, b+2512, 67600, b+2496, 1434968, 1)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = SM
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = m5
	goto d
ab:
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = RZ
	Fn2643(m, b+11328, b+2768, 99008, 1434536)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mU
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = R0
	g5 = base.I32_wrap_i64(mU)
	if g5 != 33 {
		goto de
	}
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = R2
	yQ = 0
	yR = m.G0
	Q = yR - 48
	m.G0 = Q
	g6 = *(*int32)(unsafe.Add(a, _consts[67]))
	Xh = *(*float64)(unsafe.Add(a, uint32(b+2752)))
	cH = g6 + base.I32_trunc_sat_f64_u(Xh)
	yS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if yS == yQ {
		goto df
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if yT != 0 {
		goto dg
	}
df:
	mV = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = mV
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = mV
l:
	mX = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = mX
	R3 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = R3
	g7 = base.I32_wrap_i64(mX)
	if g7 == 33 {
		goto dh
	}
	if g7 != 6 {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4665034322607079424
a9:
	m.G0 = Q + 48
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = R7
	yV = Fn2624(m, b+2736, 7560, 8)
	a = m.M
	p6 = base.F64_convert_i32_s(yV)
dj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = p6
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = R8
	mY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mY
	Xj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.F64_eq(Xj, float64(0)) != 0 {
		goto dk
	}
	yW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if yW == 0 {
		goto dd
	}
	mZ = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = mZ
	m0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = m0
	R9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Sa
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = m0
	Fn1170(m, b+11328, b+2720, b+2704, -1554927784)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = m1
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Sb
	if m1 == 1 {
		g8 = b + 8784
		goto dl
	}
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Sd
	Fn1032(m, b+8496, b+2688)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	g8 = b + 8496
dl:
	a6 = *(*float64)(unsafe.Add(a, uint32(g8)))
	if base.F64_lt(base.F64_abs(a6), float64(9.223372036854776e+18)) == 0 {
		goto dm
	}
	ha = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
dn:
	m2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = m2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = base.F64_convert_i32_s(ha | 4194308)
	Se = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Sg
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = m2
	Fn1562(m, b+11328, b+2672, 32800, b+2656, 1434608, 1)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m3
dk:
	y0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y0 == 0 {
		goto dc
	}
	Sh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Sk
	Fn1562(m, b+11328, b+2640, 87976, b+2624, 1434680, 1)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Sm
	y2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y2 == 0 {
		goto db
	}
	Sn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Sq
	Fn1562(m, b+11328, b+2608, 87936, b+2592, 1434752, 1)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ss
	goto aa
e:
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Qv
	Fn2643(m, b+11328, b+6560, 99032, 1438640)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mk
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Qw
	gJ = base.I32_wrap_i64(mk)
	if gJ != 33 {
		goto do
	}
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Qy
	ye = 0
	yf = m.G0
	O = yf - 48
	m.G0 = O
	gK = *(*int32)(unsafe.Add(a, _consts[67]))
	WX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	cF = gK + base.I32_trunc_sat_f64_u(WX)
	yg = *(*int32)(unsafe.Add(a, uint32(cF)))
	if yg == ye {
		goto dp
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if yh != 0 {
		goto dq
	}
dp:
	ml = 0
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = ml
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = ml
m:
	mn = *(*int64)(unsafe.Add(a, uint32(O)+40))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = mn
	Qz = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = Qz
	gL = base.I32_wrap_i64(mn)
	if gL == 33 {
		goto dr
	}
	if gL != 6 {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4665034322607079424
ba:
	m.G0 = O + 48
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = QD
	yj = Fn2624(m, b+6528, 7560, 8)
	a = m.M
	gM = base.B2i32(yj == 0)
dt:
	mo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mo
	dK = base.F64_convert_i32_u(gM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dK
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = QE
	pV = float64(0)
	if base.F64_gt(dK, pV)|base.F64_lt(dK, pV) != 0 {
		goto du
	}
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = QI
	Fn2643(m, b+11328, b+6512, 87976, 1438712)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mq
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = QK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = mp
	yl = m.G0
	ac = yl - 32
	m.G0 = ac
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if mr != 1 {
		goto dv
	}
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	WZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	W0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	bb = base.B2i32(QL == 1) & base.F64_eq(WZ, W0)
ac:
	m.G0 = ac + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_s(bb)
	if bb == 0 {
		goto dw
	}
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = QT
	Fn2643(m, b+11328, b+6464, 87936, 1438784)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mt
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = QV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ms
	yo = m.G0
	ad = yo - 32
	m.G0 = ad
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if mu != 1 {
		goto dx
	}
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	W3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	W4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	bx = base.B2i32(QW == 1) & base.F64_eq(W3, W4)
ad:
	m.G0 = ad + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_s(bx)
dw:
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Q2
du:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dt
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Q3
	if 1 < uint64(dt+-1) {
		goto dy
	}
	pW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	pX = float64(0)
	if base.F64_gt(pW, pX)|base.F64_lt(pW, pX) != 1 {
		goto ae
	}
bb:
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Rf
	Fn2643(m, b+11328, b+6320, 107944, 1438928)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mB
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Rg
	gU = base.I32_wrap_i64(mB)
	if gU != 33 {
		goto dz
	}
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Ri
	yw = 0
	yx = m.G0
	P = yx - 48
	m.G0 = P
	gV = *(*int32)(unsafe.Add(a, _consts[67]))
	W7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	cG = gV + base.I32_trunc_sat_f64_u(W7)
	yy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if yy == yw {
		goto dA
	}
	yz = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if yz != 0 {
		goto dB
	}
dA:
	mC = 0
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = mC
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = mC
n:
	mE = *(*int64)(unsafe.Add(a, uint32(P)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = mE
	Rj = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = Rj
	gW = base.I32_wrap_i64(mE)
	if gW == 33 {
		goto dC
	}
	if gW != 6 {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 4665034322607079424
bc:
	m.G0 = P + 48
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Rn
	yB = Fn2624(m, b+6288, 7560, 8)
	a = m.M
	gX = base.B2i32(yB == 0)
dE:
	mF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mF
	dM = base.F64_convert_i32_u(gX)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dM
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ro
	p0 = float64(0)
	if base.F64_gt(dM, p0)|base.F64_lt(dM, p0) != 0 {
		goto dF
	}
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Rs
	Fn2643(m, b+11328, b+6272, 87976, 1439000)
	a = m.M
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mH
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ru
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mG
	yD = m.G0
	ae = yD - 32
	m.G0 = ae
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if mI != 1 {
		goto dG
	}
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	W9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	Xa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	bc = base.B2i32(Rv == 1) & base.F64_eq(W9, Xa)
af:
	m.G0 = ae + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_s(bc)
	if bc == 0 {
		goto dH
	}
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = RD
	Fn2643(m, b+11328, b+6224, 87936, 1439072)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = mK
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = RF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mJ
	yG = m.G0
	af = yG - 32
	m.G0 = af
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if mL != 1 {
		goto dI
	}
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	Xd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	Xe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	by = base.B2i32(RG == 1) & base.F64_eq(Xd, Xe)
ag:
	m.G0 = af + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_s(by)
dH:
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = RM
dF:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = du
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = RN
	if 1 < uint64(du+-1) {
		goto dJ
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	p2 = float64(0)
	if base.F64_gt(p1, p2)|base.F64_lt(p1, p2) != 1 {
		goto ah
	}
bd:
	mS = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = mS
	mT = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = mS
	goto d
dK:
	Fn2532(m, 42, 67560)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn2532(m, 42, 67560)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn2532(m, 42, 67560)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn2532(m, 42, 67560)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn2532(m, 42, 67560)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Fn2532(m, 42, 67560)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn2532(m, 42, 67560)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Qa = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Qb
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if x0 == 0 {
		goto dM
	}
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Qf
	Fn1562(m, b+11328, b+4528, 67544, b+4512, 1438424, 1)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Qh
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if x2 == 0 {
		goto dL
	}
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Ql
	Fn1562(m, b+11328, b+4496, 97256, b+4480, 1438496, 1)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Qn
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if x4 == 0 {
		goto dK
	}
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Qr
	Fn1562(m, b+11328, b+4464, 67600, b+4448, 1438568, 1)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Qt
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = mi
	goto d
aj:
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Ox
	Fn2643(m, b+11328, b+5072, 99032, 1437704)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lJ
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Oy
	gm = base.I32_wrap_i64(lJ)
	if gm != 33 {
		goto dR
	}
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = OA
	xp = 0
	xq = m.G0
	L = xq - 48
	m.G0 = L
	gn = *(*int32)(unsafe.Add(a, _consts[67]))
	WL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	cD = gn + base.I32_trunc_sat_f64_u(WL)
	xr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if xr == xp {
		goto dS
	}
	xs = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if xs != 0 {
		goto dT
	}
dS:
	lK = 0
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = lK
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = lK
o:
	lM = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = lM
	OB = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = OB
	gp = base.I32_wrap_i64(lM)
	if gp == 33 {
		goto dU
	}
	if gp != 6 {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4665034322607079424
be:
	m.G0 = L + 48
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = OF
	xu = Fn2624(m, b+5040, 7560, 8)
	a = m.M
	gq = base.B2i32(xu == 0)
dW:
	lN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lN
	dG = base.F64_convert_i32_u(gq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dG
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = OG
	pH = float64(0)
	if base.F64_gt(dG, pH)|base.F64_lt(dG, pH) != 0 {
		goto dX
	}
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = OK
	Fn2643(m, b+11328, b+5024, 87976, 1437776)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dp
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = OL
	pI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if lO != 1 {
		goto dY
	}
	bs = base.B2i32(dp == 1) & base.F64_eq(pI, pJ)
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_s(bs)
	if bs == 0 {
		goto bg
	}
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = OT
	Fn2643(m, b+11328, b+4976, 87936, 1437848)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = lQ
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = OV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = lP
	xy = m.G0
	aa = xy - 32
	m.G0 = aa
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if lR != 1 {
		goto dZ
	}
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	WN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	WO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	bt = base.B2i32(OW == 1) & base.F64_eq(WN, WO)
ak:
	m.G0 = aa + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_s(bt)
bg:
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = O2
dX:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dq
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = O3
	if 1 < uint64(dq+-1) {
		goto d0
	}
	pK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	pL = float64(0)
	if base.F64_gt(pK, pL)|base.F64_lt(pK, pL) != 1 {
		goto al
	}
bh:
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Pf
	Fn2643(m, b+11328, b+4832, 107944, 1437992)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lY
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Pg
	gy = base.I32_wrap_i64(lY)
	if gy != 33 {
		goto d1
	}
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Pi
	xG = 0
	xH = m.G0
	N = xH - 48
	m.G0 = N
	gz = *(*int32)(unsafe.Add(a, _consts[67]))
	WR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	cE = gz + base.I32_trunc_sat_f64_u(WR)
	xI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if xI == xG {
		goto d2
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if xJ != 0 {
		goto d3
	}
d2:
	lZ = 0
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = lZ
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = lZ
p:
	l8 = *(*int64)(unsafe.Add(a, uint32(N)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = l8
	Pj = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = Pj
	gA = base.I32_wrap_i64(l8)
	if gA == 33 {
		goto d4
	}
	if gA != 6 {
		goto d5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 4665034322607079424
bi:
	m.G0 = N + 48
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Pn
	xL = Fn2624(m, b+4800, 7560, 8)
	a = m.M
	gB = base.B2i32(xL == 0)
d6:
	l9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = l9
	dI = base.F64_convert_i32_u(gB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dI
	Po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Po
	pO = float64(0)
	if base.F64_gt(dI, pO)|base.F64_lt(dI, pO) != 0 {
		goto d7
	}
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Ps
	Fn2643(m, b+11328, b+4784, 87976, 1438064)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dr
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Pt
	pP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ma != 1 {
		goto d8
	}
	bu = base.B2i32(dr == 1) & base.F64_eq(pP, pQ)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_s(bu)
	if bu == 0 {
		goto bk
	}
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = PB
	Fn2643(m, b+8928, b+4736, 87936, 1438136)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = PF
	xP = m.G0
	ab = xP - 32
	m.G0 = ab
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if mb != 1 {
		goto d9
	}
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	WT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	WU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	bv = base.B2i32(PG == 1) & base.F64_eq(WT, WU)
am:
	m.G0 = ab + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_s(bv)
bk:
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = PM
d7:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ds
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = PN
	if 1 < uint64(ds+-1) {
		goto ea
	}
	pR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	pS = float64(0)
	if base.F64_gt(pR, pS)|base.F64_lt(pR, pS) != 1 {
		goto an
	}
bl:
	xW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xW == 0 {
		goto dO
	}
	PY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = PZ
	P0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = P1
	Fn1562(m, b+11328, b+4592, 87976, b+4576, 1438280, 1)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = P3
	xY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xY == 0 {
		goto dN
	}
	P4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = P7
	Fn1562(m, b+11328, b+4560, 87936, b+4544, 1438352, 1)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = P9
	bw = b + 8960
	goto ai
eb:
	Fn2532(m, 42, 67560)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn2532(m, 42, 67560)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = Ov
	Fn2530(m, b+6768)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	Fn2532(m, 42, 67560)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn2532(m, 42, 67560)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	Fn2532(m, 42, 67560)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Ot
	Fn2530(m, b+3680)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn2532(m, 42, 67560)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	Fn2532(m, 42, 67560)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn2532(m, 42, 67560)
	a = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	Fn2532(m, 42, 67560)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Or
	Fn2530(m, b+912)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn2532(m, 42, 67560)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn2532(m, 42, 67560)
	a = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
em:
	Fn2532(m, 42, 67560)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn2532(m, 42, 67560)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn2532(m, 42, 67560)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	Fn2532(m, 42, 67560)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	Fn2532(m, 42, 67560)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn2532(m, 42, 67560)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn2532(m, 42, 67560)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn2532(m, 42, 67560)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Vw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = base.I32_trunc_sat_f64_u(Vw)
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cT != 7 {
		goto bp
	}
	if bl != 0 {
		goto bp
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = Fb
	Fn2643(m, b+11328, b+4432, 87856, 1431944)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = iM
	Fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = Fd
	Fn2643(m, b+11328, b+4416, 87976, 1432016)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cU
	Fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = Ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = Fe
	Fn383(m, b+8880, l1, b+4400, b+4384)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if sY == 0 {
		goto eh
	}
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = Fj
	Fn1562(m, b+11328, b+4368, 67544, b+4352, 1432088, 1)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = Fn
	Fn2643(m, b+11328, b+4336, 67600, 1432160)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = iO
	Fo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = Fp
	Fn2643(m, b+11328, b+4320, 110656, 1432232)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iQ
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bF
	bd = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	eL = *(*int32)(unsafe.Add(a, _consts[67]))
	V = eL + l1
	Fq = int64(*(*uint8)(unsafe.Add(a, uint32(V)+3456)))
	Vx = *(*float64)(unsafe.Add(a, uint32(V)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Vx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Fq
	b8 = base.I32_wrap_i64(bF)
	if b8 != 33 {
		goto eu
	}
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Fs
	s2 = 0
	s3 = m.G0
	o = s3 - 48
	m.G0 = o
	eM = *(*int32)(unsafe.Add(a, _consts[67]))
	Vy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	b9 = eM + base.I32_trunc_sat_f64_u(Vy)
	s4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if s4 == s2 {
		goto ev
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if s5 != 0 {
		goto ew
	}
ev:
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = iR
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = iR
q:
	iT = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iT
	Ft = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Ft
	eN = base.I32_wrap_i64(iT)
	if eN == 33 {
		goto ex
	}
	if eN != 6 {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = 4665034322607079424
bq:
	m.G0 = o + 48
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = Fx
	s7 = Fn2624(m, b+4288, 7576, 6)
	a = m.M
	n9 = base.F64_convert_i32_s(s7)
ez:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n9
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Fy
	iU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iU
	VA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(VA, float64(0)) != 0 {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	VB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bF&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(VB) != 0))
eA:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cW
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Fz
	if 1 < uint64(cW+-1) {
		goto eB
	}
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	ob = float64(0)
	if base.F64_gt(oa, ob)|base.F64_lt(oa, ob) == 1 {
		goto br
	}
ao:
	FF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = FG
	Fn2643(m, b+11328, b+4208, 110672, 1432304)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cX
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iW
	bm = base.I32_wrap_i64(cX)
	if bm != 33 {
		goto eC
	}
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = FI
	tb = 0
	tc = m.G0
	p = tc - 48
	m.G0 = p
	eO = *(*int32)(unsafe.Add(a, _consts[67]))
	VD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	ca = eO + base.I32_trunc_sat_f64_u(VD)
	td = *(*int32)(unsafe.Add(a, uint32(ca)))
	if td == tb {
		goto eD
	}
	te = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if te != 0 {
		goto eE
	}
eD:
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = iX
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = iX
r:
	iZ = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = iZ
	FJ = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = FJ
	eP = base.I32_wrap_i64(iZ)
	if eP == 33 {
		goto eF
	}
	if eP != 6 {
		goto eG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 4665034322607079424
bs:
	m.G0 = p + 48
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = FN
	tg = Fn2624(m, b+4176, 7560, 8)
	a = m.M
	bN = base.F64_convert_i32_s(tg)
eH:
	i0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = FO
	od = float64(0)
	if base.F64_gt(bN, od)|base.F64_lt(bN, od) != 0 {
		goto eI
	}
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = FQ
	Fn2643(m, b+11328, b+4160, 107944, 1432376)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i1
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = FR
	eQ = base.I32_wrap_i64(i1)
	if eQ != 33 {
		goto eJ
	}
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = FT
	ti = 0
	tj = m.G0
	q = tj - 48
	m.G0 = q
	eR = *(*int32)(unsafe.Add(a, _consts[67]))
	VF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	cb = eR + base.I32_trunc_sat_f64_u(VF)
	tk = *(*int32)(unsafe.Add(a, uint32(cb)))
	if tk == ti {
		goto eK
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if tl != 0 {
		goto eL
	}
eK:
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = i2
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = i2
s:
	i4 = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = i4
	FU = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = FU
	eS = base.I32_wrap_i64(i4)
	if eS == 33 {
		goto eM
	}
	if eS != 6 {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = 4665034322607079424
bt:
	m.G0 = q + 48
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = FY
	tn = Fn2624(m, b+4128, 7560, 8)
	a = m.M
	of = base.F64_convert_i32_s(tn)
eO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = of
	i5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i5
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = FZ
eI:
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = F3
	Fn2643(m, b+11328, b+4112, 87904, 1432448)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cY
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F4
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if cY != 1 {
		goto eP
	}
	ba = base.B2i32(i6 != 1) | base.F64_ne(oh, og)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F9
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(ba)
	if 1 < uint64(cZ+-1) {
		goto eQ
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	oj = float64(0)
	if base.F64_gt(oi, oj)|base.F64_lt(oi, oj) != 1 {
		goto aq
	}
bu:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c0
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = GA
	if 1 < uint64(c0+-1) {
		goto eR
	}
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ol = float64(0)
	if base.F64_gt(ok, ol)|base.F64_lt(ok, ol) != 1 {
		goto ar
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	*(*int64)(unsafe.Add(a, uint32(V)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	VM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	tK = 2
	*(*uint8)(unsafe.Add(a, uint32(eL+base.I32_trunc_sat_f64_u(VM))+2576)) = uint8(tK)
	GV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = GW
	Fn2643(m, b+11328, b+3808, 87936, 1433240)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jj
	tM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if tM == 0 {
		goto eg
	}
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = G1
	Fn1562(m, b+11328, b+3792, 97256, b+3776, 1433312, 1)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Hb
	Fn633(m, b+11328, l1, b+3760, b+3744, b+3728, b+3712)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2560)))
	dy = *(*float64)(unsafe.Add(a, uint32(V)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.I64_extend_i32_u(ce) & 255
	if 1 < uint32((ce+-1)&255) {
		goto eS
	}
	os = float64(0)
	if base.F64_gt(dy, os)|base.F64_lt(dy, os) == 1 {
		goto bv
	}
as:
	He = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Hf
	Fn2643(m, b+11328, b+3664, 87936, 1433384)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jm
	if ba != 0 {
		goto c
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if jp != 1 {
		goto eT
	}
	if jo != 1 {
		goto c
	}
	if base.F64_eq(ou, ov) != 0 {
		goto at
	}
c:
	if bm != 33 {
		goto eU
	}
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = Hn
	tT = 0
	tU = m.G0
	t = tU - 48
	m.G0 = t
	e7 = *(*int32)(unsafe.Add(a, _consts[67]))
	VN = *(*float64)(unsafe.Add(a, uint32(b+3472)))
	cg = e7 + base.I32_trunc_sat_f64_u(VN)
	tV = *(*int32)(unsafe.Add(a, uint32(cg)))
	if tV == tT {
		goto eV
	}
	tW = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if tW != 0 {
		goto eW
	}
eV:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = jq
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = jq
t:
	js = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = js
	Ho = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = Ho
	e8 = base.I32_wrap_i64(js)
	if e8 == 33 {
		goto eX
	}
	if e8 != 6 {
		goto eY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 4665034322607079424
bw:
	m.G0 = t + 48
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = Hs
	tY = Fn2624(m, b+3456, 7560, 8)
	a = m.M
	oy = base.F64_convert_i32_s(tY)
eZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = oy
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ht
	jt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jt
	VP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(VP, float64(0)) != 0 {
		goto e0
	}
	Hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Hz
	HA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = HB
	Fn128(m, b+11328, l1, b+3440, b+3424, b+3408, b+3392)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	HC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = HD
	Fn2643(m, b+11328, b+3376, 87936, 1433456)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c3
e0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2576)))
	VQ = *(*float64)(unsafe.Add(a, uint32(V)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = VQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(ch) & 255
	if 1 < uint32((ch+-1)&255) {
		goto e1
	}
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oA = float64(0)
	if base.F64_gt(oz, oA)|base.F64_lt(oz, oA) != 1 {
		goto au
	}
bx:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c5
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = HU
	if 1 < uint64(c5+-1) {
		goto e2
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oC = float64(0)
	if base.F64_gt(oB, oC)|base.F64_lt(oB, oC) == 1 {
		goto by
	}
	goto ab
co:
	nI = base.F64_convert_i32_u(base.B2i32(2 < uint32(bP&-5)) & base.B2i32(bP&-129 != 67))
	goto ct
cq:
	qy = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ag = *(*int64)(unsafe.Add(a, uint32(dS+qy)))
	if ag == 0 {
		hv = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = hv
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = hv
		goto h
	}
	if !(18444492273895866367 < uint64(ag)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
		goto h
	}
	if ag&4398046511104 != 0 {
		Fn2513(m, d+32, ag)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto h
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 4665051914793123840
	goto aW
cr:
	Af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Ag
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 195
	UW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(UW))
	goto aW
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2992)))
	UZ = *(*float64)(unsafe.Add(a, uint32(U)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = UZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hy
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bC
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = Ap
	Fn1713(m, b+11328, b+2416, b+2400, b+2384)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Ar
	goto X
cv:
	if cM == 0 {
		goto X
	}
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Am
	qA = Fn2518(m, b+2432)
	a = m.M
	if qA == 0 {
		goto X
	}
	goto aX
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 2
	qH = *(*int32)(unsafe.Add(a, _consts[67]))
	U1 = *(*float64)(unsafe.Add(a, uint32(bR)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+base.I32_trunc_sat_f64_u(U1))))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[238]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(int32(uint32(qJ)>>4) & 1)
	goto aY
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 0
	goto aY
cz:
	qG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(dV+qG)))
	if ah == 0 {
		hA = 0
		*(*int64)(unsafe.Add(a, uint32(T)+40)) = hA
		*(*int64)(unsafe.Add(a, uint32(T)+32)) = hA
		goto i
	}
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(T)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(T)+32)) = ah
		goto i
	}
	if ah&4398046511104 != 0 {
		Fn2513(m, T+32, ah)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(T)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto i
aZ:
	qL = 4
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[239])))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[240]))))
	bT = dW * 12
	bf = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[241])))
	qM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[242])))
	if uint32(qM) <= uint32(bf) {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[241]))) = bf + dX
	qN = *(*int32)(unsafe.Add(a, _consts[243]))
	qO = 7
	*(*uint8)(unsafe.Add(a, uint32(qN+int32(uint32(bf)>>4)))) = uint8(qO)
	bg = bf
e4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(bg)
	qQ = 0
	qR = *(*int32)(unsafe.Add(a, _consts[67]))
	bh = qR + bg
	*(*uint16)(unsafe.Add(a, uint32(bh)+2)) = uint16(qL)
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(qQ)
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = 65536
	dY = bg + 16
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto e5
	}
	d0 = dZ
e6:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d0
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Az
	Fn2643(m, b+9184, b+2336, 328, 1425104)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = AD
	Fn1179(m, b+11328, b+2320, b+2304)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	hE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hF = hE + -1
	if 3 < uint64(hF) {
		goto av
	}
	switch base.I32_wrap_i64(hF) {
	default:
	case 1, 2:
		goto av
	case 3:
		goto e7
	}
	hG = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(hG) {
		goto e8
	}
	hH = hG
e9:
	cN = hH
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = cN
	Y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	hK = hJ + -1
	if 3 < uint64(hK) {
		goto aw
	}
	switch base.I32_wrap_i64(hK) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto fa
	}
	hL = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(hL) {
		goto fb
	}
	hM = hL
fc:
	cO = hM
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = cO
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hP
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = AF
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hP
	Fn1749(m, b+11328, b+2288, b+2272, b+2256, 2, b+8720)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hR
	AG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = AH
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hQ
	Fn2643(m, b+11328, b+2240, 97256, 1425176)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hS
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = AI
	if base.I32_wrap_i64(hS) != 7 {
		goto fd
	}
	U2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(U2) == 0 {
		goto bB
	}
fd:
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = AK
	Fn2643(m, b+11328, b+2224, 97256, 1425248)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hT
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AL
	if base.I32_wrap_i64(hT) != 0 {
		goto fe
	}
	U3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(U3) == 0 {
		goto bB
	}
fe:
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = AN
	Fn2643(m, b+9168, b+2208, 97256, 1425320)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AP
ff:
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if q2 == 0 {
		goto et
	}
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = AT
	Fn1562(m, b+11328, b+2192, 87936, b+2176, 1425392, 1)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = AV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aX
	AW = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = AW
	U4 = *(*float64)(unsafe.Add(a, uint32(U)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U4
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if q4 == 0 {
		goto es
	}
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = A0
	Fn1562(m, b+11328, b+2160, 67624, b+2144, 1425464, 1)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = A2
	q6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q6 == 0 {
		goto er
	}
	A3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = A6
	Fn1562(m, b+11328, b+2128, 87856, b+2112, 1425536, 1)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A8
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if q8 == 0 {
		goto eq
	}
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Bc
	Fn1562(m, b+11328, b+2096, 101656, b+2080, 1425608, 1)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Bg
	Fn2643(m, b+11328, b+2064, 87856, 1425680)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cP
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hU
	if base.I32_wrap_i64(cP) == 0 {
		goto ep
	}
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Bk
	Fn1562(m, b+11328, b+2048, 67544, b+2032, 1425752, 1)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Bo
	Fn2643(m, b+11328, b+2016, 87936, 1425824)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bq
	rd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rd == 0 {
		goto eo
	}
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Bu
	Fn1562(m, b+11328, b+2000, 97256, b+1984, 1425896, 1)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = By
	rf = 2
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7<<1)+uint32(_consts[240]))))
	bW = d7 * 12
	bi = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[241])))
	rg = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[242])))
	if uint32(rg) <= uint32(bi) {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[241]))) = bi + d8
	rh = *(*int32)(unsafe.Add(a, _consts[243]))
	ri = 7
	*(*uint8)(unsafe.Add(a, uint32(rh+int32(uint32(bi)>>4)))) = uint8(ri)
	bj = bi
fh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(bj)
	rk = 0
	rl = *(*int32)(unsafe.Add(a, _consts[67]))
	bk = rl + bj
	*(*uint16)(unsafe.Add(a, uint32(bk)+2)) = uint16(rf)
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(rk)
	*(*int64)(unsafe.Add(a, uint32(bk)+4)) = 65536
	d9 = bj + 16
	ea = 2147483647
	if uint32(d9) < uint32(ea) {
		goto fi
	}
	eb = ea
fj:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = eb
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = BA
	rm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rm == 0 {
		goto en
	}
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = BE
	Fn1562(m, b+11328, b+1968, 67616, b+1952, 1425968, 1)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = BI
	Fn707(m, b+11328, b+1936)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = BK
	Fn2643(m, b+11328, b+1920, 110656, 1426040)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hV
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hV
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = BM
	bX = base.I32_wrap_i64(bD)
	if bX != 33 {
		goto fk
	}
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = BO
	rq = 0
	rr = m.G0
	e = rr - 48
	m.G0 = e
	ec = *(*int32)(unsafe.Add(a, _consts[67]))
	U5 = *(*float64)(unsafe.Add(a, uint32(b+1904)))
	bY = ec + base.I32_trunc_sat_f64_u(U5)
	rs = *(*int32)(unsafe.Add(a, uint32(bY)))
	if rs == rq {
		goto fl
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if rt != 0 {
		goto fm
	}
fl:
	hW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = hW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hW
u:
	hY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hY
	BP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = BP
	ed = base.I32_wrap_i64(hY)
	if ed == 33 {
		goto fn
	}
	if ed != 6 {
		goto fo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = 4665034322607079424
bC:
	m.G0 = e + 48
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = BT
	rv = Fn2624(m, b+1888, 7576, 6)
	a = m.M
	dv = base.F64_convert_i32_s(rv)
fp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dv
	if base.F64_eq(dv, float64(0)) != 0 {
		goto bD
	}
	if bD&4294967295 != 7 {
		goto fq
	}
	U7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(U7) == 0 {
		goto bD
	}
fq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2992)))
	U8 = *(*float64)(unsafe.Add(a, uint32(U)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = U8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hZ
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = BW
	Fn1713(m, b+11328, b+1872, b+1856, b+1840)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BY
fr:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rx == 0 {
		goto em
	}
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = B3
	Fn1562(m, b+11328, b+1824, 67600, b+1808, 1426112, 1)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = B9
	Fn2643(m, b+11328, b+1792, 87936, 1426184)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Cb
	rA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rA == 0 {
		goto el
	}
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Cf
	Fn1562(m, b+11328, b+1776, 97256, b+1760, 1426256, 1)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Cj
	Fn2643(m, b+11328, b+1744, 110672, 1426328)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cQ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h0
	ee = base.I32_wrap_i64(cQ)
	if ee != 33 {
		goto fs
	}
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = Cl
	rD = 0
	rE = m.G0
	f = rE - 48
	m.G0 = f
	ef = *(*int32)(unsafe.Add(a, _consts[67]))
	Va = *(*float64)(unsafe.Add(a, uint32(b+1728)))
	bZ = ef + base.I32_trunc_sat_f64_u(Va)
	rF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if rF == rD {
		goto ft
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if rG != 0 {
		goto fu
	}
ft:
	h1 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = h1
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h1
v:
	h3 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h3
	Cm = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Cm
	eg = base.I32_wrap_i64(h3)
	if eg == 33 {
		goto fv
	}
	if eg != 6 {
		goto fw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 4665034322607079424
bE:
	m.G0 = f + 48
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Cq
	rI = Fn2624(m, b+1712, 7560, 8)
	a = m.M
	nO = base.F64_convert_i32_s(rI)
fx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nO
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Cr
	h4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h4
	Vc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(Vc, float64(0)) != 0 {
		goto fy
	}
	Cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Cz
	Fn128(m, b+11328, l1, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = CD
	Fn2643(m, b+11328, b+1632, 87936, 1426760)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = CF
	rL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if rL == 0 {
		goto ek
	}
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = CJ
	Fn1562(m, b+9152, b+1616, 97256, b+1600, 1426832, 1)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
fy:
	CK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = CL
	Fn2643(m, b+11328, b+1584, 110672, 1426904)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h5
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CM
	eh = base.I32_wrap_i64(h5)
	if eh != 33 {
		goto fz
	}
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = CO
	rO = 0
	rP = m.G0
	g = rP - 48
	m.G0 = g
	ei = *(*int32)(unsafe.Add(a, _consts[67]))
	Vd = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	b0 = ei + base.I32_trunc_sat_f64_u(Vd)
	rQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if rQ == rO {
		goto fA
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if rR != 0 {
		goto fB
	}
fA:
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = h6
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h6
w:
	h8 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h8
	CP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = CP
	ej = base.I32_wrap_i64(h8)
	if ej == 33 {
		goto fC
	}
	if ej != 6 {
		goto fD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4665034322607079424
bF:
	m.G0 = g + 48
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = CT
	rT = Fn2624(m, b+1552, 7560, 8)
	a = m.M
	bK = base.F64_convert_i32_s(rT)
fE:
	h9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CU
	nQ = float64(0)
	if base.F64_gt(bK, nQ)|base.F64_lt(bK, nQ) != 0 {
		goto fF
	}
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = CW
	Fn2643(m, b+11328, b+1536, 107944, 1426976)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ia
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = CX
	ek = base.I32_wrap_i64(ia)
	if ek != 33 {
		goto fG
	}
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = CZ
	rV = 0
	rW = m.G0
	h = rW - 48
	m.G0 = h
	el = *(*int32)(unsafe.Add(a, _consts[67]))
	Vf = *(*float64)(unsafe.Add(a, uint32(b+1520)))
	b1 = el + base.I32_trunc_sat_f64_u(Vf)
	rX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if rX == rV {
		goto fH
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if rY != 0 {
		goto fI
	}
fH:
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ib
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ib
x:
	id = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = id
	C0 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = C0
	em = base.I32_wrap_i64(id)
	if em == 33 {
		goto fJ
	}
	if em != 6 {
		goto fK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 4665034322607079424
bG:
	m.G0 = h + 48
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = C4
	r0 = Fn2624(m, b+1504, 7560, 8)
	a = m.M
	nS = base.F64_convert_i32_s(r0)
fL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nS
	ie = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ie
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = C5
fF:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cR
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C6
	if 1 < uint64(cR+-1) {
		goto fM
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	nU = float64(0)
	if base.F64_gt(nT, nU)|base.F64_lt(nT, nU) != 1 {
		goto ax
	}
bH:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cS
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Dw
	if 1 < uint64(cS+-1) {
		goto fN
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	nW = float64(0)
	if base.F64_gt(nV, nW)|base.F64_lt(nV, nW) != 1 {
		goto ay
	}
bI:
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = EQ
	Fn2643(m, b+11328, b+848, 99008, 1431800)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iE
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ER
	eF = base.I32_wrap_i64(iE)
	if eF != 33 {
		goto fO
	}
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ET
	sL = 0
	sM = m.G0
	n = sM - 48
	m.G0 = n
	eG = *(*int32)(unsafe.Add(a, _consts[67]))
	Vt = *(*float64)(unsafe.Add(a, uint32(b+832)))
	b7 = eG + base.I32_trunc_sat_f64_u(Vt)
	sN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if sN == sL {
		goto fP
	}
	sO = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if sO != 0 {
		goto fQ
	}
fP:
	iF = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = iF
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = iF
y:
	iH = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iH
	EU = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = EU
	eH = base.I32_wrap_i64(iH)
	if eH == 33 {
		goto fR
	}
	if eH != 6 {
		goto fS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = 4665034322607079424
bJ:
	m.G0 = n + 48
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = EY
	sQ = Fn2624(m, b+816, 7560, 8)
	a = m.M
	n6 = base.F64_convert_i32_s(sQ)
fT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n6
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = EZ
	iI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iI
	Vv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(Vv, float64(0)) != 0 {
		goto fU
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if sR == 0 {
		goto ei
	}
	iJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = iJ
	iK = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = iK
	E0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iJ
	Fn1170(m, b+8784, b+800, b+784, -1554927784)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if E2 == 1 {
		eI = b + 8784
		goto fV
	}
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E4
	Fn1032(m, b+8496, b+768)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	eI = b + 8496
fV:
	aY = *(*float64)(unsafe.Add(a, uint32(eI)))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto fW
	}
	eK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
fX:
	iL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = iL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = base.F64_convert_i32_s(eK | 4194308)
	E5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iL
	Fn1562(m, b+11328, b+752, 32800, b+736, 1431872, 1)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E9
fU:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
	goto d
cA:
	if hD == 0 {
		goto a0
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Ax
	qK = Fn2518(m, b+2352)
	a = m.M
	if qK == 0 {
		goto a0
	}
	goto aZ
e3:
	qP = Fn2534(m, dX, 7)
	a = m.M
	bg = qP
	goto e4
e5:
	d0 = dY
	goto e6
av:
	cN = hE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto bz
e7:
	if base.F64_ge(X, float64(0)) == 0 {
		goto fY
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto av
	}
fY:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	d3 = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
fZ:
	cN = base.I64_extend_i32_u(d3) | -2212217395085312
	goto bz
e8:
	hH = 9221120237041090560
	goto e9
bK:
	qU = 0
	d1 = Fn2512(m, qU, 4)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, _consts[67]))
	bU = d1 + qV
	hI = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(bU))) = base.F64_lt(X, float64(0))
	if uint64(hI) < 4294967296 {
		goto f0
	}
	d2 = 2
f1:
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = d2
	d3 = d1
	goto fZ
f0:
	d2 = 1
	goto f1
aw:
	cO = hJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto bA
fa:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto f2
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto aw
	}
f2:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto bL
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto bL
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
f3:
	cO = base.I64_extend_i32_u(d6) | -2212217395085312
	goto bA
fb:
	hM = 9221120237041090560
	goto fc
bL:
	qW = 0
	d4 = Fn2512(m, qW, 4)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = d4 + qX
	hN = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.F64_lt(Y, float64(0))
	if uint64(hN) < 4294967296 {
		goto f4
	}
	d5 = 2
f5:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = d5
	d6 = d4
	goto f3
f4:
	d5 = 1
	goto f5
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	goto ff
fg:
	rj = Fn2534(m, d8, 7)
	a = m.M
	bj = rj
	goto fh
fi:
	eb = d9
	goto fj
fk:
	dv = base.F64_convert_i32_u(base.B2i32(2 < uint32(bX&-5)) & base.B2i32(bX&-129 != 67))
	goto fp
fm:
	ru = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(ec+ru)))
	if ai == 0 {
		hX = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = hX
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = hX
		goto u
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
		goto u
	}
	if ai&4398046511104 != 0 {
		Fn2513(m, e+32, ai)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto u
fo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = 4665051914793123840
	goto bC
fn:
	BQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = BR
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = 195
	U6 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U6))
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	BZ = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BZ
	U9 = *(*float64)(unsafe.Add(a, uint32(U)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U9
	goto fr
fs:
	if ee == 6 {
		goto f6
	}
	nN = float64(0)
f7:
	nO = nN
	goto fx
fu:
	rH = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aj = *(*int64)(unsafe.Add(a, uint32(ef+rH)))
	if aj == 0 {
		h2 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = h2
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = h2
		goto v
	}
	if !(18444492273895866367 < uint64(aj)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aj
		goto v
	}
	if aj&4398046511104 != 0 {
		Fn2513(m, f+32, aj)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(aj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aj))
	goto v
fw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 4665051914793123840
	goto bE
fv:
	Cn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Co
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 195
	Vb = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vb))
	goto bE
f6:
	nN = float64(1)
	goto f7
fz:
	if eh == 6 {
		goto f8
	}
	nP = float64(0)
f9:
	bK = nP
	goto fE
fB:
	rS = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ak = *(*int64)(unsafe.Add(a, uint32(ei+rS)))
	if ak == 0 {
		h7 = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = h7
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = h7
		goto w
	}
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = ak
		goto w
	}
	if ak&4398046511104 != 0 {
		Fn2513(m, g+32, ak)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(ak)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ak))
	goto w
fD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4665051914793123840
	goto bF
fC:
	CQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = CR
	Fn1314(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = 195
	Ve = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Ve))
	goto bF
f8:
	nP = float64(1)
	goto f9
fG:
	if ek == 6 {
		goto ga
	}
	nR = float64(0)
gb:
	nS = nR
	goto fL
fI:
	rZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	al = *(*int64)(unsafe.Add(a, uint32(el+rZ)))
	if al == 0 {
		ic = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = ic
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = ic
		goto x
	}
	if !(18444492273895866367 < uint64(al)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = al
		goto x
	}
	if al&4398046511104 != 0 {
		Fn2513(m, h+32, al)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	goto x
fK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 4665051914793123840
	goto bG
fJ:
	C1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = C2
	Fn1314(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 195
	Vg = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vg))
	goto bG
ga:
	nR = float64(1)
	goto gb
ax:
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Da
	Fn2643(m, b+11328, b+1472, 110704, 1427048)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ig
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Db
	en = base.I32_wrap_i64(ig)
	if en != 33 {
		goto gc
	}
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = Dd
	r3 = 0
	r4 = m.G0
	i = r4 - 48
	m.G0 = i
	eo = *(*int32)(unsafe.Add(a, _consts[67]))
	Vh = *(*float64)(unsafe.Add(a, uint32(b+1456)))
	b2 = eo + base.I32_trunc_sat_f64_u(Vh)
	r5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if r5 == r3 {
		goto gd
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if r6 != 0 {
		goto ge
	}
gd:
	ih = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ih
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ih
z:
	ij = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ij
	De = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = De
	ep = base.I32_wrap_i64(ij)
	if ep == 33 {
		goto gf
	}
	if ep != 6 {
		goto gg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 4665034322607079424
bM:
	m.G0 = i + 48
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Di
	r8 = Fn2624(m, b+1440, 7560, 8)
	a = m.M
	eq = base.B2i32(r8 == 0)
gh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(eq)
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Dj
	ik = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ik
	Vj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.F64_eq(Vj, float64(0)) != 0 {
		goto gi
	}
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Dl
	Fn2643(m, b+9104, b+1424, 110736, 1427120)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if er != 33 {
		goto gj
	}
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Dn
	sa = 0
	sb = m.G0
	j = sb - 48
	m.G0 = j
	es = *(*int32)(unsafe.Add(a, _consts[67]))
	Vk = *(*float64)(unsafe.Add(a, uint32(b+1408)))
	b3 = es + base.I32_trunc_sat_f64_u(Vk)
	sc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if sc == sa {
		goto gk
	}
	sd = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if sd != 0 {
		goto gl
	}
gk:
	il = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = il
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = il
A:
	in = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = in
	Do = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Do
	et = base.I32_wrap_i64(in)
	if et == 33 {
		goto gm
	}
	if et != 6 {
		goto gn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 4665034322607079424
bN:
	m.G0 = j + 48
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Ds
	sf = Fn2624(m, b+1392, 7560, 8)
	a = m.M
	eu = base.B2i32(sf == 0)
gp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(eu)
	io = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = io
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = io
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Dt
gi:
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Dv
	goto bH
fM:
	if cR == 0 {
		goto ax
	}
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = C8
	r1 = Fn2518(m, b+1488)
	a = m.M
	if r1 != 0 {
		goto bH
	}
	goto ax
gc:
	eq = base.B2i32(en != 6)
	goto gh
ge:
	r7 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	am = *(*int64)(unsafe.Add(a, uint32(eo+r7)))
	if am == 0 {
		ii = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = ii
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ii
		goto z
	}
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = am
		goto z
	}
	if am&4398046511104 != 0 {
		Fn2513(m, i+32, am)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(am)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(am))
	goto z
gg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 4665051914793123840
	goto bM
gf:
	Df = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Dg
	Fn1314(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 195
	Vi = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vi))
	goto bM
gj:
	eu = base.B2i32(er != 6)
	goto gp
gl:
	se = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	an = *(*int64)(unsafe.Add(a, uint32(es+se)))
	if an == 0 {
		im = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = im
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = im
		goto A
	}
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = an
		goto A
	}
	if an&4398046511104 != 0 {
		Fn2513(m, j+32, an)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(an)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(an))
	goto A
gn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 4665051914793123840
	goto bN
gm:
	Dp = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Dq
	Fn1314(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 195
	Vl = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vl))
	goto bN
ay:
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = DA
	Fn2643(m, b+9136, b+1360, 97256, 1427192)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = DE
	Fn2643(m, b+9120, b+1344, 110736, 1427264)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ev != 33 {
		goto gq
	}
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = DG
	sj = 0
	sk = m.G0
	k = sk - 48
	m.G0 = k
	ew = *(*int32)(unsafe.Add(a, _consts[67]))
	Vm = *(*float64)(unsafe.Add(a, uint32(b+1328)))
	b4 = ew + base.I32_trunc_sat_f64_u(Vm)
	sl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if sl == sj {
		goto gr
	}
	sm = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if sm != 0 {
		goto gs
	}
gr:
	ip = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ip
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ip
B:
	ir = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ir
	DH = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = DH
	ex = base.I32_wrap_i64(ir)
	if ex == 33 {
		goto gt
	}
	if ex != 6 {
		goto gu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 4665034322607079424
bO:
	m.G0 = k + 48
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = DL
	so = Fn2624(m, b+1312, 7560, 8)
	a = m.M
	nY = base.F64_convert_i32_s(so)
gv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nY
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = DM
	is = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = is
	Vo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.F64_eq(Vo, float64(0)) != 0 {
		goto gw
	}
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = DO
	Fn2643(m, b+9072, b+1296, 110736, 1427336)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = DS
	Fn1724(m, b+9088, b+1280, b+1264)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
gw:
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = DU
	Fn2643(m, b+11328, b+1248, 110704, 1427408)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = it
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = DV
	ey = base.I32_wrap_i64(it)
	if ey != 33 {
		goto gx
	}
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = DX
	ss = 0
	st = m.G0
	l = st - 48
	m.G0 = l
	ez = *(*int32)(unsafe.Add(a, _consts[67]))
	Vp = *(*float64)(unsafe.Add(a, uint32(b+1232)))
	b5 = ez + base.I32_trunc_sat_f64_u(Vp)
	su = *(*int32)(unsafe.Add(a, uint32(b5)))
	if su == ss {
		goto gy
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if sv != 0 {
		goto gz
	}
gy:
	iu = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = iu
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = iu
C:
	iw = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = iw
	DY = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = DY
	eA = base.I32_wrap_i64(iw)
	if eA == 33 {
		goto gA
	}
	if eA != 6 {
		goto gB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = 4665034322607079424
bP:
	m.G0 = l + 48
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = D2
	sx = Fn2624(m, b+1216, 7560, 8)
	a = m.M
	n0 = base.F64_convert_i32_s(sx)
gC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n0
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = D3
	ix = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ix
	Vr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(Vr, float64(0)) != 0 {
		goto gD
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = D5
	Fn2643(m, b+9024, b+1200, 110704, 1427480)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D9
	Fn1724(m, b+9040, b+1184, b+1168)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
gD:
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Ed
	Fn2643(m, b+9008, b+1152, 97256, 1427552)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if iz != 1 {
		goto gE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	eB = base.B2i32(iy != 1) | base.F64_ne(bL, bM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(eB)
	if eB != 0 {
		goto D
	}
az:
	Ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = EC
	Fn633(m, b+11328, l1, b+992, b+976, b+960, b+944)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2560)))
	dw = *(*float64)(unsafe.Add(a, uint32(U)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.I64_extend_i32_u(b6) & 255
	if 1 < uint32((b6+-1)&255) {
		goto gF
	}
	n3 = float64(0)
	if base.F64_gt(dw, n3)|base.F64_lt(dw, n3) == 1 {
		goto bQ
	}
aA:
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = EI
	Fn2643(m, b+8960, b+896, 87936, 1431656)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if sI == 0 {
		goto ej
	}
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = EM
	Fn1562(m, b+11328, b+880, 97256, b+864, 1431728, 1)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = EO
	goto bI
fN:
	if cS == 0 {
		goto ay
	}
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Dy
	sg = Fn2518(m, b+1376)
	a = m.M
	if sg != 0 {
		goto bI
	}
	goto ay
gq:
	if ev == 6 {
		goto gG
	}
	nX = float64(0)
gH:
	nY = nX
	goto gv
gs:
	sn = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ao = *(*int64)(unsafe.Add(a, uint32(ew+sn)))
	if ao == 0 {
		iq = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = iq
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = iq
		goto B
	}
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = ao
		goto B
	}
	if ao&4398046511104 != 0 {
		Fn2513(m, k+32, ao)
		a = m.M
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto B
gu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 4665051914793123840
	goto bO
gt:
	DI = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = DJ
	Fn1314(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 195
	Vn = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vn))
	goto bO
gG:
	nX = float64(1)
	goto gH
gx:
	if ey == 6 {
		goto gI
	}
	nZ = float64(0)
gJ:
	n0 = nZ
	goto gC
gz:
	sw = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ap = *(*int64)(unsafe.Add(a, uint32(ez+sw)))
	if ap == 0 {
		iv = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = iv
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = iv
		goto C
	}
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = ap
		goto C
	}
	if ap&4398046511104 != 0 {
		Fn2513(m, l+32, ap)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(ap)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ap))
	goto C
gB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = 4665051914793123840
	goto bP
gA:
	DZ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = D0
	Fn1314(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = 195
	Vq = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vq))
	goto bP
gI:
	nZ = float64(1)
	goto gJ
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aX
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3312)))
	Vs = *(*float64)(unsafe.Add(a, uint32(U)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Vs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iA
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Ei
	Fn2643(m, b+8944, b+1104, 67448, 1427624)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Em
	Fn2643(m, b+8912, b+1088, 97256, 1427696)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	iB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iB
	iC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = iC
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Eu
	Fn2470(m, b+8992, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	goto az
gE:
	eC = base.I32_wrap_i64(iy)
	eD = base.I32_wrap_i64(iz)
	if eD&-129 != 67 {
		goto gK
	}
	if eC&-129 == 67 {
		goto gL
	}
gK:
	if eD == eC {
		goto gM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4607182418800017408
	goto D
gL:
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Eh
	eE = Fn2625(m, b+1136, b+1120)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if eE != 0 {
		goto gN
	}
	n2 = float64(1)
gO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = n2
	if eE != 0 {
		goto az
	}
	goto D
gM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	sB = base.B2i32(base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM))
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM) {
		goto gP
	}
	n1 = float64(0)
gQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = n1
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM) {
		goto D
	}
	goto az
gP:
	n1 = float64(1)
	goto gQ
gN:
	n2 = float64(0)
	goto gO
bQ:
	iD = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iD
	n4 = *(*float64)(unsafe.Add(a, uint32(U)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = n4
	if iD != 7 {
		goto bo
	}
	if base.I32_trunc_sat_f64_u(n4) != 0 {
		goto bo
	}
	goto aA
gF:
	if b6&255 == 0 {
		goto aA
	}
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = EE
	sG = Fn2518(m, b+928)
	a = m.M
	if sG == 0 {
		goto aA
	}
	goto bQ
fO:
	if eF == 6 {
		goto gR
	}
	n5 = float64(0)
gS:
	n6 = n5
	goto fT
fQ:
	sP = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aq = *(*int64)(unsafe.Add(a, uint32(eG+sP)))
	if aq == 0 {
		iG = 0
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = iG
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = iG
		goto y
	}
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = aq
		goto y
	}
	if aq&4398046511104 != 0 {
		Fn2513(m, n+32, aq)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = int64(uint64(aq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aq))
	goto y
fS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = 4665051914793123840
	goto bJ
fR:
	EV = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = EW
	Fn1314(m, n+32, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 195
	Vu = *(*float64)(unsafe.Add(a, uint32(n)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vu))
	goto bJ
gR:
	n5 = float64(1)
	goto gS
fW:
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		eJ = 0
		goto gT
	}
	n7 = float64(4.294967296e+09)
	dx = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), n7)), aY)
	if base.F64_lt(dx, float64(0)) != 0 {
		goto gU
	}
	n8 = dx
gV:
	eJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n8))
gT:
	eK = eJ
	goto fX
gU:
	n8 = base.F64_add(dx, n7)
	goto gV
bp:
	Jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = Jk
	Fn2643(m, b+11328, b+7536, 87856, 1435184)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = j2
	Jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = Jo
	Fn118(m, b+11328, b+7520, b+7504)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	Jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = Jp
	Jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = Jq
	Fn2643(m, b+11328, b+7488, 87976, 1435760)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c8
	Jr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Js = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = Js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = Jr
	Fn383(m, b+8848, l1, b+7472, b+7456)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if uR == 0 {
		goto ee
	}
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = Jw
	Fn1562(m, b+11328, b+7440, 67544, b+7424, 1435832, 1)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = JA
	Fn2643(m, b+11328, b+7408, 87904, 1435904)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j4
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = JC
	Fn2643(m, b+11328, b+7392, 67600, 1435976)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = j6
	JD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = JD
	JE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = JE
	Fn2643(m, b+11328, b+7376, 110656, 1436048)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bH
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	be = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j8
	ft = *(*int32)(unsafe.Add(a, _consts[67]))
	W = ft + l1
	JF = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = JF
	V5 = *(*float64)(unsafe.Add(a, uint32(W)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = V5
	cn = base.I32_wrap_i64(bH)
	if cn != 33 {
		goto gW
	}
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = JH
	uW = 0
	uX = m.G0
	z = uX - 48
	m.G0 = z
	fu = *(*int32)(unsafe.Add(a, _consts[67]))
	V6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	co = fu + base.I32_trunc_sat_f64_u(V6)
	uY = *(*int32)(unsafe.Add(a, uint32(co)))
	if uY == uW {
		goto gX
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if uZ != 0 {
		goto gY
	}
gX:
	j9 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = j9
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = j9
E:
	kb = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kb
	JI = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = JI
	fv = base.I32_wrap_i64(kb)
	if fv == 33 {
		goto gZ
	}
	if fv != 6 {
		goto g0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = 4665034322607079424
bR:
	m.G0 = z + 48
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = JM
	u1 = Fn2624(m, b+7344, 7576, 6)
	a = m.M
	oP = base.F64_convert_i32_s(u1)
g1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = oP
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = JN
	kc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kc
	V8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(V8, float64(0)) != 0 {
		goto g2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	V9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bH&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(V9) != 0))
g2:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = da
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = JO
	if 1 < uint64(da+-1) {
		goto g3
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	oR = float64(0)
	if base.F64_gt(oQ, oR)|base.F64_lt(oQ, oR) == 1 {
		goto bS
	}
aB:
	JW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = JX
	Fn2643(m, b+11328, b+7264, 110672, 1436120)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = db
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ke
	bo = base.I32_wrap_i64(db)
	if bo != 33 {
		goto g4
	}
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = JZ
	u5 = 0
	u6 = m.G0
	A = u6 - 48
	m.G0 = A
	fw = *(*int32)(unsafe.Add(a, _consts[67]))
	Wb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	cp = fw + base.I32_trunc_sat_f64_u(Wb)
	u7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if u7 == u5 {
		goto g5
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if u8 != 0 {
		goto g6
	}
g5:
	kf = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = kf
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = kf
F:
	kh = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kh
	J0 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = J0
	fx = base.I32_wrap_i64(kh)
	if fx == 33 {
		goto g7
	}
	if fx != 6 {
		goto g8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = 4665034322607079424
bT:
	m.G0 = A + 48
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = J4
	va = Fn2624(m, b+7232, 7560, 8)
	a = m.M
	bO = base.F64_convert_i32_s(va)
g9:
	ki = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ki
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bO
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = J5
	oT = float64(0)
	if base.F64_gt(bO, oT)|base.F64_lt(bO, oT) != 0 {
		goto ha
	}
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = J7
	Fn2643(m, b+11328, b+7216, 107944, 1436192)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kj
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = J8
	fy = base.I32_wrap_i64(kj)
	if fy != 33 {
		goto hb
	}
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Ka
	vc = 0
	vd = m.G0
	B = vd - 48
	m.G0 = B
	fz = *(*int32)(unsafe.Add(a, _consts[67]))
	Wd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	cq = fz + base.I32_trunc_sat_f64_u(Wd)
	ve = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ve == vc {
		goto hc
	}
	vf = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if vf != 0 {
		goto hd
	}
hc:
	kk = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = kk
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = kk
G:
	km = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = km
	Kb = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = Kb
	fA = base.I32_wrap_i64(km)
	if fA == 33 {
		goto he
	}
	if fA != 6 {
		goto hf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 4665034322607079424
bU:
	m.G0 = B + 48
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = Ke
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = Kf
	vh = Fn2624(m, b+7184, 7560, 8)
	a = m.M
	oV = base.F64_convert_i32_s(vh)
hg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oV
	kn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kn
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Kg
ha:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bJ
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bJ
	if 1 < uint64(bJ+-1) {
		goto hh
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	oX = float64(0)
	if base.F64_gt(oW, oX)|base.F64_lt(oW, oX) != 1 {
		goto aC
	}
bV:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dc
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = KH
	if 1 < uint64(dc+-1) {
		goto hi
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	oZ = float64(0)
	if base.F64_gt(oY, oZ)|base.F64_lt(oY, oZ) != 1 {
		goto aD
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	*(*int64)(unsafe.Add(a, uint32(W)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	Wk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	vC = 2
	*(*uint8)(unsafe.Add(a, uint32(ft+base.I32_trunc_sat_f64_u(Wk))+2576)) = uint8(vC)
	K3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = K4
	Fn2643(m, b+11328, b+6896, 87936, 1436408)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kD
	vE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if vE == 0 {
		goto ed
	}
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = K8
	Fn1562(m, b+11328, b+6880, 97256, b+6864, 1436480, 1)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = Lb
	Lc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Li
	Fn633(m, b+11328, l1, b+6848, b+6832, b+6816, b+6800)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2560)))
	dC = *(*float64)(unsafe.Add(a, uint32(W)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.I64_extend_i32_u(ct) & 255
	if 1 < uint32((ct+-1)&255) {
		goto hj
	}
	o7 = float64(0)
	if base.F64_gt(dC, o7)|base.F64_lt(dC, o7) == 1 {
		goto bW
	}
aE:
	Ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = Lm
	Fn2643(m, b+11328, b+6752, 87936, 1436552)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = kG
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if kJ != 1 {
		goto hk
	}
	if kI != 1 {
		goto b
	}
	if base.F64_eq(o9, pa) != 0 {
		goto aF
	}
b:
	if bo != 33 {
		goto hl
	}
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = LJ
	vS = 0
	vT = m.G0
	E = vT - 48
	m.G0 = E
	fT = *(*int32)(unsafe.Add(a, _consts[67]))
	Wp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	cv = fT + base.I32_trunc_sat_f64_u(Wp)
	vU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if vU == vS {
		goto hm
	}
	vV = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if vV != 0 {
		goto hn
	}
hm:
	kU = 0
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = kU
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = kU
H:
	kW = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = kW
	LK = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = LK
	fU = base.I32_wrap_i64(kW)
	if fU == 33 {
		goto ho
	}
	if fU != 6 {
		goto hp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 4665034322607079424
bX:
	m.G0 = E + 48
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = LO
	vX = Fn2624(m, b+6064, 7560, 8)
	a = m.M
	ph = base.F64_convert_i32_s(vX)
hq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ph
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = LP
	kX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kX
	Wr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(Wr, float64(0)) != 0 {
		goto hr
	}
	LQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = LX
	Fn128(m, b+11328, l1, b+6048, b+6032, b+6016, b+6000)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	LY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = LZ
	Fn2643(m, b+11328, b+5984, 87936, 1436768)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = de
hr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = be
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2576)))
	Ws = *(*float64)(unsafe.Add(a, uint32(W)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ws
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(cw) & 255
	if 1 < uint32((cw+-1)&255) {
		goto hs
	}
	pi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	pj = float64(0)
	if base.F64_gt(pi, pj)|base.F64_lt(pi, pj) != 1 {
		goto aG
	}
bY:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dg
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Mk
	if 1 < uint64(dg+-1) {
		goto ht
	}
	pk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	pl = float64(0)
	if base.F64_gt(pk, pl)|base.F64_lt(pk, pl) != 1 {
		goto aH
	}
bZ:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = di
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = Mx
	if 1 < uint64(di+-1) {
		goto hu
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	pq = float64(0)
	if base.F64_gt(pp, pq)|base.F64_lt(pp, pq) == 1 {
		goto b0
	}
	goto aj
eu:
	n9 = base.F64_convert_i32_u(base.B2i32(2 < uint32(b8&-5)) & base.B2i32(b8&-129 != 67))
	goto ez
ew:
	s6 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(eM+s6)))
	if ar == 0 {
		iS = 0
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = iS
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = iS
		goto q
	}
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = ar
		goto q
	}
	if ar&4398046511104 != 0 {
		Fn2513(m, o+32, ar)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = int64(uint64(ar)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ar))
	goto q
ey:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = 4665051914793123840
	goto bq
ex:
	Fu = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Fv
	Fn1314(m, o+32, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 195
	Vz = *(*float64)(unsafe.Add(a, uint32(o)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vz))
	goto bq
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2992)))
	VC = *(*float64)(unsafe.Add(a, uint32(V)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = VC
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = bG
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = FE
	Fn1713(m, b+9216, b+4256, b+4240, b+4224)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto ao
eB:
	if cW == 0 {
		goto ao
	}
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = FB
	s8 = Fn2518(m, b+4272)
	a = m.M
	if s8 == 0 {
		goto ao
	}
	goto br
eC:
	if bm == 6 {
		goto hv
	}
	oc = float64(0)
hw:
	bN = oc
	goto eH
eE:
	tf = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	as = *(*int64)(unsafe.Add(a, uint32(eO+tf)))
	if as == 0 {
		iY = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = iY
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = iY
		goto r
	}
	if !(18444492273895866367 < uint64(as)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = as
		goto r
	}
	if as&4398046511104 != 0 {
		Fn2513(m, p+32, as)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(as)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(as))
	goto r
eG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 4665051914793123840
	goto bs
eF:
	FK = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = FL
	Fn1314(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 195
	VE = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VE))
	goto bs
hv:
	oc = float64(1)
	goto hw
eJ:
	if eQ == 6 {
		goto hx
	}
	oe = float64(0)
hy:
	of = oe
	goto eO
eL:
	tm = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	at = *(*int64)(unsafe.Add(a, uint32(eR+tm)))
	if at == 0 {
		i3 = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = i3
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = i3
		goto s
	}
	if !(18444492273895866367 < uint64(at)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = at
		goto s
	}
	if at&4398046511104 != 0 {
		Fn2513(m, q+32, at)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(at)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(at))
	goto s
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = 4665051914793123840
	goto bt
eM:
	FV = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = FW
	Fn1314(m, q+32, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 195
	VG = *(*float64)(unsafe.Add(a, uint32(q)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VG))
	goto bt
hx:
	oe = float64(1)
	goto hy
eP:
	eT = base.I32_wrap_i64(i6)
	eU = base.I32_wrap_i64(cY)
	if eU&-129 != 67 {
		goto hz
	}
	if eT&-129 == 67 {
		F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = F5
		F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = F6
		F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		*(*int64)(unsafe.Add(a, uint32(b)+4080)) = F7
		F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		*(*int64)(unsafe.Add(a, uint32(b)+4088)) = F8
		tp = Fn2625(m, b+4096, b+4080)
		a = m.M
		ba = base.B2i32(tp == 0)
		goto ap
	}
hz:
	if eU != eT {
		ba = 1
		goto ap
	}
	ba = base.B2i32(base.I32_trunc_sat_f64_u(oh) != base.I32_trunc_sat_f64_u(og))
	goto ap
aq:
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Gd
	Fn2643(m, b+11328, b+4048, 110872, 1432520)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i7
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ge
	eV = base.I32_wrap_i64(i7)
	if eV != 33 {
		goto hA
	}
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Gg
	ts = 0
	tt = m.G0
	r = tt - 48
	m.G0 = r
	eW = *(*int32)(unsafe.Add(a, _consts[67]))
	VH = *(*float64)(unsafe.Add(a, uint32(b+4032)))
	cc = eW + base.I32_trunc_sat_f64_u(VH)
	tu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if tu == ts {
		goto hB
	}
	tv = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if tv != 0 {
		goto hC
	}
hB:
	i8 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = i8
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = i8
I:
	ja = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ja
	Gh = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Gh
	eX = base.I32_wrap_i64(ja)
	if eX == 33 {
		goto hD
	}
	if eX != 6 {
		goto hE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 4665034322607079424
b1:
	m.G0 = r + 48
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Gl
	tx = Fn2624(m, b+4016, 7560, 8)
	a = m.M
	eY = base.B2i32(tx == 0)
hF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(eY)
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Gm
	jb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jb
	VJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(VJ, float64(0)) != 0 {
		goto hG
	}
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Go
	Fn2643(m, b+11328, b+4000, 110912, 1432592)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jc
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Gp
	eZ = base.I32_wrap_i64(jc)
	if eZ != 33 {
		goto hH
	}
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Gr
	tz = 0
	tA = m.G0
	s = tA - 48
	m.G0 = s
	e0 = *(*int32)(unsafe.Add(a, _consts[67]))
	VK = *(*float64)(unsafe.Add(a, uint32(b+3984)))
	cd = e0 + base.I32_trunc_sat_f64_u(VK)
	tB = *(*int32)(unsafe.Add(a, uint32(cd)))
	if tB == tz {
		goto hI
	}
	tC = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if tC != 0 {
		goto hJ
	}
hI:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = jd
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = jd
J:
	jf = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jf
	Gs = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = Gs
	e1 = base.I32_wrap_i64(jf)
	if e1 == 33 {
		goto hK
	}
	if e1 != 6 {
		goto hL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4665034322607079424
b2:
	m.G0 = s + 48
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = Gv
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Gw
	tE = Fn2624(m, b+3968, 7560, 8)
	a = m.M
	e2 = base.B2i32(tE == 0)
hM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(e2)
	jg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jg
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Gx
hG:
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Gz
	goto bu
eQ:
	if cZ == 0 {
		goto aq
	}
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Gb
	tq = Fn2518(m, b+4064)
	a = m.M
	if tq != 0 {
		goto bu
	}
	goto aq
hA:
	eY = base.B2i32(eV != 6)
	goto hF
hC:
	tw = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	au = *(*int64)(unsafe.Add(a, uint32(eW+tw)))
	if au == 0 {
		i9 = 0
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = i9
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = i9
		goto I
	}
	if !(18444492273895866367 < uint64(au)) {
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = au
		goto I
	}
	if au&4398046511104 != 0 {
		Fn2513(m, r+32, au)
		a = m.M
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = int64(uint64(au)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(au))
	goto I
hE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 4665051914793123840
	goto b1
hD:
	Gi = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Gj
	Fn1314(m, r+32, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = 195
	VI = *(*float64)(unsafe.Add(a, uint32(r)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VI))
	goto b1
hH:
	e2 = base.B2i32(eZ != 6)
	goto hM
hJ:
	tD = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	av = *(*int64)(unsafe.Add(a, uint32(e0+tD)))
	if av == 0 {
		je = 0
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = je
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = je
		goto J
	}
	if !(18444492273895866367 < uint64(av)) {
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = av
		goto J
	}
	if av&4398046511104 != 0 {
		Fn2513(m, s+32, av)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = int64(uint64(av)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(av))
	goto J
hL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 4665051914793123840
	goto b2
hK:
	Gt = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Gu
	Fn1314(m, s+32, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = 195
	VL = *(*float64)(unsafe.Add(a, uint32(s)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VL))
	goto b2
ar:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c1
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = GD
	if 1 < uint64(c1+-1) {
		goto hN
	}
	om = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	on = float64(0)
	if base.F64_gt(om, on)|base.F64_lt(om, on) != 1 {
		goto aI
	}
b3:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c2
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = GK
	if 1 < uint64(c2+-1) {
		goto hO
	}
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	or = float64(0)
	if base.F64_gt(oq, or)|base.F64_lt(oq, or) == 1 {
		goto b4
	}
	goto f
eR:
	if c0 == 0 {
		goto ar
	}
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = GC
	tF = Fn2518(m, b+3952)
	a = m.M
	if tF != 0 {
		goto f
	}
	goto ar
aI:
	oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if ji != 1 {
		goto hP
	}
	bn = base.B2i32(jh != 1) | base.F64_ne(oo, op)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(bn)
	goto b3
hN:
	if c1 == 0 {
		goto aI
	}
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = GF
	tG = Fn2518(m, b+3936)
	a = m.M
	if tG != 0 {
		goto b3
	}
	goto aI
hP:
	e3 = base.I32_wrap_i64(jh)
	e4 = base.I32_wrap_i64(ji)
	if e4&-129 != 67 {
		goto hQ
	}
	if e3&-129 == 67 {
		GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		*(*int64)(unsafe.Add(a, uint32(b)+3928)) = GG
		GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		*(*int64)(unsafe.Add(a, uint32(b)+3920)) = GH
		GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+3904)) = GI
		GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+3912)) = GJ
		tH = Fn2625(m, b+3920, b+3904)
		a = m.M
		bn = base.B2i32(tH == 0)
		goto aJ
	}
hQ:
	if e4 != e3 {
		bn = 1
		goto aJ
	}
	bn = base.B2i32(base.I32_trunc_sat_f64_u(oo) != base.I32_trunc_sat_f64_u(op))
	goto aJ
b4:
	GN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	GS = *(*int64)(unsafe.Add(a, uint32(l5)))
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = GT
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = GU
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = GS
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = GR
	Fn130(m, b+11328, l1, b+3872, b+3856, b+3840, b+3824)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto f
hO:
	if c2 == 0 {
		goto f
	}
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = GM
	tI = Fn2518(m, b+3888)
	a = m.M
	if tI == 0 {
		goto f
	}
	goto b4
bv:
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = jl
	ot = *(*float64)(unsafe.Add(a, uint32(V)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ot
	if jl != 7 {
		goto bn
	}
	if base.I32_trunc_sat_f64_u(ot) != 0 {
		goto bn
	}
	goto as
eS:
	if ce&255 == 0 {
		goto as
	}
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Hd
	tP = Fn2518(m, b+3696)
	a = m.M
	if tP == 0 {
		goto as
	}
	goto bv
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2576)))
	dz = *(*float64)(unsafe.Add(a, uint32(V)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.I64_extend_i32_u(cf) & 255
	if 1 < uint32((cf+-1)&255) {
		goto hR
	}
	ow = float64(0)
	if base.F64_gt(dz, ow)|base.F64_lt(dz, ow) == 1 {
		goto c
	}
	goto Z
eT:
	e5 = base.I32_wrap_i64(jo)
	e6 = base.I32_wrap_i64(jp)
	if e6&-129 != 67 {
		goto hS
	}
	if e5&-129 == 67 {
		goto hT
	}
hS:
	if e6 != e5 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ou) == base.I32_trunc_sat_f64_u(ov) {
		goto at
	}
	goto c
hT:
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Hh
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Hj
	tR = Fn2625(m, b+3648, b+3632)
	a = m.M
	if tR == 0 {
		goto c
	}
	goto at
hR:
	if cf&255 == 0 {
		goto Z
	}
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Hl
	tS = Fn2518(m, b+3616)
	a = m.M
	if tS == 0 {
		goto Z
	}
	goto c
eU:
	if bm == 6 {
		goto hU
	}
	ox = float64(0)
hV:
	oy = ox
	goto eZ
eW:
	tX = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aw = *(*int64)(unsafe.Add(a, uint32(e7+tX)))
	if aw == 0 {
		jr = 0
		*(*int64)(unsafe.Add(a, uint32(t)+40)) = jr
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = jr
		goto t
	}
	if !(18444492273895866367 < uint64(aw)) {
		*(*int64)(unsafe.Add(a, uint32(t)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = aw
		goto t
	}
	if aw&4398046511104 != 0 {
		Fn2513(m, t+32, aw)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = int64(uint64(aw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aw))
	goto t
eY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 4665051914793123840
	goto bw
eX:
	Hp = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Hq
	Fn1314(m, t+32, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 195
	VO = *(*float64)(unsafe.Add(a, uint32(t)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VO))
	goto bw
hU:
	ox = float64(1)
	goto hV
au:
	HG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	HJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = HL
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = HJ
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = HI
	HM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = HM
	HN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = HT
	Fn129(m, b+9152, l1, b+3344, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	goto bx
e1:
	if ch&255 == 0 {
		goto au
	}
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = HF
	t1 = Fn2518(m, b+3360)
	a = m.M
	if t1 != 0 {
		goto bx
	}
	goto au
by:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c6
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = HX
	if 1 < uint64(c6+-1) {
		goto hW
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	oE = float64(0)
	if base.F64_gt(oD, oE)|base.F64_lt(oD, oE) != 1 {
		goto aK
	}
b5:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = In
	if 1 < uint64(c7+-1) {
		goto hX
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	oG = float64(0)
	if base.F64_gt(oF, oG)|base.F64_lt(oF, oG) != 1 {
		goto aL
	}
b6:
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = I1
	Fn2643(m, b+11328, b+2896, 99008, 1434392)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jR
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = I2
	fn = base.I32_wrap_i64(jR)
	if fn != 33 {
		goto hY
	}
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = I4
	uD = 0
	uE = m.G0
	y = uE - 48
	m.G0 = y
	fo = *(*int32)(unsafe.Add(a, _consts[67]))
	V2 = *(*float64)(unsafe.Add(a, uint32(b+2880)))
	cm = fo + base.I32_trunc_sat_f64_u(V2)
	uF = *(*int32)(unsafe.Add(a, uint32(cm)))
	if uF == uD {
		goto hZ
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if uG != 0 {
		goto h0
	}
hZ:
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = jS
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = jS
K:
	jU = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jU
	I5 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = I5
	fp = base.I32_wrap_i64(jU)
	if fp == 33 {
		goto h1
	}
	if fp != 6 {
		goto h2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = 4665034322607079424
b7:
	m.G0 = y + 48
	I8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = I9
	uI = Fn2624(m, b+2864, 7560, 8)
	a = m.M
	oM = base.F64_convert_i32_s(uI)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oM
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ja
	jV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jV
	V4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(V4, float64(0)) != 0 {
		goto aa
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uJ == 0 {
		goto ef
	}
	jW = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = jW
	jX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = jX
	Jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Jc
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jX
	Fn1170(m, b+11328, b+2848, b+2832, -1554927784)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jY
	Jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Jd
	if jY == 1 {
		fq = b + 8784
		goto h4
	}
	Je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Jf
	Fn1032(m, b+8496, b+2816)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	fq = b + 8496
h4:
	aZ = *(*float64)(unsafe.Add(a, uint32(fq)))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto h5
	}
	fs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
h6:
	jZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = jZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = base.F64_convert_i32_s(fs | 4194308)
	Jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Jg
	Jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Ji
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jZ
	Fn1562(m, b+11328, b+2800, 32800, b+2784, 1434464, 1)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = j0
	goto aa
e2:
	if c5 == 0 {
		goto ab
	}
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = HW
	t3 = Fn2518(m, b+3232)
	a = m.M
	if t3 == 0 {
		goto ab
	}
	goto by
aK:
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = H1
	Fn2643(m, b+11328, b+3200, 110704, 1433960)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ju
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H2
	e9 = base.I32_wrap_i64(ju)
	if e9 != 33 {
		goto h7
	}
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = H4
	t6 = 0
	t7 = m.G0
	u = t7 - 48
	m.G0 = u
	fa = *(*int32)(unsafe.Add(a, _consts[67]))
	VR = *(*float64)(unsafe.Add(a, uint32(b+3184)))
	ci = fa + base.I32_trunc_sat_f64_u(VR)
	t8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if t8 == t6 {
		goto h8
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if t9 != 0 {
		goto h9
	}
h8:
	jv = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = jv
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = jv
L:
	jx = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jx
	H5 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = H5
	fb = base.I32_wrap_i64(jx)
	if fb == 33 {
		goto ia
	}
	if fb != 6 {
		goto ib
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = 4665034322607079424
b8:
	m.G0 = u + 48
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = H9
	ub = Fn2624(m, b+3168, 7560, 8)
	a = m.M
	fc = base.B2i32(ub == 0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(fc)
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ia
	jy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jy
	VT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.F64_eq(VT, float64(0)) != 0 {
		goto id
	}
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Ic
	Fn2643(m, b+9056, b+3152, 110736, 1434032)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if fd != 33 {
		goto ie
	}
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Ie
	ud = 0
	ue = m.G0
	v = ue - 48
	m.G0 = v
	fe = *(*int32)(unsafe.Add(a, _consts[67]))
	VU = *(*float64)(unsafe.Add(a, uint32(b+3136)))
	cj = fe + base.I32_trunc_sat_f64_u(VU)
	uf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uf == ud {
		goto ig
	}
	ug = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ug != 0 {
		goto ih
	}
ig:
	jz = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = jz
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = jz
M:
	jB = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jB
	If = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = If
	ff = base.I32_wrap_i64(jB)
	if ff == 33 {
		goto ii
	}
	if ff != 6 {
		goto ij
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 4665034322607079424
b9:
	m.G0 = v + 48
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Ii
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Ij
	ui = Fn2624(m, b+3120, 7560, 8)
	a = m.M
	fg = base.B2i32(ui == 0)
ik:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(fg)
	jC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jC
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ik
id:
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Im
	goto b5
hW:
	if c6 == 0 {
		goto aK
	}
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = HZ
	t4 = Fn2518(m, b+3216)
	a = m.M
	if t4 != 0 {
		goto b5
	}
	goto aK
h7:
	fc = base.B2i32(e9 != 6)
	goto ic
h9:
	ua = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ax = *(*int64)(unsafe.Add(a, uint32(fa+ua)))
	if ax == 0 {
		jw = 0
		*(*int64)(unsafe.Add(a, uint32(u)+40)) = jw
		*(*int64)(unsafe.Add(a, uint32(u)+32)) = jw
		goto L
	}
	if !(18444492273895866367 < uint64(ax)) {
		*(*int64)(unsafe.Add(a, uint32(u)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(u)+32)) = ax
		goto L
	}
	if ax&4398046511104 != 0 {
		Fn2513(m, u+32, ax)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = int64(uint64(ax)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ax))
	goto L
ib:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = 4665051914793123840
	goto b8
ia:
	H6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = H7
	Fn1314(m, u+32, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = 195
	VS = *(*float64)(unsafe.Add(a, uint32(u)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VS))
	goto b8
ie:
	fg = base.B2i32(fd != 6)
	goto ik
ih:
	uh = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ay = *(*int64)(unsafe.Add(a, uint32(fe+uh)))
	if ay == 0 {
		jA = 0
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = jA
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = jA
		goto M
	}
	if !(18444492273895866367 < uint64(ay)) {
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = ay
		goto M
	}
	if ay&4398046511104 != 0 {
		Fn2513(m, v+32, ay)
		a = m.M
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = int64(uint64(ay)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ay))
	goto M
ij:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 4665051914793123840
	goto b9
ii:
	Ig = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Ih
	Fn1314(m, v+32, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 195
	VV = *(*float64)(unsafe.Add(a, uint32(v)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VV))
	goto b9
aL:
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Ir
	Fn2643(m, b+11328, b+3088, 110736, 1434104)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jD
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Is
	fh = base.I32_wrap_i64(jD)
	if fh != 33 {
		goto il
	}
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Iu
	ul = 0
	um = m.G0
	w = um - 48
	m.G0 = w
	fi = *(*int32)(unsafe.Add(a, _consts[67]))
	VW = *(*float64)(unsafe.Add(a, uint32(b+3072)))
	ck = fi + base.I32_trunc_sat_f64_u(VW)
	un = *(*int32)(unsafe.Add(a, uint32(ck)))
	if un == ul {
		goto im
	}
	uo = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uo != 0 {
		goto in
	}
im:
	jE = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = jE
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = jE
N:
	jG = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jG
	Iv = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = Iv
	fj = base.I32_wrap_i64(jG)
	if fj == 33 {
		goto io
	}
	if fj != 6 {
		goto ip
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = 4665034322607079424
ca:
	m.G0 = w + 48
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Iz
	uq = Fn2624(m, b+3056, 7560, 8)
	a = m.M
	oI = base.F64_convert_i32_s(uq)
iq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oI
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = IA
	jH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jH
	VY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(VY, float64(0)) != 0 {
		goto ir
	}
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = IC
	Fn2643(m, b+11328, b+3040, 110736, 1434176)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jI
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = IE
	Fn1724(m, b+11328, b+3024, b+3008)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = IG
ir:
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = II
	Fn2643(m, b+11328, b+2992, 110704, 1434248)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jK
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = IJ
	fk = base.I32_wrap_i64(jK)
	if fk != 33 {
		goto is
	}
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = IL
	uu = 0
	uv = m.G0
	x = uv - 48
	m.G0 = x
	fl = *(*int32)(unsafe.Add(a, _consts[67]))
	VZ = *(*float64)(unsafe.Add(a, uint32(b+2976)))
	cl = fl + base.I32_trunc_sat_f64_u(VZ)
	uw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uw == uu {
		goto it
	}
	ux = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if ux != 0 {
		goto iu
	}
it:
	jL = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = jL
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = jL
O:
	jN = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = jN
	IM = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = IM
	fm = base.I32_wrap_i64(jN)
	if fm == 33 {
		goto iv
	}
	if fm != 6 {
		goto iw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = 4665034322607079424
cb:
	m.G0 = x + 48
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = IQ
	uz = Fn2624(m, b+2960, 7560, 8)
	a = m.M
	oK = base.F64_convert_i32_s(uz)
ix:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oK
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = IR
	jO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jO
	V1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if base.F64_eq(V1, float64(0)) != 0 {
		goto iy
	}
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = IT
	Fn2643(m, b+11328, b+2944, 110704, 1434320)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jP
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = IV
	Fn1724(m, b+11328, b+2928, b+2912)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = IX
iy:
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = IZ
	goto b6
hX:
	if c7 == 0 {
		goto aL
	}
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Ip
	uj = Fn2518(m, b+3104)
	a = m.M
	if uj != 0 {
		goto b6
	}
	goto aL
il:
	if fh == 6 {
		goto iz
	}
	oH = float64(0)
iA:
	oI = oH
	goto iq
in:
	up = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	az = *(*int64)(unsafe.Add(a, uint32(fi+up)))
	if az == 0 {
		jF = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = jF
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = jF
		goto N
	}
	if !(18444492273895866367 < uint64(az)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = az
		goto N
	}
	if az&4398046511104 != 0 {
		Fn2513(m, w+32, az)
		a = m.M
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(az)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(az))
	goto N
ip:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = 4665051914793123840
	goto ca
io:
	Iw = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Ix
	Fn1314(m, w+32, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 195
	VX = *(*float64)(unsafe.Add(a, uint32(w)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VX))
	goto ca
iz:
	oH = float64(1)
	goto iA
is:
	if fk == 6 {
		goto iB
	}
	oJ = float64(0)
iC:
	oK = oJ
	goto ix
iu:
	uy = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(fl+uy)))
	if aA == 0 {
		jM = 0
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = jM
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = jM
		goto O
	}
	if !(18444492273895866367 < uint64(aA)) {
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = aA
		goto O
	}
	if aA&4398046511104 != 0 {
		Fn2513(m, x+32, aA)
		a = m.M
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = int64(uint64(aA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aA))
	goto O
iw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = 4665051914793123840
	goto cb
iv:
	IN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = IO
	Fn1314(m, x+32, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 195
	V0 = *(*float64)(unsafe.Add(a, uint32(x)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V0))
	goto cb
iB:
	oJ = float64(1)
	goto iC
hY:
	if fn == 6 {
		goto iD
	}
	oL = float64(0)
iE:
	oM = oL
	goto h3
h0:
	uH = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(fo+uH)))
	if aB == 0 {
		jT = 0
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = jT
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = jT
		goto K
	}
	if !(18444492273895866367 < uint64(aB)) {
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = aB
		goto K
	}
	if aB&4398046511104 != 0 {
		Fn2513(m, y+32, aB)
		a = m.M
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	goto K
h2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = 4665051914793123840
	goto b7
h1:
	I6 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = I7
	Fn1314(m, y+32, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = 195
	V3 = *(*float64)(unsafe.Add(a, uint32(y)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V3))
	goto b7
iD:
	oL = float64(1)
	goto iE
h5:
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		fr = 0
		goto iF
	}
	oN = float64(4.294967296e+09)
	dA = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), oN)), aZ)
	if base.F64_lt(dA, float64(0)) != 0 {
		goto iG
	}
	oO = dA
iH:
	fr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oO))
iF:
	fs = fr
	goto h6
iG:
	oO = base.F64_add(dA, oN)
	goto iH
gW:
	oP = base.F64_convert_i32_u(base.B2i32(2 < uint32(cn&-5)) & base.B2i32(cn&-129 != 67))
	goto g1
gY:
	u0 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(fu+u0)))
	if aC == 0 {
		ka = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = ka
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = ka
		goto E
	}
	if !(18444492273895866367 < uint64(aC)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = aC
		goto E
	}
	if aC&4398046511104 != 0 {
		Fn2513(m, z+32, aC)
		a = m.M
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto E
g0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = 4665051914793123840
	goto bR
gZ:
	JJ = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = JK
	Fn1314(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 195
	V7 = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V7))
	goto bR
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = be
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2992)))
	Wa = *(*float64)(unsafe.Add(a, uint32(W)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Wa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kd
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = bI
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = JT
	Fn1713(m, b+11328, b+7312, b+7296, b+7280)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = JV
	goto aB
g3:
	if da == 0 {
		goto aB
	}
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = JQ
	u2 = Fn2518(m, b+7328)
	a = m.M
	if u2 == 0 {
		goto aB
	}
	goto bS
g4:
	if bo == 6 {
		goto iI
	}
	oS = float64(0)
iJ:
	bO = oS
	goto g9
g6:
	u9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(fw+u9)))
	if aD == 0 {
		kg = 0
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = kg
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = kg
		goto F
	}
	if !(18444492273895866367 < uint64(aD)) {
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = aD
		goto F
	}
	if aD&4398046511104 != 0 {
		Fn2513(m, A+32, aD)
		a = m.M
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto F
g8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = 4665051914793123840
	goto bT
g7:
	J1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = J1
	J2 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = J2
	Fn1314(m, A+32, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 195
	Wc = *(*float64)(unsafe.Add(a, uint32(A)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wc))
	goto bT
iI:
	oS = float64(1)
	goto iJ
hb:
	if fy == 6 {
		goto iK
	}
	oU = float64(0)
iL:
	oV = oU
	goto hg
hd:
	vg = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(fz+vg)))
	if aE == 0 {
		kl = 0
		*(*int64)(unsafe.Add(a, uint32(B)+40)) = kl
		*(*int64)(unsafe.Add(a, uint32(B)+32)) = kl
		goto G
	}
	if !(18444492273895866367 < uint64(aE)) {
		*(*int64)(unsafe.Add(a, uint32(B)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(B)+32)) = aE
		goto G
	}
	if aE&4398046511104 != 0 {
		Fn2513(m, B+32, aE)
		a = m.M
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = int64(uint64(aE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aE))
	goto G
hf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 4665051914793123840
	goto bU
he:
	Kc = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = Kd
	Fn1314(m, B+32, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = 195
	We = *(*float64)(unsafe.Add(a, uint32(B)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(We))
	goto bU
iK:
	oU = float64(1)
	goto iL
aC:
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Kk
	Fn2643(m, b+11328, b+7152, 110872, 1436264)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kp
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Kl
	fB = base.I32_wrap_i64(kp)
	if fB != 33 {
		goto iM
	}
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = Kn
	vk = 0
	vl = m.G0
	C = vl - 48
	m.G0 = C
	fC = *(*int32)(unsafe.Add(a, _consts[67]))
	Wf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	cr = fC + base.I32_trunc_sat_f64_u(Wf)
	vm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if vm == vk {
		goto iN
	}
	vn = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if vn != 0 {
		goto iO
	}
iN:
	kq = 0
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = kq
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = kq
P:
	ks = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ks
	Ko = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = Ko
	fD = base.I32_wrap_i64(ks)
	if fD == 33 {
		goto iP
	}
	if fD != 6 {
		goto iQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = 4665034322607079424
cc:
	m.G0 = C + 48
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = Ks
	vp = Fn2624(m, b+7120, 7560, 8)
	a = m.M
	fE = base.B2i32(vp == 0)
iR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(fE)
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Kt
	kt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kt
	Wh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_eq(Wh, float64(0)) != 0 {
		goto iS
	}
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = Kv
	Fn2643(m, b+11328, b+7104, 110912, 1436336)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ku
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Kw
	fF = base.I32_wrap_i64(ku)
	if fF != 33 {
		goto iT
	}
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = Ky
	vr = 0
	vs = m.G0
	D = vs - 48
	m.G0 = D
	fG = *(*int32)(unsafe.Add(a, _consts[67]))
	Wi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[400])))
	cs = fG + base.I32_trunc_sat_f64_u(Wi)
	vt = *(*int32)(unsafe.Add(a, uint32(cs)))
	if vt == vr {
		goto iU
	}
	vu = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if vu != 0 {
		goto iV
	}
iU:
	kv = 0
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = kv
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = kv
Q:
	kx = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = kx
	Kz = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = Kz
	fH = base.I32_wrap_i64(kx)
	if fH == 33 {
		goto iW
	}
	if fH != 6 {
		goto iX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = 4665034322607079424
cd:
	m.G0 = D + 48
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = KD
	vw = Fn2624(m, b+7072, 7560, 8)
	a = m.M
	fI = base.B2i32(vw == 0)
iY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(fI)
	ky = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ky
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = KE
iS:
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = KG
	goto bV
hh:
	if bJ == 0 {
		goto aC
	}
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Ki
	vi = Fn2518(m, b+7168)
	a = m.M
	if vi != 0 {
		goto bV
	}
	goto aC
iM:
	fE = base.B2i32(fB != 6)
	goto iR
iO:
	vo = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aF = *(*int64)(unsafe.Add(a, uint32(fC+vo)))
	if aF == 0 {
		kr = 0
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = kr
		*(*int64)(unsafe.Add(a, uint32(C)+32)) = kr
		goto P
	}
	if !(18444492273895866367 < uint64(aF)) {
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(C)+32)) = aF
		goto P
	}
	if aF&4398046511104 != 0 {
		Fn2513(m, C+32, aF)
		a = m.M
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = int64(uint64(aF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aF))
	goto P
iQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = 4665051914793123840
	goto cc
iP:
	Kp = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = Kq
	Fn1314(m, C+32, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = 195
	Wg = *(*float64)(unsafe.Add(a, uint32(C)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wg))
	goto cc
iT:
	fI = base.B2i32(fF != 6)
	goto iY
iV:
	vv = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(fG+vv)))
	if aG == 0 {
		kw = 0
		*(*int64)(unsafe.Add(a, uint32(D)+40)) = kw
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = kw
		goto Q
	}
	if !(18444492273895866367 < uint64(aG)) {
		*(*int64)(unsafe.Add(a, uint32(D)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = aG
		goto Q
	}
	if aG&4398046511104 != 0 {
		Fn2513(m, D+32, aG)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = int64(uint64(aG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aG))
	goto Q
iX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = 4665051914793123840
	goto cd
iW:
	KA = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = KB
	Fn1314(m, D+32, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = 195
	Wj = *(*float64)(unsafe.Add(a, uint32(D)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wj))
	goto cd
aD:
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if kA != 1 {
		goto iZ
	}
	bp = base.B2i32(kz != 1) | base.F64_ne(o0, o1)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	dB = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dB
	o2 = float64(0)
	if base.F64_gt(dB, o2)|base.F64_lt(dB, o2) != 0 {
		goto i0
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if kC != 1 {
		goto i1
	}
	bq = base.B2i32(kB != 1) | base.F64_ne(o3, o4)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(bq)
i0:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dd
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = KS
	if 1 < uint64(dd+-1) {
		goto i2
	}
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	o6 = float64(0)
	if base.F64_gt(o5, o6)|base.F64_lt(o5, o6) == 1 {
		goto ce
	}
	goto g
hi:
	if dc == 0 {
		goto aD
	}
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = KJ
	vx = Fn2518(m, b+7056)
	a = m.M
	if vx != 0 {
		goto g
	}
	goto aD
iZ:
	fJ = base.I32_wrap_i64(kz)
	fK = base.I32_wrap_i64(kA)
	if fK&-129 != 67 {
		goto i3
	}
	if fJ&-129 == 67 {
		KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = KK
		KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = KL
		KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = KM
		KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = KN
		vy = Fn2625(m, b+7040, b+7024)
		a = m.M
		bp = base.B2i32(vy == 0)
		goto aM
	}
i3:
	if fK != fJ {
		bp = 1
		goto aM
	}
	bp = base.B2i32(base.I32_trunc_sat_f64_u(o0) != base.I32_trunc_sat_f64_u(o1))
	goto aM
i1:
	fL = base.I32_wrap_i64(kB)
	fM = base.I32_wrap_i64(kC)
	if fM&-129 != 67 {
		goto i4
	}
	if fL&-129 == 67 {
		KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = KO
		KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = KP
		KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = KQ
		KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = KR
		vz = Fn2625(m, b+7008, b+6992)
		a = m.M
		bq = base.B2i32(vz == 0)
		goto aN
	}
i4:
	if fM != fL {
		bq = 1
		goto aN
	}
	bq = base.B2i32(base.I32_trunc_sat_f64_u(o3) != base.I32_trunc_sat_f64_u(o4))
	goto aN
ce:
	KV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	K0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = K2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = K0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = KZ
	Fn130(m, b+11328, l1, b+6960, b+6944, b+6928, b+6912)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	goto g
i2:
	if dd == 0 {
		goto g
	}
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = KU
	vA = Fn2518(m, b+6976)
	a = m.M
	if vA == 0 {
		goto g
	}
	goto ce
bW:
	kF = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = kF
	o8 = *(*float64)(unsafe.Add(a, uint32(W)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o8
	if kF != 7 {
		goto bm
	}
	if base.I32_trunc_sat_f64_u(o8) != 0 {
		goto bm
	}
	goto aE
hj:
	if ct&255 == 0 {
		goto aE
	}
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Lk
	vH = Fn2518(m, b+6784)
	a = m.M
	if vH == 0 {
		goto aE
	}
	goto bW
aF:
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	pc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if kL != 1 {
		goto i5
	}
	if kK != 1 {
		goto b
	}
	if base.F64_eq(pb, pc) != 0 {
		goto aO
	}
	goto b
hk:
	fN = base.I32_wrap_i64(kI)
	fO = base.I32_wrap_i64(kJ)
	if fO&-129 != 67 {
		goto i6
	}
	if fN&-129 == 67 {
		goto i7
	}
i6:
	if fO != fN {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o9) == base.I32_trunc_sat_f64_u(pa) {
		goto aF
	}
	goto b
i7:
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = Lq
	vJ = Fn2625(m, b+6736, b+6720)
	a = m.M
	if vJ == 0 {
		goto b
	}
	goto aF
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2576)))
	dD = *(*float64)(unsafe.Add(a, uint32(W)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.I64_extend_i32_u(cu) & 255
	if 1 < uint32((cu+-1)&255) {
		goto i8
	}
	pd = float64(0)
	if base.F64_gt(dD, pd)|base.F64_lt(dD, pd) != 1 {
		goto aP
	}
	goto b
i5:
	fP = base.I32_wrap_i64(kK)
	fQ = base.I32_wrap_i64(kL)
	if fQ&-129 != 67 {
		goto i9
	}
	if fP&-129 == 67 {
		goto ja
	}
i9:
	if fQ != fP {
		goto b
	}
	if base.I32_trunc_sat_f64_u(pb) == base.I32_trunc_sat_f64_u(pc) {
		goto aO
	}
	goto b
ja:
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = Lu
	vK = Fn2625(m, b+6704, b+6688)
	a = m.M
	if vK == 0 {
		goto b
	}
	goto aO
aP:
	if cT != 7 {
		goto jb
	}
	if bl == 0 {
		goto e
	}
jb:
	Lx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = Ly
	Fn2643(m, b+11328, b+6656, 87920, 1436624)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kN
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = kO
	kP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = kM
	vN = m.G0
	Z = vN - 32
	m.G0 = Z
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	if kQ != 1 {
		goto jc
	}
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	Wl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	Wm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	br = base.B2i32(Lz == 1) & base.F64_eq(Wl, Wm)
aQ:
	m.G0 = Z + 32
	if br != 0 {
		goto e
	}
	LE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = LF
	Fn2643(m, b+11328, b+6608, 87920, 1436696)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = kR
	Fn110(m, b+11328, l1, b+6592)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if 1 < uint64(kT+-1) {
		goto jd
	}
	pe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	pf = float64(0)
	if base.F64_gt(pe, pf)|base.F64_lt(pe, pf) == 1 {
		goto b
	}
	goto e
i8:
	if cu&255 == 0 {
		goto aP
	}
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = Lw
	vL = Fn2518(m, b+6672)
	a = m.M
	if vL != 0 {
		goto b
	}
	goto aP
jc:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
	fS = base.I32_wrap_i64(kQ)
	if fS&-129 != 67 {
		goto je
	}
	if fR&-129 == 67 {
		LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = LA
		LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = LB
		LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
		*(*int64)(unsafe.Add(a, uint32(Z))) = LC
		LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444])))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = LD
		vO = Fn2625(m, Z+16, Z)
		a = m.M
		br = vO
		goto aQ
	}
je:
	if fS != fR {
		br = 0
		goto aQ
	}
	Wn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	Wo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	br = base.B2i32(base.I32_trunc_sat_f64_u(Wn) == base.I32_trunc_sat_f64_u(Wo))
	goto aQ
jd:
	if kT == 0 {
		goto e
	}
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = LH
	vR = Fn2518(m, b+6576)
	a = m.M
	if vR == 0 {
		goto e
	}
	goto b
hl:
	if bo == 6 {
		goto jf
	}
	pg = float64(0)
jg:
	ph = pg
	goto hq
hn:
	vW = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(fT+vW)))
	if aH == 0 {
		kV = 0
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = kV
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = kV
		goto H
	}
	if !(18444492273895866367 < uint64(aH)) {
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = aH
		goto H
	}
	if aH&4398046511104 != 0 {
		Fn2513(m, E+32, aH)
		a = m.M
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto H
hp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 4665051914793123840
	goto bX
ho:
	LL = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = LM
	Fn1314(m, E+32, E)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 195
	Wq = *(*float64)(unsafe.Add(a, uint32(E)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wq))
	goto bX
jf:
	pg = float64(1)
	goto jg
aG:
	L3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = L5
	L6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = Mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = L7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = L6
	Mc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Mj
	Fn129(m, b+9152, l1, b+5952, b+5936, b+5920, b+5904, b+5888, b+5872, b+5856)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	goto bY
hs:
	if cw&255 == 0 {
		goto aG
	}
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = L2
	v0 = Fn2518(m, b+5968)
	a = m.M
	if v0 != 0 {
		goto bY
	}
	goto aG
aH:
	if cT == 7 {
		goto jh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4607182418800017408
ji:
	Mn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Mo
	Fn2643(m, b+11328, b+5824, 87920, 1436840)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Mp
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	Wt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(kY) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Wt) != 0))
jj:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dh
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Mq
	if 1 < uint64(dh+-1) {
		goto jk
	}
	pn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	po = float64(0)
	if base.F64_gt(pn, po)|base.F64_lt(pn, po) == 1 {
		goto cf
	}
aR:
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Mw
	goto bZ
ht:
	if dg == 0 {
		goto aH
	}
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Mm
	v2 = Fn2518(m, b+5840)
	a = m.M
	if v2 != 0 {
		goto bZ
	}
	goto aH
jh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	if bl != 0 {
		goto jl
	}
	pm = float64(0)
jm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pm
	if bl == 0 {
		goto jj
	}
	goto ji
jl:
	pm = float64(1)
	goto jm
cf:
	Mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = Mu
	Fn2643(m, b+11328, b+5792, 87920, 1436912)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = kZ
	Fn110(m, b+9104, l1, b+5776)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	goto aR
jk:
	if dh == 0 {
		goto aR
	}
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = Ms
	v4 = Fn2518(m, b+5808)
	a = m.M
	if v4 == 0 {
		goto aR
	}
	goto cf
b0:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dj
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = MA
	if 1 < uint64(dj+-1) {
		goto jn
	}
	pr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	ps = float64(0)
	if base.F64_gt(pr, ps)|base.F64_lt(pr, ps) != 1 {
		goto aS
	}
cg:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dk
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = M1
	if 1 < uint64(dk+-1) {
		goto jo
	}
	pt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	pu = float64(0)
	if base.F64_gt(pt, pu)|base.F64_lt(pt, pu) != 1 {
		goto aT
	}
ch:
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = NN
	Fn2643(m, b+11328, b+5328, 99032, 1437416)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lp
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = NO
	f9 = base.I32_wrap_i64(lp)
	if f9 != 33 {
		goto jp
	}
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = NQ
	wH = 0
	wI = m.G0
	J = wI - 48
	m.G0 = J
	ga = *(*int32)(unsafe.Add(a, _consts[67]))
	WF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	cB = ga + base.I32_trunc_sat_f64_u(WF)
	wJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if wJ == wH {
		goto jq
	}
	wK = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if wK != 0 {
		goto jr
	}
jq:
	lq = 0
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = lq
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = lq
R:
	ls = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ls
	NR = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = NR
	gb = base.I32_wrap_i64(ls)
	if gb == 33 {
		goto js
	}
	if gb != 6 {
		goto jt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = 4665034322607079424
ci:
	m.G0 = J + 48
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = NV
	wM = Fn2624(m, b+5296, 7560, 8)
	a = m.M
	pA = base.F64_convert_i32_s(wM)
ju:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pA
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = NW
	lt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lt
	WH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(WH, float64(0)) != 0 {
		goto jv
	}
	wN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if wN == 0 {
		goto ec
	}
	lu = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = lu
	lv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = lv
	NX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = NY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = lv
	Fn1170(m, b+11328, b+5280, b+5264, -1554927784)
	a = m.M
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lw
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = NZ
	if lw == 1 {
		gc = b + 8784
		goto jw
	}
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = N1
	Fn1032(m, b+8496, b+5248)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	gc = b + 8496
jw:
	a0 = *(*float64)(unsafe.Add(a, uint32(gc)))
	if base.F64_lt(base.F64_abs(a0), float64(9.223372036854776e+18)) == 0 {
		goto jx
	}
	ge = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
jy:
	lx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = lx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = base.F64_convert_i32_s(ge | 4)
	N2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = N4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = lx
	Fn1562(m, b+11328, b+5232, 32800, b+5216, 1437488, 1)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ly
jv:
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = N6
	Fn2643(m, b+11328, b+5200, 107944, 1437560)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lA
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = N7
	gf = base.I32_wrap_i64(lA)
	if gf != 33 {
		goto jz
	}
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = N9
	wS = 0
	wT = m.G0
	K = wT - 48
	m.G0 = K
	gg = *(*int32)(unsafe.Add(a, _consts[67]))
	WI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	cC = gg + base.I32_trunc_sat_f64_u(WI)
	wU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if wU == wS {
		goto jA
	}
	wV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if wV != 0 {
		goto jB
	}
jA:
	lB = 0
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = lB
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = lB
S:
	lD = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = lD
	Oa = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = Oa
	gh = base.I32_wrap_i64(lD)
	if gh == 33 {
		goto jC
	}
	if gh != 6 {
		goto jD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = 4665034322607079424
cj:
	m.G0 = K + 48
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = Oe
	wX = Fn2624(m, b+5168, 7560, 8)
	a = m.M
	pE = base.F64_convert_i32_s(wX)
jE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pE
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Of
	lE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lE
	gi = b + 8992
	WK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.F64_eq(WK, float64(0)) != 0 {
		bw = gi
		goto ai
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if wY == 0 {
		goto eb
	}
	lF = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = lF
	lG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = lG
	Og = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = Oh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = lG
	Fn1170(m, b+11328, b+5152, b+5136, -1554927784)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lH
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Oi
	if lH == 1 {
		gj = b + 8784
		goto jF
	}
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = Ok
	Fn1032(m, b+11328, b+5120)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	gj = b + 11328
jF:
	a1 = *(*float64)(unsafe.Add(a, uint32(gj)))
	if base.F64_lt(base.F64_abs(a1), float64(9.223372036854776e+18)) == 0 {
		goto jG
	}
	gl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
jH:
	lI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = lI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = base.F64_convert_i32_s(gl | 1024)
	Ol = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = On
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = lI
	Fn1562(m, b+8976, b+5104, 32800, b+5088, 1437632, 1)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Op
	bw = gi
	goto ai
hu:
	if di == 0 {
		goto aj
	}
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = Mz
	v7 = Fn2518(m, b+5760)
	a = m.M
	if v7 == 0 {
		goto aj
	}
	goto b0
aS:
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = ME
	Fn2643(m, b+11328, b+5728, 111032, 1436984)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = k1
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = MF
	fV = base.I32_wrap_i64(k1)
	if fV != 33 {
		goto jI
	}
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = MH
	wa = 0
	wb = m.G0
	F = wb - 48
	m.G0 = F
	fW = *(*int32)(unsafe.Add(a, _consts[67]))
	Wu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	cx = fW + base.I32_trunc_sat_f64_u(Wu)
	wc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if wc == wa {
		goto jJ
	}
	wd = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if wd != 0 {
		goto jK
	}
jJ:
	k2 = 0
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = k2
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = k2
T:
	k4 = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = k4
	MI = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = MI
	fX = base.I32_wrap_i64(k4)
	if fX == 33 {
		goto jL
	}
	if fX != 6 {
		goto jM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = 4665034322607079424
ck:
	m.G0 = F + 48
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = MM
	wf = Fn2624(m, b+5696, 7560, 8)
	a = m.M
	fY = base.B2i32(wf == 0)
jN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(fY)
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MN
	k5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = k5
	Ww = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(Ww, float64(0)) != 0 {
		goto jO
	}
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = MP
	Fn2643(m, b+11328, b+5680, 111064, 1437056)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = k6
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MQ
	fZ = base.I32_wrap_i64(k6)
	if fZ != 33 {
		goto jP
	}
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = MS
	wh = 0
	wi = m.G0
	G = wi - 48
	m.G0 = G
	f0 = *(*int32)(unsafe.Add(a, _consts[67]))
	Wx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	cy = f0 + base.I32_trunc_sat_f64_u(Wx)
	wj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if wj == wh {
		goto jQ
	}
	wk = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if wk != 0 {
		goto jR
	}
jQ:
	k7 = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = k7
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = k7
U:
	k9 = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = k9
	MT = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = MT
	f1 = base.I32_wrap_i64(k9)
	if f1 == 33 {
		goto jS
	}
	if f1 != 6 {
		goto jT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = 4665034322607079424
cl:
	m.G0 = G + 48
	MW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = MX
	wm = Fn2624(m, b+5648, 7560, 8)
	a = m.M
	f2 = base.B2i32(wm == 0)
jU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(f2)
	la = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = la
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MY
jO:
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = M0
	goto cg
jn:
	if dj == 0 {
		goto aS
	}
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = MC
	v8 = Fn2518(m, b+5744)
	a = m.M
	if v8 != 0 {
		goto cg
	}
	goto aS
jI:
	fY = base.B2i32(fV != 6)
	goto jN
jK:
	we = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(fW+we)))
	if aI == 0 {
		k3 = 0
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = k3
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = k3
		goto T
	}
	if !(18444492273895866367 < uint64(aI)) {
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = aI
		goto T
	}
	if aI&4398046511104 != 0 {
		Fn2513(m, F+32, aI)
		a = m.M
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(F)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto T
jM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = 4665051914793123840
	goto ck
jL:
	MJ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = MK
	Fn1314(m, F+32, F)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = 195
	Wv = *(*float64)(unsafe.Add(a, uint32(F)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wv))
	goto ck
jP:
	f2 = base.B2i32(fZ != 6)
	goto jU
jR:
	wl = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(f0+wl)))
	if aJ == 0 {
		k8 = 0
		*(*int64)(unsafe.Add(a, uint32(G)+40)) = k8
		*(*int64)(unsafe.Add(a, uint32(G)+32)) = k8
		goto U
	}
	if !(18444492273895866367 < uint64(aJ)) {
		*(*int64)(unsafe.Add(a, uint32(G)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(G)+32)) = aJ
		goto U
	}
	if aJ&4398046511104 != 0 {
		Fn2513(m, G+32, aJ)
		a = m.M
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto U
jT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = 4665051914793123840
	goto cl
jS:
	MU = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = MV
	Fn1314(m, G+32, G)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 195
	Wy = *(*float64)(unsafe.Add(a, uint32(G)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wy))
	goto cl
aT:
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = M5
	Fn2643(m, b+11328, b+5616, 111064, 1437128)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lb
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = M6
	f3 = base.I32_wrap_i64(lb)
	if f3 != 33 {
		goto jV
	}
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = M8
	wp = 0
	wq = m.G0
	H = wq - 48
	m.G0 = H
	f4 = *(*int32)(unsafe.Add(a, _consts[67]))
	Wz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	cz = f4 + base.I32_trunc_sat_f64_u(Wz)
	wr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if wr == wp {
		goto jW
	}
	ws = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if ws != 0 {
		goto jX
	}
jW:
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = lc
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = lc
V:
	le = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = le
	M9 = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = M9
	f5 = base.I32_wrap_i64(le)
	if f5 == 33 {
		goto jY
	}
	if f5 != 6 {
		goto jZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 4665034322607079424
cm:
	m.G0 = H + 48
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = Nd
	wu = Fn2624(m, b+5584, 7560, 8)
	a = m.M
	pw = base.F64_convert_i32_s(wu)
j0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pw
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ne
	lf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lf
	WB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(WB, float64(0)) != 0 {
		goto j1
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = lg
	Fn2643(m, b+11328, b+5568, 111064, 1437200)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dl
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = Ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = dl
	Nh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Nm
	Fn2470(m, b+11328, b+5552, b+5536, b+5520, b+5504, b+5488)
	a = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = No
j1:
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Nq
	Fn2643(m, b+11328, b+5472, 111032, 1437272)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = li
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Nr
	f6 = base.I32_wrap_i64(li)
	if f6 != 33 {
		goto j2
	}
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = Nt
	wy = 0
	wz = m.G0
	I = wz - 48
	m.G0 = I
	f7 = *(*int32)(unsafe.Add(a, _consts[67]))
	WC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	cA = f7 + base.I32_trunc_sat_f64_u(WC)
	wA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if wA == wy {
		goto j3
	}
	wB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if wB != 0 {
		goto j4
	}
j3:
	lj = 0
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = lj
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = lj
W:
	ll = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ll
	Nu = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = Nu
	f8 = base.I32_wrap_i64(ll)
	if f8 == 33 {
		goto j5
	}
	if f8 != 6 {
		goto j6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = 4665034322607079424
cn:
	m.G0 = I + 48
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Ny
	wD = Fn2624(m, b+5440, 7560, 8)
	a = m.M
	py = base.F64_convert_i32_s(wD)
j7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = py
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Nz
	lm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lm
	WE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.F64_eq(WE, float64(0)) != 0 {
		goto j8
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = ln
	Fn2643(m, b+11328, b+5424, 111032, 1437344)
	a = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dn
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = NB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = dn
	NC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = NH
	Fn2470(m, b+11328, b+5408, b+5392, b+5376, b+5360, b+5344)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = NJ
j8:
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NL
	goto ch
jo:
	if dk == 0 {
		goto aT
	}
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = M3
	wn = Fn2518(m, b+5632)
	a = m.M
	if wn != 0 {
		goto ch
	}
	goto aT
jV:
	if f3 == 6 {
		goto j9
	}
	pv = float64(0)
ka:
	pw = pv
	goto j0
jX:
	wt = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(f4+wt)))
	if aK == 0 {
		ld = 0
		*(*int64)(unsafe.Add(a, uint32(H)+40)) = ld
		*(*int64)(unsafe.Add(a, uint32(H)+32)) = ld
		goto V
	}
	if !(18444492273895866367 < uint64(aK)) {
		*(*int64)(unsafe.Add(a, uint32(H)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(H)+32)) = aK
		goto V
	}
	if aK&4398046511104 != 0 {
		Fn2513(m, H+32, aK)
		a = m.M
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto V
jZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 4665051914793123840
	goto cm
jY:
	Na = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = Nb
	Fn1314(m, H+32, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = 195
	WA = *(*float64)(unsafe.Add(a, uint32(H)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WA))
	goto cm
j9:
	pv = float64(1)
	goto ka
j2:
	if f6 == 6 {
		goto kb
	}
	px = float64(0)
kc:
	py = px
	goto j7
j4:
	wC = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(f7+wC)))
	if aL == 0 {
		lk = 0
		*(*int64)(unsafe.Add(a, uint32(I)+40)) = lk
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = lk
		goto W
	}
	if !(18444492273895866367 < uint64(aL)) {
		*(*int64)(unsafe.Add(a, uint32(I)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = aL
		goto W
	}
	if aL&4398046511104 != 0 {
		Fn2513(m, I+32, aL)
		a = m.M
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto W
j6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = 4665051914793123840
	goto cn
j5:
	Nv = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = Nw
	Fn1314(m, I+32, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 195
	WD = *(*float64)(unsafe.Add(a, uint32(I)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WD))
	goto cn
kb:
	px = float64(1)
	goto kc
jp:
	if f9 == 6 {
		goto kd
	}
	pz = float64(0)
ke:
	pA = pz
	goto ju
jr:
	wL = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(ga+wL)))
	if aM == 0 {
		lr = 0
		*(*int64)(unsafe.Add(a, uint32(J)+40)) = lr
		*(*int64)(unsafe.Add(a, uint32(J)+32)) = lr
		goto R
	}
	if !(18444492273895866367 < uint64(aM)) {
		*(*int64)(unsafe.Add(a, uint32(J)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(J)+32)) = aM
		goto R
	}
	if aM&4398046511104 != 0 {
		Fn2513(m, J+32, aM)
		a = m.M
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto R
jt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = 4665051914793123840
	goto ci
js:
	NS = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = NT
	Fn1314(m, J+32, J)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 195
	WG = *(*float64)(unsafe.Add(a, uint32(J)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WG))
	goto ci
kd:
	pz = float64(1)
	goto ke
jx:
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		gd = 0
		goto kf
	}
	pB = float64(4.294967296e+09)
	dE = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), pB)), a0)
	if base.F64_lt(dE, float64(0)) != 0 {
		goto kg
	}
	pC = dE
kh:
	gd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pC))
kf:
	ge = gd
	goto jy
kg:
	pC = base.F64_add(dE, pB)
	goto kh
jz:
	if gf == 6 {
		goto ki
	}
	pD = float64(0)
kj:
	pE = pD
	goto jE
jB:
	wW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(gg+wW)))
	if aN == 0 {
		lC = 0
		*(*int64)(unsafe.Add(a, uint32(K)+40)) = lC
		*(*int64)(unsafe.Add(a, uint32(K)+32)) = lC
		goto S
	}
	if !(18444492273895866367 < uint64(aN)) {
		*(*int64)(unsafe.Add(a, uint32(K)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(K)+32)) = aN
		goto S
	}
	if aN&4398046511104 != 0 {
		Fn2513(m, K+32, aN)
		a = m.M
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(K)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto S
jD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = 4665051914793123840
	goto cj
jC:
	Ob = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = Oc
	Fn1314(m, K+32, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 195
	WJ = *(*float64)(unsafe.Add(a, uint32(K)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WJ))
	goto cj
ki:
	pD = float64(1)
	goto kj
jG:
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		gk = 0
		goto kk
	}
	pF = float64(4.294967296e+09)
	dF = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), pF)), a1)
	if base.F64_lt(dF, float64(0)) != 0 {
		goto kl
	}
	pG = dF
km:
	gk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pG))
kk:
	gl = gk
	goto jH
kl:
	pG = base.F64_add(dF, pF)
	goto km
dR:
	gq = base.B2i32(gm != 6)
	goto dW
dT:
	xt = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(gn+xt)))
	if aO == 0 {
		lL = 0
		*(*int64)(unsafe.Add(a, uint32(L)+40)) = lL
		*(*int64)(unsafe.Add(a, uint32(L)+32)) = lL
		goto o
	}
	if !(18444492273895866367 < uint64(aO)) {
		*(*int64)(unsafe.Add(a, uint32(L)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(L)+32)) = aO
		goto o
	}
	if aO&4398046511104 != 0 {
		Fn2513(m, L+32, aO)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(L)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto o
dV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4665051914793123840
	goto be
dU:
	OC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(L))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = OD
	Fn1314(m, L+32, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 195
	WM = *(*float64)(unsafe.Add(a, uint32(L)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WM))
	goto be
dY:
	gr = base.I32_wrap_i64(dp)
	gs = base.I32_wrap_i64(lO)
	if gs&-129 != 67 {
		goto kn
	}
	if gr&-129 == 67 {
		OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = OM
		ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = ON
		OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = OO
		OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = OP
		xw = Fn2625(m, b+5008, b+4992)
		a = m.M
		bs = xw
		goto bf
	}
kn:
	if gs != gr {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
		goto bg
	}
	bs = base.B2i32(base.I32_trunc_sat_f64_u(pI) == base.I32_trunc_sat_f64_u(pJ))
	goto bf
dZ:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	gu = base.I32_wrap_i64(lR)
	if gu&-129 != 67 {
		goto ko
	}
	if gt&-129 == 67 {
		OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = OX
		OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = OY
		OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
		*(*int64)(unsafe.Add(a, uint32(aa))) = OZ
		O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = O0
		xz = Fn2625(m, aa+16, aa)
		a = m.M
		bt = xz
		goto ak
	}
ko:
	if gu != gt {
		bt = 0
		goto ak
	}
	WP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	WQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	bt = base.B2i32(base.I32_trunc_sat_f64_u(WP) == base.I32_trunc_sat_f64_u(WQ))
	goto ak
al:
	xB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xB == 0 {
		goto dQ
	}
	lS = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = lS
	lT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = lT
	O6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = O7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = lT
	Fn1170(m, b+11328, b+4912, b+4896, -1554927784)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lU
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = O8
	if lU == 1 {
		gv = b + 8784
		goto kp
	}
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = Pa
	Fn1032(m, b+8496, b+4880)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	gv = b + 8496
kp:
	a2 = *(*float64)(unsafe.Add(a, uint32(gv)))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto kq
	}
	gx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
kr:
	lV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = lV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = base.F64_convert_i32_s(gx | 4)
	Pb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = Pd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = lV
	Fn1562(m, b+11328, b+4864, 32800, b+4848, 1437920, 1)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lW
	goto bh
d0:
	if dq == 0 {
		goto al
	}
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = O5
	xA = Fn2518(m, b+4928)
	a = m.M
	if xA != 0 {
		goto bh
	}
	goto al
kq:
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		gw = 0
		goto ks
	}
	pM = float64(4.294967296e+09)
	dH = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), pM)), a2)
	if base.F64_lt(dH, float64(0)) != 0 {
		goto kt
	}
	pN = dH
ku:
	gw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pN))
ks:
	gx = gw
	goto kr
kt:
	pN = base.F64_add(dH, pM)
	goto ku
d1:
	gB = base.B2i32(gy != 6)
	goto d6
d3:
	xK = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(gz+xK)))
	if aP == 0 {
		l7 = 0
		*(*int64)(unsafe.Add(a, uint32(N)+40)) = l7
		*(*int64)(unsafe.Add(a, uint32(N)+32)) = l7
		goto p
	}
	if !(18444492273895866367 < uint64(aP)) {
		*(*int64)(unsafe.Add(a, uint32(N)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(N)+32)) = aP
		goto p
	}
	if aP&4398046511104 != 0 {
		Fn2513(m, N+32, aP)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(N)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto p
d5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 4665051914793123840
	goto bi
d4:
	Pk = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(N))) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = Pl
	Fn1314(m, N+32, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 195
	WS = *(*float64)(unsafe.Add(a, uint32(N)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WS))
	goto bi
d8:
	gC = base.I32_wrap_i64(dr)
	gD = base.I32_wrap_i64(ma)
	if gD&-129 != 67 {
		goto kv
	}
	if gC&-129 == 67 {
		Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Pu
		Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Pv
		Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = Pw
		Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = Px
		xN = Fn2625(m, b+4768, b+4752)
		a = m.M
		bu = xN
		goto bj
	}
kv:
	if gD != gC {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 0
		goto bk
	}
	bu = base.B2i32(base.I32_trunc_sat_f64_u(pP) == base.I32_trunc_sat_f64_u(pQ))
	goto bj
d9:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	gF = base.I32_wrap_i64(mb)
	if gF&-129 != 67 {
		goto kw
	}
	if gE&-129 == 67 {
		PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = PH
		PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = PI
		PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
		*(*int64)(unsafe.Add(a, uint32(ab))) = PJ
		PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = PK
		xQ = Fn2625(m, ab+16, ab)
		a = m.M
		bv = xQ
		goto am
	}
kw:
	if gF != gE {
		bv = 0
		goto am
	}
	WV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	WW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	bv = base.B2i32(base.I32_trunc_sat_f64_u(WV) == base.I32_trunc_sat_f64_u(WW))
	goto am
an:
	xS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xS == 0 {
		goto dP
	}
	mc = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = mc
	md = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = md
	PQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = PR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = md
	Fn1170(m, b+11328, b+4672, b+4656, -1554927784)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = me
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = PS
	if me == 1 {
		gG = b + 8784
		goto kx
	}
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = PU
	Fn1032(m, b+8496, b+4640)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	gG = b + 8496
kx:
	a3 = *(*float64)(unsafe.Add(a, uint32(gG)))
	if base.F64_lt(base.F64_abs(a3), float64(9.223372036854776e+18)) == 0 {
		goto ky
	}
	gI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
kz:
	mf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = mf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = base.F64_convert_i32_s(gI | 1024)
	PV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = PX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = mf
	Fn1562(m, b+11328, b+4624, 32800, b+4608, 1438208, 1)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = mg
	goto bl
ea:
	if ds == 0 {
		goto an
	}
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = PP
	xR = Fn2518(m, b+4688)
	a = m.M
	if xR != 0 {
		goto bl
	}
	goto an
ky:
	if 9218868437227405311 < base.I64_reinterpret_f64(a3)&9223372036854775807 {
		gH = 0
		goto kA
	}
	pT = float64(4.294967296e+09)
	dJ = base.F64_copysign(base.F64_sub(a3, base.F64_mul(base.F64_trunc(base.F64_mul(a3, float64(2.3283064365386963e-10))), pT)), a3)
	if base.F64_lt(dJ, float64(0)) != 0 {
		goto kB
	}
	pU = dJ
kC:
	gH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pU))
kA:
	gI = gH
	goto kz
kB:
	pU = base.F64_add(dJ, pT)
	goto kC
do:
	gM = base.B2i32(gJ != 6)
	goto dt
dq:
	yi = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(gK+yi)))
	if aQ == 0 {
		mm = 0
		*(*int64)(unsafe.Add(a, uint32(O)+40)) = mm
		*(*int64)(unsafe.Add(a, uint32(O)+32)) = mm
		goto m
	}
	if !(18444492273895866367 < uint64(aQ)) {
		*(*int64)(unsafe.Add(a, uint32(O)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(O)+32)) = aQ
		goto m
	}
	if aQ&4398046511104 != 0 {
		Fn2513(m, O+32, aQ)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(O)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto m
ds:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4665051914793123840
	goto ba
dr:
	QA = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = QB
	Fn1314(m, O+32, O)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	WY = *(*float64)(unsafe.Add(a, uint32(O)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WY))
	goto ba
dv:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	gO = base.I32_wrap_i64(mr)
	if gO&-129 != 67 {
		goto kD
	}
	if gN&-129 == 67 {
		QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
		*(*int64)(unsafe.Add(a, uint32(ac)+24)) = QM
		QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = QN
		QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
		*(*int64)(unsafe.Add(a, uint32(ac))) = QO
		QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = QP
		ym = Fn2625(m, ac+16, ac)
		a = m.M
		bb = ym
		goto ac
	}
kD:
	if gO != gN {
		bb = 0
		goto ac
	}
	W1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	W2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	bb = base.B2i32(base.I32_trunc_sat_f64_u(W1) == base.I32_trunc_sat_f64_u(W2))
	goto ac
dx:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	gQ = base.I32_wrap_i64(mu)
	if gQ&-129 != 67 {
		goto kE
	}
	if gP&-129 == 67 {
		QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = QX
		QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = QY
		QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
		*(*int64)(unsafe.Add(a, uint32(ad))) = QZ
		Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = Q0
		yp = Fn2625(m, ad+16, ad)
		a = m.M
		bx = yp
		goto ad
	}
kE:
	if gQ != gP {
		bx = 0
		goto ad
	}
	W5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	W6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	bx = base.B2i32(base.I32_trunc_sat_f64_u(W5) == base.I32_trunc_sat_f64_u(W6))
	goto ad
kF:
	Fn2532(m, 42, 67560)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kG:
	Fn2532(m, 42, 67560)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	yr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if yr == 0 {
		goto kG
	}
	mv = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = mv
	mw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = mw
	Q6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = Q7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = mw
	Fn1170(m, b+11328, b+6400, b+6384, -1554927784)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = mx
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Q8
	if mx == 1 {
		gR = b + 8784
		goto kH
	}
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = Ra
	Fn1032(m, b+8496, b+6368)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	gR = b + 8496
kH:
	a4 = *(*float64)(unsafe.Add(a, uint32(gR)))
	if base.F64_lt(base.F64_abs(a4), float64(9.223372036854776e+18)) == 0 {
		goto kI
	}
	gT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
kJ:
	my = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = my
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_s(gT | 4)
	Rb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Rd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = my
	Fn1562(m, b+11328, b+6352, 32800, b+6336, 1438856, 1)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mz
	goto bb
dy:
	if dt == 0 {
		goto ae
	}
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = Q5
	yq = Fn2518(m, b+6416)
	a = m.M
	if yq != 0 {
		goto bb
	}
	goto ae
kI:
	if 9218868437227405311 < base.I64_reinterpret_f64(a4)&9223372036854775807 {
		gS = 0
		goto kK
	}
	pY = float64(4.294967296e+09)
	dL = base.F64_copysign(base.F64_sub(a4, base.F64_mul(base.F64_trunc(base.F64_mul(a4, float64(2.3283064365386963e-10))), pY)), a4)
	if base.F64_lt(dL, float64(0)) != 0 {
		goto kL
	}
	pZ = dL
kM:
	gS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pZ))
kK:
	gT = gS
	goto kJ
kL:
	pZ = base.F64_add(dL, pY)
	goto kM
dz:
	gX = base.B2i32(gU != 6)
	goto dE
dB:
	yA = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(gV+yA)))
	if aR == 0 {
		mD = 0
		*(*int64)(unsafe.Add(a, uint32(P)+40)) = mD
		*(*int64)(unsafe.Add(a, uint32(P)+32)) = mD
		goto n
	}
	if !(18444492273895866367 < uint64(aR)) {
		*(*int64)(unsafe.Add(a, uint32(P)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(P)+32)) = aR
		goto n
	}
	if aR&4398046511104 != 0 {
		Fn2513(m, P+32, aR)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(P)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto n
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 4665051914793123840
	goto bc
dC:
	Rk = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(P))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = Rl
	Fn1314(m, P+32, P)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 195
	W8 = *(*float64)(unsafe.Add(a, uint32(P)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W8))
	goto bc
dG:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	gZ = base.I32_wrap_i64(mI)
	if gZ&-129 != 67 {
		goto kN
	}
	if gY&-129 == 67 {
		Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
		*(*int64)(unsafe.Add(a, uint32(ae)+24)) = Rw
		Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
		*(*int64)(unsafe.Add(a, uint32(ae)+16)) = Rx
		Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
		*(*int64)(unsafe.Add(a, uint32(ae))) = Ry
		Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = Rz
		yE = Fn2625(m, ae+16, ae)
		a = m.M
		bc = yE
		goto af
	}
kN:
	if gZ != gY {
		bc = 0
		goto af
	}
	Xb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	Xc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	bc = base.B2i32(base.I32_trunc_sat_f64_u(Xb) == base.I32_trunc_sat_f64_u(Xc))
	goto af
dI:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	g1 = base.I32_wrap_i64(mL)
	if g1&-129 != 67 {
		goto kO
	}
	if g0&-129 == 67 {
		RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
		*(*int64)(unsafe.Add(a, uint32(af)+24)) = RH
		RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
		*(*int64)(unsafe.Add(a, uint32(af)+16)) = RI
		RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
		*(*int64)(unsafe.Add(a, uint32(af))) = RJ
		RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = RK
		yH = Fn2625(m, af+16, af)
		a = m.M
		by = yH
		goto ag
	}
kO:
	if g1 != g0 {
		by = 0
		goto ag
	}
	Xf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	Xg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	by = base.B2i32(base.I32_trunc_sat_f64_u(Xf) == base.I32_trunc_sat_f64_u(Xg))
	goto ag
ah:
	yJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if yJ == 0 {
		goto kF
	}
	mM = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = mM
	mN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = mN
	RQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = RR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = mN
	Fn1170(m, b+11328, b+6160, b+6144, -1554927784)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = mO
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = RS
	if mO == 1 {
		g2 = b + 8784
		goto kP
	}
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = RU
	Fn1032(m, b+8496, b+6128)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	g2 = b + 8496
kP:
	a5 = *(*float64)(unsafe.Add(a, uint32(g2)))
	if base.F64_lt(base.F64_abs(a5), float64(9.223372036854776e+18)) == 0 {
		goto kQ
	}
	g4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
kR:
	mP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = mP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = base.F64_convert_i32_s(g4 | 1024)
	RV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = RX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = mP
	Fn1562(m, b+11328, b+6112, 32800, b+6096, 1439144, 1)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mQ
	goto bd
dJ:
	if du == 0 {
		goto ah
	}
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = RP
	yI = Fn2518(m, b+6176)
	a = m.M
	if yI != 0 {
		goto bd
	}
	goto ah
kQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(a5)&9223372036854775807 {
		g3 = 0
		goto kS
	}
	p3 = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(a5, base.F64_mul(base.F64_trunc(base.F64_mul(a5, float64(2.3283064365386963e-10))), p3)), a5)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto kT
	}
	p4 = dN
kU:
	g3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p4))
kS:
	g4 = g3
	goto kR
kT:
	p4 = base.F64_add(dN, p3)
	goto kU
de:
	if g5 == 6 {
		goto kV
	}
	p5 = float64(0)
kW:
	p6 = p5
	goto dj
dg:
	yU = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(g6+yU)))
	if aS == 0 {
		mW = 0
		*(*int64)(unsafe.Add(a, uint32(Q)+40)) = mW
		*(*int64)(unsafe.Add(a, uint32(Q)+32)) = mW
		goto l
	}
	if !(18444492273895866367 < uint64(aS)) {
		*(*int64)(unsafe.Add(a, uint32(Q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(Q)+32)) = aS
		goto l
	}
	if aS&4398046511104 != 0 {
		Fn2513(m, Q+32, aS)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto l
di:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4665051914793123840
	goto a9
dh:
	R4 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q))) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = R5
	Fn1314(m, Q+32, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	Xi = *(*float64)(unsafe.Add(a, uint32(Q)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Xi))
	goto a9
kV:
	p5 = float64(1)
	goto kW
dm:
	if 9218868437227405311 < base.I64_reinterpret_f64(a6)&9223372036854775807 {
		g9 = 0
		goto kX
	}
	p7 = float64(4.294967296e+09)
	dO = base.F64_copysign(base.F64_sub(a6, base.F64_mul(base.F64_trunc(base.F64_mul(a6, float64(2.3283064365386963e-10))), p7)), a6)
	if base.F64_lt(dO, float64(0)) != 0 {
		goto kY
	}
	p8 = dO
kZ:
	g9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p8))
kX:
	ha = g9
	goto dn
kY:
	p8 = base.F64_add(dO, p7)
	goto kZ
cY:
	if hb == 6 {
		goto k0
	}
	p9 = float64(0)
k1:
	qa = p9
	goto c3
c0:
	zl = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aT = *(*int64)(unsafe.Add(a, uint32(hc+zl)))
	if aT == 0 {
		m9 = 0
		*(*int64)(unsafe.Add(a, uint32(R)+40)) = m9
		*(*int64)(unsafe.Add(a, uint32(R)+32)) = m9
		goto k
	}
	if !(18444492273895866367 < uint64(aT)) {
		*(*int64)(unsafe.Add(a, uint32(R)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(R)+32)) = aT
		goto k
	}
	if aT&4398046511104 != 0 {
		Fn2513(m, R+32, aT)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = int64(uint64(aT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(R)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aT))
	goto k
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 4665051914793123840
	goto a8
c1:
	ST = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(R))) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = SU
	Fn1314(m, R+32, R)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	Xl = *(*float64)(unsafe.Add(a, uint32(R)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Xl))
	goto a8
k0:
	p9 = float64(1)
	goto k1
c6:
	if 9218868437227405311 < base.I64_reinterpret_f64(a7)&9223372036854775807 {
		hf = 0
		goto k2
	}
	qb = float64(4.294967296e+09)
	dP = base.F64_copysign(base.F64_sub(a7, base.F64_mul(base.F64_trunc(base.F64_mul(a7, float64(2.3283064365386963e-10))), qb)), a7)
	if base.F64_lt(dP, float64(0)) != 0 {
		goto k3
	}
	qc = dP
k4:
	hf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qc))
k2:
	hg = hf
	goto c7
k3:
	qc = base.F64_add(dP, qb)
	goto k4
cJ:
	Tg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Th
	Fn2643(m, b+11328, b+688, 32800, 1439576)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Tj
	goto cK
cM:
	if 9218868437227405311 < base.I64_reinterpret_f64(a8)&9223372036854775807 {
		hi = 0
		goto k5
	}
	qd = float64(4.294967296e+09)
	dQ = base.F64_copysign(base.F64_sub(a8, base.F64_mul(base.F64_trunc(base.F64_mul(a8, float64(2.3283064365386963e-10))), qd)), a8)
	if base.F64_lt(dQ, float64(0)) != 0 {
		goto k6
	}
	qe = dQ
k7:
	hi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qe))
k5:
	hj = hi
	goto cN
k6:
	qe = base.F64_add(dQ, qd)
	goto k7
cO:
	if nk == 0 {
		cJ = hk
		goto a5
	}
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = To
	zw = Fn2518(m, b+640)
	a = m.M
	cJ = base.B2i32(zw == 0)
	goto a5
cQ:
	TB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = TG
	Fn134(m, b+11328, l1, b+32, b+16, b)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = TI
	goto a1
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 0
	goto a2
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	if cK != 6 {
		goto k8
	}
	qi = float64(0)
k9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qi
	if cK == 6 {
		goto Y
	}
	goto a7
cT:
	zD = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aU = *(*int64)(unsafe.Add(a, uint32(hl+zD)))
	if aU == 0 {
		np = 0
		*(*int64)(unsafe.Add(a, uint32(S)+40)) = np
		*(*int64)(unsafe.Add(a, uint32(S)+32)) = np
		goto j
	}
	if !(18444492273895866367 < uint64(aU)) {
		*(*int64)(unsafe.Add(a, uint32(S)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(S)+32)) = aU
		goto j
	}
	if aU&4398046511104 != 0 {
		Fn2513(m, S+32, aU)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = int64(uint64(aU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(S)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aU))
	goto j
cV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4665051914793123840
	goto a6
cU:
	Tx = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(S))) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = Ty
	Fn1314(m, S+32, S)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 195
	Xo = *(*float64)(unsafe.Add(a, uint32(S)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Xo))
	goto a6
cW:
	qh = float64(0)
	goto cX
k8:
	qi = float64(1)
	goto k9
cG:
	if 9218868437227405311 < base.I64_reinterpret_f64(a9)&9223372036854775807 {
		hp = 0
		goto la
	}
	qj = float64(4.294967296e+09)
	dR = base.F64_copysign(base.F64_sub(a9, base.F64_mul(base.F64_trunc(base.F64_mul(a9, float64(2.3283064365386963e-10))), qj)), a9)
	if base.F64_lt(dR, float64(0)) != 0 {
		goto lb
	}
	qk = dR
lc:
	hp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qk))
la:
	hq = hp
	goto cH
lb:
	qk = base.F64_add(dR, qj)
	goto lc
a3:
	Uv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Uw
	Ux = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = UC
	Fn131(m, b+9168, l1, b+432, b+416, b+400, b+384)
	a = m.M
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	goto a4
	goto a4
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, b, bv, bw, bx, by, bz, S, T, U, bA, V, W, X, bB, Y int32
	var Z, A, bC, w, aa, B, bD, bE, ab, ac, ad, bF, bG, ae, af, ag int32
	var y, ah, e, ai, C, bH, bI, bJ, aj, bK, bL, bM, bN, bO, ak, al int32
	var am, an, bP, ao, ap, aq, ar, bQ, as, f, D, E, bR, bS, bT, at int32
	var bU, bV, bW, au, av, aw, bX, ax, ay, az, bY, bZ, b0, b1, aA, aB int32
	var aC, b2, aD, aE, aF, b3, b4, b5, b6, aG, aH, aI, b7, aJ, aK, aL int32
	var aM, b8 int32
	var d, aN, aO, b9, ca, cb, cc, cd, g, ce, cf, aP, cg, ch, ci, cj int64
	var ck, aQ, aR, aS, z, aT, cl, cm, cn, co, cp, cq, cr, x, h, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, aU, aV, cK, aW, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, i int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aX, c6, c7, c8, c9 int64
	var da, db, dc, aY, aZ, dd, de, a0, df, dg, dh, di, dj, a1, dk, dl int64
	var dm, dn, do, a2, a3, dp, dq, dr, ds, dt, a4, du, dv, dw, a5 int64
	var j, a6, F, a7, k, a8, G, a9, l, dx, dy, c, ba, H, bb, n float64
	var bc, I, bd, dz, o, be, J, bf, p, bg, K, bh, dA, q, bi, L float64
	var bj, r, bk, N, bl, dB, s, bm, O, bn, t, bo, P, bp, u, bq float64
	var Q, br, v, bs, R, bt float64
	_ = bF
	bu = m.G0
	b = bu - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(bv-(b+912)) < 131073 {
		goto h
	}
	Fn935(m, b+912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx == 0 {
		goto q
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	aO = 4680962947558670336
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	Fn1170(m, b+880, b+624, b+608, -30831259)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if cb == 1 {
		S = b + 880
		goto r
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	Fn1032(m, b+752, b+592)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	S = b + 752
r:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
t:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == 1 {
		V = l3
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	Fn1032(m, b+736, b+576)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	V = b + 736
u:
	k = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
w:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(X | U)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn1562(m, b+896, b+560, 90608, b+544, 1262384, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto i
	}
	A = base.I32_trunc_sat_f64_s(l)
x:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	Fn2643(m, b+752, b+528, 90632, 1262456)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l2))) = aR
	if A == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = w + l1
	B = A
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(B)
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+640)))
	dx = *(*float64)(unsafe.Add(a, uint32(aa)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dx
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	Fn1713(m, b+864, b+512, b+496, b+480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cn == 1 {
		ab = b + 864
		goto z
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	Fn1032(m, b+752, b+464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ab = b + 752
z:
	dy = *(*float64)(unsafe.Add(a, uint32(ab)))
	c = base.F64_sub(float64(31), dy)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
B:
	bF = base.B2i32(g == 1)
	if g == 1 {
		ae = l3
		goto C
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	Fn1032(m, b+752, b+448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ae = b + 752
C:
	n = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = base.I32_wrap_i64(x)
	if y != 72 {
		goto F
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
G:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = base.I32_trunc_sat_f64_u(dz)
	C = w + ai
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bH) <= uint32(e) {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bI) <= uint32(e) {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+bJ+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	if base.I32_wrap_i64(aV) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ai)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	cL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	Fn1614(m, b+752, b+336, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cN
I:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
f:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if cQ == 1 {
		ak = b + 880
		goto J
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	Fn1032(m, b+752, b+320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = b + 752
J:
	o = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	an = int32(1) << (uint(ad) % 32)
	if g == 1 {
		ao = l3
		goto M
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	Fn1032(m, b+736, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ao = b + 736
M:
	p = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ar = aq&am | ag&an
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(ar)
	if ar == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	if y == 72 {
		goto P
	}
	if y != 0 {
		goto Q
	}
	Fn2532(m, 42, 67560)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	Fn2532(m, 42, 67560)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto R
	}
	a6 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a6)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto S
	}
	a7 = F
T:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
R:
	U = T
	goto t
S:
	a7 = base.F64_add(F, a6)
	goto T
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		W = 0
		goto U
	}
	a8 = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a8)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto V
	}
	a9 = G
W:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
U:
	X = W
	goto w
V:
	a9 = base.F64_add(G, a8)
	goto W
i:
	if base.F64_lt(l, float64(0)) != 0 {
		goto X
	}
	Y = 2147483647
Y:
	if base.F64_ne(l, l) != 0 {
		goto Z
	}
	Z = Y
aa:
	A = Z
	goto x
X:
	Y = -2147483648
	goto Y
Z:
	Z = 0
	goto aa
j:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2960
	return
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ac = 0
		goto ab
	}
	ba = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ba)), c)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ac
	}
	bb = H
ad:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
ab:
	ad = ac
	goto B
ac:
	bb = base.F64_add(H, ba)
	goto ad
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		af = 0
		goto ae
	}
	bc = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bc)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto af
	}
	bd = I
ag:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
ae:
	ag = af
	goto E
af:
	bd = base.F64_add(I, bc)
	goto ag
d:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	goto e
F:
	if y&-129 != 67 {
		goto ah
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	Fn1117(m, b+752, b+400, b+384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	goto f
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ai
	}
	ah = 0
aj:
	e = ah
	goto G
ai:
	ah = -1
	goto aj
l:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	Fn1714(m, b+752, b+368, b+352)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
	goto f
H:
	if h&4398046511104 != 0 {
		aj = b + 752
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
ah:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	Fn1714(m, b+752, b+432, b+416)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	goto f
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		al = 0
		goto ak
	}
	be = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), be)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto al
	}
	bf = J
am:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
ak:
	am = al
	goto L
al:
	bf = base.F64_add(J, be)
	goto am
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ap = 0
		goto an
	}
	bg = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bg)), p)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ao
	}
	bh = K
ap:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
an:
	aq = ap
	goto O
ao:
	bh = base.F64_add(K, bg)
	goto ap
b:
	aM = B & int32(int64(an)^int64(int32(-1)))
	if aM != 0 {
		B = aM
		goto y
	}
	goto j
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	dp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	if a3 == 1 {
		aG = b + 816
		goto aq
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	Fn1032(m, b+752, b+160)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aG = b + 752
aq:
	u = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
as:
	if g == 1 {
		aJ = l3
		goto at
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	Fn1032(m, b+736, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = b + 736
at:
	v = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
av:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aL | aI)
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	du = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	Fn2609(m, D, f, b+128)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dw
	goto b
g:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	goto c
m:
	Fn2532(m, 42, 96544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2532(m, 42, 96544)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if x == 0 {
		goto m
	}
	if x != 7 {
		goto aw
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dB) == 0 {
		goto m
	}
aw:
	db = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	Fn1072(m, b+752, b+112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn1152(m, b+752, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	df = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = df
	if a0 == 1 {
		aA = b + 816
		goto ax
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	Fn1032(m, b+736, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = b + 736
ax:
	s = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
az:
	if g == 1 {
		aD = l3
		goto aA
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn1032(m, b+640, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = b + 640
aA:
	t = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aC:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(aF | aC)
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn1157(m, b+752, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
P:
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(c)
aD:
	D = base.I32_trunc_sat_f64_u(dA)
	if 2147483646 < uint32(f) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto p
	}
	E = w + D
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bR) <= uint32(f) {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bS) <= uint32(f) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+bT+f<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	goto c
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aF
	}
	as = 0
aG:
	f = as
	goto aD
aF:
	as = -1
	goto aG
p:
	if x == 0 {
		goto n
	}
	if x != 7 {
		goto aH
	}
	if D == 0 {
		goto n
	}
aH:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cW
	Fn1072(m, b+816, b+288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	Fn1152(m, b+800, b+272, b+256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if c1 == 1 {
		au = b + 800
		goto aI
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	Fn1032(m, b+752, b+240)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	au = b + 752
aI:
	q = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aK:
	if g == 1 {
		ax = l3
		goto aL
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c5
	Fn1032(m, b+736, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = b + 736
aL:
	r = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aN:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(az | aw)
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn1157(m, b+832, b+208, b+192, b+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
aE:
	if i&4398046511104 != 0 {
		at = b + 752
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		av = 0
		goto aO
	}
	bi = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bi)), q)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aP
	}
	bj = L
aQ:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
aO:
	aw = av
	goto aK
aP:
	bj = base.F64_add(L, bi)
	goto aQ
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ay = 0
		goto aR
	}
	bk = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bk)), r)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aS
	}
	bl = N
aT:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aR:
	az = ay
	goto aN
aS:
	bl = base.F64_add(N, bk)
	goto aT
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aB = 0
		goto aU
	}
	bm = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bm)), s)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aV
	}
	bn = O
aW:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aU:
	aC = aB
	goto az
aV:
	bn = base.F64_add(O, bm)
	goto aW
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aE = 0
		goto aX
	}
	bo = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bo)), t)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aY
	}
	bp = P
aZ:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aX:
	aF = aE
	goto aC
aY:
	bp = base.F64_add(P, bo)
	goto aZ
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aH = 0
		goto a0
	}
	bq = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bq)), u)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a1
	}
	br = Q
a2:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
a0:
	aI = aH
	goto as
a1:
	br = base.F64_add(Q, bq)
	goto a2
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aK = 0
		goto a3
	}
	bs = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), bs)), v)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a4
	}
	bt = R
a5:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
a3:
	aL = aK
	goto av
a4:
	bt = base.F64_add(R, bs)
	goto a5
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var jY, b, gm, gn, c, jZ, bR, dw, bS, gp, bT, bU, gq, j0, gr, gs int32
	var dx, bV, j1, j2, j3, j4, d, gt, gu, bW, gv, gw, dy, gx, j5, bX int32
	var dz, bY, gy, bZ, b0, gz, j6, gA, gB, dA, b1, j7, j8, j9, ka, e int32
	var gC, gD, b2, gE, gF, dB, gG, kb, b3, dC, b4, gH, b5, b6, gI, kc int32
	var gJ, gK, dD, b7, kd, ke, kf, kg, f, gL, gM, b8, gN, gO, dE, gP int32
	var kh, ki, gQ, dF, b9, gR, ca, cb, gS, kj, gT, gU, dG, cc, kk, kl int32
	var km, kn, g, gV, gW, cd, gX, dH, dI, gY, ce, dJ, cf, gZ, cg, ch int32
	var g0, ko, g1, g2, dK, ci, kp, kq, kr, ks, h, g3, g4, cj, g5, g6 int32
	var dL, g7, kt, g8, dM, ck, g9, cl, cm, ha, ku, hb, hc, dN, cn, kv int32
	var kw, kx, ky, i, hd, he, co, hf, dO, dP, hg, dQ, hh, dR, cp, hi int32
	var cq, cr, hj, kz, hk, hl, dS, cs, kA, kB, kC, kD, j, hm, hn, ct int32
	var ho, hp, dT, hq, hr, dU, cu, hs, cv, cw, ht, kE, hu, hv, dV, cx int32
	var kF, kG, kH, kI, k, hw, hx, cy, hy, dW, dX, hz, dY, dZ, cz, hA int32
	var cA, cB, hB, kJ, hC, hD, d0, cC, kK, kL, kM, kN, l, hE, hF, cD int32
	var hG, hH, d1, hI, cE, d2, cF, hJ, cG, cH, hK, kO, hL, hM, d3, cI int32
	var kP, kQ, kR, kS, n, hN, hO, cJ, hP, hQ, d4, hR, kT, d5, d6, cK int32
	var hS, cL, cM, hT, kU, hU, hV, d7, cN, kV, kW, kX, kY, o, hW, hX int32
	var cO, hY, d8, hZ, h0, d9, cP, h1, kZ, ea, cQ, h2, cR, cS, h3, k0 int32
	var h4, h5, eb, cT, k1, k2, k3, k4, p, h6, h7, cU, h8, ec, h9, ia int32
	var k5, ed, ee, cV, ib, cW, cX, ic, k6, id, ie, ef, cY, k7, k8, k9 int32
	var la, q, ig, ih, cZ, ii, eg, ij, ik, il, eh, c0, im, c1, c2, in int32
	var lb, io, ip, ei, c3, lc, ld, le, lf, r, iq, ir, c4, is, ej, ek int32
	var it, lg, iu, el, c5, iv, c6, c7, iw, lh, ix, iy, em, c8, li, lj int32
	var lk, ll, s, iz, iA, c9, iB, en, eo, iC, iD, ep, da, iE, db, dc int32
	var iF, lm, iG, iH, eq, dd, ln, lo, lp, lq, t, iI, iJ, de, iK, er int32
	var es, iL, lr, iM, et, df, iN, dg, dh, iO, ls, iP, iQ, eu, di, lt int32
	var lu, lv, lw, u, iR, iS, dj, iT, ev, ew, iU, iV, iW, dk, ex, dl int32
	var iX, dm, dn, iY, lx, iZ, i0, ey, do, ly, lz, lA, lB, v, i1, i2 int32
	var dp, i3, i4, ez, i5, i6, lC, lD, V, W, X, Y, lE, i7, i8, i9 int32
	var ja, jb, jc, jd, je, lF, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, lG, jq, jr, js, jt, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l8, l9, ma, ju, eA, dq, jv int32
	var dr, ds, jw, mb, jx, jy, eB, dt, mc, md, me, mf, w, jz, jA, du int32
	var jB, eC, eD, jC, mg, mh, mi, mj, mk, ml int32
	var x, mm, mn, jD, mo, mp, mq, mr, ms, y, mt, mu, jE, mv, Z, z int64
	var mw, mx, jF, my, mz, mA, mB, mC, aa, ab, mD, mE, mF, mG, A, mH int64
	var mI, ac, B, mJ, mK, jG, mL, mM, mN, C, mO, mP, ad, D, mQ, mR int64
	var E, mS, mT, ae, F, mU, mV, G, mW, mX, jH, mY, H, mZ, m0, I int64
	var m1, m2, m3, m4, m5, m6, J, m7, m8, af, ag, ah, ai, K, m9, na int64
	var jI, nb, nc, nd, ne, nf, L, ng, nh, aj, ak, N, ni, nj, al, nk int64
	var nl, nm, nn, no, np, am, an, ao, ap, aq, O, nq, nr, ar, as, at int64
	var au, av, aw, ax, P, ns, nt, jJ, nu, nv, nw, nx, ny, nz, nA, jK int64
	var Q, jL, R, jM, S, T, jN, nB, nC, nD, nE, nF, nG, nH, nI, nJ int64
	var nK, eE, ay, eF, az, eG, aA, eH, aB, eI, aC, eJ, aD, eK, aE, eL int64
	var aF, eM, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int64
	var nZ, n0, n1, n2, n3, n4, n5, n6, eN, aG, eO, aH, eP, aI, eQ, aJ int64
	var eR, aK, eS, aL, eT, aM, eU, aN, eV, aO, eW, aP, eX, aQ, eY, n7 int64
	var n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on int64
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, eZ, aR, e0, aS, e1 int64
	var aT, e2, aU, e3, aV, e4, aW, e5, aX, e6, aY, e7, aZ, e8, a0, e9 int64
	var a1, fa, a2, fb, a3, fc, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	var oZ, o0, o1, o2, o3, o4, fd, a4, fe, a5, ff, a6, fg, a7, fh, a8 int64
	var fi, a9, fj, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph int64
	var pi, pj, pk, pl, pm, pn, po, fk, ba, fl, bb, fm, bc, fn, pp, pq int64
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, fo, bd, fp, be, fq, pB int64
	var pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, fr, jO, pN, pO, pP int64
	var pQ, pR, pS, pT, fs, bf, ft, bg, fu, bh, fv, pU, pV, pW, pX, pY int64
	var pZ, p0, p1, p2, p3, p4, p5, fw, bi, fx, p6, p7, p8, p9, qa, qb int64
	var qc, qd, qe, qf, fy, bj, fz, bk, fA, bl, fB, bm, fC, qg, qh, qi int64
	var qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, fD, bn, fE, bo, fF int64
	var bp, fG, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int64
	var fH, bq, fI, br, fJ, bs, fK, bt, fL, bu, fM, qI, qJ, qK, qL, qM int64
	var qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, fN, bv, fO int64
	var jP, q0, q1, q2, q3, q4, q5, q6, q7, q8, fP, bw, fQ, q9, ra, rb int64
	var rc, rd, re, rf, rg, fR, bx, fS, by, fT, jQ, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, fU, rs, rt, ru, rv, rw, rx, ry, rz, fV int64
	var bz, fW, bA, fX, bB, fY, bC, fZ, rA, rB, rC, rD, rE, rF, rG, rH int64
	var rI, rJ, rK, rL, rM, rN, rO, rP, f0, rQ, rR, rS, rT, rU, rV, f1 int64
	var bD, f2, bE, f3, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, bF, f4 int64
	var jR, r6, r7, r8, r9, sa, sb, sc, bG, f5, bH, f6, bI, f7, jS, sd int64
	var se, sf, sg, sh, si, sj, bJ, f8, jT, sk, sl, sm, bK, f9, jU, sn int64
	var so, sp, sq, sr, ga, jV, ss, st, su, sv, sw, U, sx, sy, bL, gb int64
	var bM, gc, dv, sz, sA, sB, sC, sD, sE, sF, sG, gd, bN, ge, jW, sH int64
	var sI, sJ, sK, sL, sM, sN, gf, jX, sO, sP, sQ, sR, sS, sT, sU, gg int64
	var bO, gh, sV, sW, sX, sY, sZ, s0, s1, s2, gi, s3, s4, s5, s6, s7 int64
	var s8, gj, bP, gk, bQ, gl, s9, ta, tb, tc, td, te, tf, tg, th, ti int64
	var tj float64
	_ = kZ
	jY = m.G0
	b = jY - 5984
	m.G0 = b
	gm = 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(gm)%32))+uint32(_consts[657]))))
	c = *(*int32)(unsafe.Add(a, uint32(gn<<2)+uint32(_consts[658])))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(gn<<(uint(gm)%32))+uint32(_consts[659]))))
	switch jZ + -1 {
	case 0:
		goto ds
	case 1:
		goto dt
	case 2:
		goto du
	case 3:
		goto dv
	case 4:
		goto dw
	case 5:
		goto dx
	case 6:
		goto dy
	case 7:
		goto dz
	case 8:
		goto dA
	case 9:
		goto dB
	case 10:
		goto dC
	case 11:
		goto dD
	case 12:
		goto dE
	case 13:
		goto dF
	case 14:
		goto dG
	case 15:
		goto dH
	case 16:
		goto dI
	case 17:
		goto dJ
	case 18:
		goto dK
	case 19:
		goto dL
	case 20:
		goto dM
	case 21:
		goto dN
	case 22:
		goto dO
	case 23:
		goto dP
	case 24:
		goto dQ
	case 25:
		goto dR
	case 26:
		goto dS
	case 27:
		goto dT
	case 28:
		goto dU
	case 29:
		goto dV
	case 30:
		goto dW
	case 31:
		goto dX
	case 32:
		goto dY
	case 33:
		goto dZ
	case 34:
		goto d0
	case 35:
		goto d1
	case 36:
		goto d2
	case 37:
		goto d3
	case 38:
		goto d4
	case 39:
		goto d5
	default:
	}
	tj = *(*float64)(unsafe.Add(a, uint32(l2)))
	lD = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[661])))
	if 0 < l6 {
		goto d6
	}
	jK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jK
d7:
	jL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jL
d8:
	jM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jM
d9:
	jN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jN
ea:
	nB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nK
	m.T0[lD].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(l6)<<32|base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(tj)), b+64, b+48, b+32, b+16, b)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
b:
	m.G0 = b + 5984
	return
c:
	if l6 < 2 {
		gk = -2251799813685248
		goto C
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bP) {
		goto eb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = bP
D:
	if l6 < 3 {
		gl = -2251799813685248
		goto E
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bQ) {
		goto ec
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = bQ
d:
	s9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ti
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = int64(uint64(gj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gj))
	goto c
e:
	s3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s8
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+352, b+336, b+320)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = int64(uint64(gi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gi))
	goto e
f:
	if l6 < 2 {
		gh = -2251799813685248
		goto H
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bO) {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = bO
I:
	sV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s2
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = int64(uint64(gg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gg))
	goto f
g:
	jX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = jX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = base.F64_convert_i32_u(g)
	sO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jX
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+512, b+496, b+480, b+464)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = int64(uint64(gf)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gf))
	goto g
h:
	if l6 < 2 {
		ge = -2251799813685248
		goto L
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bN) {
		goto ee
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = bN
M:
	jW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = jW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = base.F64_convert_i32_u(i)
	sH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jW
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+640, b+624, b+608, b+592)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = int64(uint64(gd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gd))
	goto h
O:
	ju = 4
	if ju < l6 {
		goto ef
	}
	eA = ju
eg:
	if l6 < eA {
		goto eh
	}
	dq = l6
ei:
	jv = 4
	if jv < dq {
		goto ej
	}
	dr = jv
ek:
	if 16777217 <= dq {
		goto el
	}
	ds = dr << 3
	jw = ds + 16
	if uint32(jw) < 8193 {
		goto em
	}
	mb = Fn2534(m, jw, 72)
	a = m.M
	w = mb
P:
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[67]))
	du = jA + w
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = jz
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = dr
	jB = w + 16
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(du))) = l6
	if ds == jz {
		goto en
	}
	base.MemoryFill(m, jA+jB, int32(0), ds)
en:
	if 1 <= l6 {
		goto eo
	}
	gb = -2251799813685248
ep:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = int64(uint64(gb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gb))
Q:
	if l6 < 2 {
		gc = -2251799813685248
		goto R
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bM) {
		goto eq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = bM
S:
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = base.F64_convert_i32_u(w)
	sz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = sF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dv
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = sG
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto b
i:
	jV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = jV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = base.F64_convert_i32_u(k)
	ss = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jV
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+816, b+800, b+784)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = int64(uint64(ga)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ga))
	goto i
U:
	if 0 < l6 {
		goto er
	}
	f9 = -2251799813685248
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = int64(uint64(f9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f9))
V:
	jU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = jU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = base.F64_convert_i32_u(l)
	sn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jU
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+880, b+864, b+848)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto b
W:
	if 0 < l6 {
		goto et
	}
	f8 = -2251799813685248
eu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = int64(uint64(f8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f8))
X:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = base.F64_convert_i32_u(o)
	jT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = jT
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jT
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sm
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+960, b+944)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto b
Y:
	if 0 < l6 {
		goto ev
	}
	f5 = -2251799813685248
ew:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = int64(uint64(f5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f5))
Z:
	if l6 < 2 {
		f6 = -2251799813685248
		goto aa
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bH) {
		goto ex
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = bH
ab:
	if l6 < 3 {
		f7 = -2251799813685248
		goto ac
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bI) {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = bI
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = base.F64_convert_i32_u(p)
	jS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = jS
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = si
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jS
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sj
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1040, b+1024, b+1008, b+992)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
ae:
	if 0 < l6 {
		goto ez
	}
	f4 = -2251799813685248
eA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = int64(uint64(f4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f4))
af:
	jR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = jR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = base.F64_convert_i32_u(q)
	r6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jR
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto b
j:
	if l6 < 2 {
		f2 = -2251799813685248
		goto ag
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bD) {
		goto eB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = bD
ah:
	if l6 < 3 {
		f3 = -2251799813685248
		goto ai
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bE) {
		goto eC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = bE
aj:
	rW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r5
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = int64(uint64(f1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f1))
	goto j
k:
	rQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = rV
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1296, b+1280, b+1264)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = int64(uint64(f0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f0))
	goto k
l:
	if l6 < 2 {
		fW = -2251799813685248
		goto am
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bz) {
		goto eD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = bz
an:
	if l6 < 3 {
		fX = -2251799813685248
		goto ao
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bA) {
		goto eE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = bA
ap:
	if l6 < 4 {
		fY = -2251799813685248
		goto aq
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bB) {
		goto eF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = bB
ar:
	if l6 < 5 {
		fZ = -2251799813685248
		goto as
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bC) {
		goto eG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = bC
at:
	rA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l4)))
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = rF
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = rP
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1424, l3, b+1408, b+1392, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = int64(uint64(fV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fV))
	goto l
m:
	rs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l4)))
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = rx
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+1488, l3, b+1472, b+1456, b+1440)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = int64(uint64(fU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fU))
	goto m
n:
	if l6 < 2 {
		fS = -2251799813685248
		goto aw
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bx) {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = bx
ax:
	if l6 < 3 {
		fT = -2251799813685248
		goto ay
	}
	by = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(by) {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = by
az:
	jQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = jQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_convert_i32_u(s)
	rh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jQ
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = rr
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1648, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = int64(uint64(fR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fR))
	goto n
o:
	if l6 < 2 {
		fQ = -2251799813685248
		goto aB
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bw) {
		goto eJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = bw
aC:
	q9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = rg
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(fP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fP))
	goto o
p:
	if l6 < 2 {
		fO = -2251799813685248
		goto aE
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bv) {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = bv
aF:
	jP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = jP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = base.F64_convert_i32_u(t)
	q0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jP
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1808, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto b
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = int64(uint64(fN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fN))
	goto p
q:
	if l6 < 2 {
		fI = -2251799813685248
		goto aH
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bq) {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = bq
aI:
	if l6 < 3 {
		fJ = -2251799813685248
		goto aJ
	}
	br = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(br) {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = br
aK:
	if l6 < 4 {
		fK = -2251799813685248
		goto aL
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bs) {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = bs
aM:
	if l6 < 5 {
		fL = -2251799813685248
		goto aN
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bt) {
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = bt
aO:
	if l6 < 6 {
		fM = -2251799813685248
		goto aP
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(bu) {
		goto eP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = bu
aQ:
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l4)))
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qN
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = qZ
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2016, l3, b+2000, b+1984, b+1968, b+1952, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	goto b
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = int64(uint64(fH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fH))
	goto q
r:
	if l6 < 2 {
		fE = -2251799813685248
		goto aS
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bn) {
		goto eQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = bn
aT:
	if l6 < 3 {
		fF = -2251799813685248
		goto aU
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bo) {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = bo
aV:
	if l6 < 4 {
		fG = -2251799813685248
		goto aW
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bp) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = bp
aX:
	qu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l4)))
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = qz
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = qH
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2128, l3, b+2112, b+2096, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto b
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = int64(uint64(fD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fD))
	goto r
s:
	if l6 < 2 {
		fz = -2251799813685248
		goto aZ
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bj) {
		goto eT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = bj
a0:
	if l6 < 3 {
		fA = -2251799813685248
		goto a1
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bk) {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = bk
a2:
	if l6 < 4 {
		fB = -2251799813685248
		goto a3
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bl) {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = bl
a4:
	if l6 < 5 {
		fC = -2251799813685248
		goto a5
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bm) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = bm
a6:
	qg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = qt
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2240, b+2224, b+2208, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = int64(uint64(fy)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fy))
	goto s
t:
	if l6 < 2 {
		fx = -2251799813685248
		goto a8
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bi) {
		goto eX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = bi
a9:
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l4)))
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qb
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qf
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2320, l3, b+2304, b+2288, b+2272, b+2256)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto b
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = int64(uint64(fw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fw))
	goto t
u:
	if l6 < 2 {
		ft = -2251799813685248
		goto bb
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bf) {
		goto eY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = bf
bc:
	if l6 < 3 {
		fu = -2251799813685248
		goto bd
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bg) {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = bg
be:
	if l6 < 4 {
		fv = -2251799813685248
		goto bf
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bh) {
		goto e0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bh
bg:
	pU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = p5
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2416, b+2400, b+2384, b+2368, b+2352, b+2336)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto b
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = int64(uint64(fs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fs))
	goto u
v:
	jO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = jO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_convert_i32_u(u)
	pN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jO
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto b
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = int64(uint64(fr)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fr))
	goto v
w:
	if l6 < 2 {
		fp = -2251799813685248
		goto bj
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bd) {
		goto e1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bd
bk:
	if l6 < 3 {
		fq = -2251799813685248
		goto bl
	}
	be = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(be) {
		goto e2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = be
bm:
	pB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l4)))
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = pG
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pM
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2592, l3, b+2576, b+2560, b+2544, b+2528, b+2512)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto b
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = int64(uint64(fo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fo))
	goto w
x:
	if l6 < 2 {
		fl = -2251799813685248
		goto bo
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(ba) {
		goto e3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = ba
bp:
	if l6 < 3 {
		fm = -2251799813685248
		goto bq
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bb) {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = bb
br:
	if l6 < 4 {
		fn = -2251799813685248
		goto bs
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bc) {
		goto e5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = bc
bt:
	pp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pA
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2688, b+2672, b+2656, b+2640, b+2624, b+2608)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto b
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = int64(uint64(fk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fk))
	goto x
y:
	if l6 < 2 {
		fe = -2251799813685248
		goto bv
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(a4) {
		goto e6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = a4
bw:
	if l6 < 3 {
		ff = -2251799813685248
		goto bx
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(a5) {
		goto e7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = a5
by:
	if l6 < 4 {
		fg = -2251799813685248
		goto bz
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(a6) {
		goto e8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = a6
bA:
	if l6 < 5 {
		fh = -2251799813685248
		goto bB
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(a7) {
		goto e9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = a7
bC:
	if l6 < 6 {
		fi = -2251799813685248
		goto bD
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(a8) {
		goto fa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = a8
bE:
	if l6 < 7 {
		fj = -2251799813685248
		goto bF
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(a9) {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = a9
bG:
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l4)))
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = pa
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = po
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2848, l3, b+2832, b+2816, b+2800, b+2784, b+2768, b+2752, b+2736, b+2720, b+2704)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto b
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = int64(uint64(fd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fd))
	goto y
z:
	if l6 < 2 {
		e0 = -2251799813685248
		goto bI
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aR) {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = aR
bJ:
	if l6 < 3 {
		e1 = -2251799813685248
		goto bK
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aS) {
		goto fd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = aS
bL:
	if l6 < 4 {
		e2 = -2251799813685248
		goto bM
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aT) {
		goto fe
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = aT
bN:
	if l6 < 5 {
		e3 = -2251799813685248
		goto bO
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aU) {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = aU
bP:
	if l6 < 6 {
		e4 = -2251799813685248
		goto bQ
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aV) {
		goto fg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = aV
bR:
	if l6 < 7 {
		e5 = -2251799813685248
		goto bS
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aW) {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aW
bT:
	if l6 < 8 {
		e6 = -2251799813685248
		goto bU
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aX) {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aX
bV:
	if l6 < 9 {
		e7 = -2251799813685248
		goto bW
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aY) {
		goto fj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = aY
bX:
	if l6 < 10 {
		e8 = -2251799813685248
		goto bY
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(aZ) {
		goto fk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = aZ
bZ:
	if l6 < 11 {
		e9 = -2251799813685248
		goto b0
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(a0) {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = a0
b1:
	if l6 < 12 {
		fa = -2251799813685248
		goto b2
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+88))
	if 18444492273895866367 < uint64(a1) {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = a1
b3:
	if l6 < 13 {
		fb = -2251799813685248
		goto b4
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+96))
	if 18444492273895866367 < uint64(a2) {
		goto fn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = a2
b5:
	if l6 < 14 {
		fc = -2251799813685248
		goto b6
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)+104))
	if 18444492273895866367 < uint64(a3) {
		goto fo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = a3
b7:
	oz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o4
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+3104, b+3088, b+3072, b+3056, b+3040, b+3024, b+3008, b+2992, b+2976, b+2960, b+2944, b+2928, b+2912, b+2896, b+2880, b+2864)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto b
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = int64(uint64(eZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = base.F64_convert_i32_u(base.I32_wrap_i64(eZ))
	goto z
A:
	if l6 < 2 {
		eO = -2251799813685248
		goto b9
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aG) {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aG
ca:
	if l6 < 3 {
		eP = -2251799813685248
		goto cb
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aH) {
		goto fq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = aH
cc:
	if l6 < 4 {
		eQ = -2251799813685248
		goto cd
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aI) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = aI
ce:
	if l6 < 5 {
		eR = -2251799813685248
		goto cf
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aJ) {
		goto fs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aJ
cg:
	if l6 < 6 {
		eS = -2251799813685248
		goto ch
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aK) {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = aK
ci:
	if l6 < 7 {
		eT = -2251799813685248
		goto cj
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aL) {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = aL
ck:
	if l6 < 8 {
		eU = -2251799813685248
		goto cl
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aM) {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aM
cm:
	if l6 < 9 {
		eV = -2251799813685248
		goto cn
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aN) {
		goto fw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = aN
co:
	if l6 < 10 {
		eW = -2251799813685248
		goto cp
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(aO) {
		goto fx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = aO
cq:
	if l6 < 11 {
		eX = -2251799813685248
		goto cr
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(aP) {
		goto fy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aP
cs:
	if l6 < 12 {
		eY = -2251799813685248
		goto ct
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)+88))
	if 18444492273895866367 < uint64(aQ) {
		goto fz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = aQ
cu:
	n7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oy
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248, b+3232, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto b
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = int64(uint64(eN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(eN))
	goto A
B:
	if l6 < 2 {
		eF = -2251799813685248
		goto cw
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(ay) {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ay
cx:
	if l6 < 3 {
		eG = -2251799813685248
		goto cy
	}
	az = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(az) {
		goto fB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = az
cz:
	if l6 < 4 {
		eH = -2251799813685248
		goto cA
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aA) {
		goto fC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aA
cB:
	if l6 < 5 {
		eI = -2251799813685248
		goto cC
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aB) {
		goto fD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aB
cD:
	if l6 < 6 {
		eJ = -2251799813685248
		goto cE
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aC) {
		goto fE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aC
cF:
	if l6 < 7 {
		eK = -2251799813685248
		goto cG
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aD) {
		goto fF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aD
cH:
	if l6 < 8 {
		eL = -2251799813685248
		goto cI
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aE) {
		goto fG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aE
cJ:
	if l6 < 9 {
		eM = -2251799813685248
		goto cK
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aF) {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aF
cL:
	nL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = n6
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+3504, b+3488, b+3472, b+3456, b+3440, b+3424, b+3408, b+3392, b+3376, b+3360, b+3344)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto b
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = int64(uint64(eE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(eE))
	goto B
d5:
	dk = 0
	if dk < l6 {
		goto fI
	}
	ex = 4
fJ:
	if dk < ex {
		goto fK
	}
	dl = dk
fL:
	iX = 4
	if iX < dl {
		goto fM
	}
	dm = iX
fN:
	if 16777217 <= dl {
		goto fO
	}
	dn = dm << 3
	iY = dn + 16
	if uint32(iY) < 8193 {
		goto fP
	}
	lx = Fn2534(m, iY, 72)
	a = m.M
	v = lx
cN:
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[67]))
	dp = i2 + v
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = dm
	i3 = v + 16
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = i3
	*(*int32)(unsafe.Add(a, uint32(dp))) = dk
	if dn == i1 {
		goto fQ
	}
	base.MemoryFill(m, i2+i3, int32(0), dn)
fQ:
	if l6 < 1 {
		goto fR
	}
	i4 = l6
	ez = l7
fS:
	P = *(*int64)(unsafe.Add(a, uint32(ez)))
	if 18444492273895866367 < uint64(P) {
		goto fT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = P
cO:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = nt
	Fn2617(m, b+5952, v, b+3584)
	a = m.M
	i6 = i4 + -1
	if i6 != 0 {
		i4 = i6
		ez = ez + 8
		goto fS
	}
fR:
	jJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jJ
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(v)
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l4)))
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nz
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+3568, b+3552, b+3536, b+3520)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto b
d4:
	if 1 <= l6 {
		goto fU
	}
	eE = -2251799813685248
	goto cM
d3:
	if 1 <= l6 {
		goto fV
	}
	eN = -2251799813685248
	goto cv
d2:
	if 1 <= l6 {
		goto fW
	}
	eZ = -2251799813685248
	goto b8
d1:
	if 1 <= l6 {
		goto fX
	}
	fd = -2251799813685248
	goto bH
d0:
	if 1 <= l6 {
		goto fY
	}
	fk = -2251799813685248
	goto bu
dZ:
	if 1 <= l6 {
		goto fZ
	}
	fo = -2251799813685248
	goto bn
dY:
	iM = 4
	if iM < l6 {
		goto f0
	}
	et = iM
f1:
	if l6 < et {
		goto f2
	}
	df = l6
f3:
	iN = 4
	if iN < df {
		goto f4
	}
	dg = iN
f5:
	if 16777217 <= df {
		goto f6
	}
	dh = dg << 3
	iO = dh + 16
	if uint32(iO) < 8193 {
		goto f7
	}
	ls = Fn2534(m, iO, 72)
	a = m.M
	u = ls
cP:
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[67]))
	dj = iS + u
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = dg
	iT = u + 16
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(dj))) = l6
	if dh == iR {
		goto f8
	}
	base.MemoryFill(m, iS+iT, int32(0), dh)
f8:
	if 1 <= l6 {
		goto f9
	}
	fr = -2251799813685248
	goto bi
dX:
	if 1 <= l6 {
		goto ga
	}
	fs = -2251799813685248
	goto bh
dW:
	if 1 <= l6 {
		goto gb
	}
	fw = -2251799813685248
	goto ba
dV:
	if 1 <= l6 {
		goto gc
	}
	fy = -2251799813685248
	goto a7
dU:
	if 1 <= l6 {
		goto gd
	}
	fD = -2251799813685248
	goto aY
dT:
	if 1 <= l6 {
		goto ge
	}
	fH = -2251799813685248
	goto aR
dS:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = np
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1872, l3, b+1856, b+1840)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	goto b
dR:
	iD = 4
	if iD < l6 {
		goto gf
	}
	ep = iD
gg:
	if l6 < ep {
		goto gh
	}
	da = l6
gi:
	iE = 4
	if iE < da {
		goto gj
	}
	db = iE
gk:
	if 16777217 <= da {
		goto gl
	}
	dc = db << 3
	iF = dc + 16
	if uint32(iF) < 8193 {
		goto gm
	}
	lm = Fn2534(m, iF, 72)
	a = m.M
	t = lm
cQ:
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[67]))
	de = iJ + t
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = iI
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	iK = t + 16
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(de))) = l6
	if dc == iI {
		goto gn
	}
	base.MemoryFill(m, iJ+iK, int32(0), dc)
gn:
	if 1 <= l6 {
		goto gp
	}
	fN = -2251799813685248
	goto aG
dQ:
	if 1 <= l6 {
		goto gq
	}
	fP = -2251799813685248
	goto aD
dP:
	iu = 4
	if iu < l6 {
		goto gr
	}
	el = iu
gs:
	if l6 < el {
		goto gt
	}
	c5 = l6
gu:
	iv = 4
	if iv < c5 {
		goto gv
	}
	c6 = iv
gw:
	if 16777217 <= c5 {
		goto gx
	}
	c7 = c6 << 3
	iw = c7 + 16
	if uint32(iw) < 8193 {
		goto gy
	}
	lh = Fn2534(m, iw, 72)
	a = m.M
	s = lh
cR:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[67]))
	c9 = iA + s
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = c6
	iB = s + 16
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(c9))) = l6
	if c7 == iz {
		goto gz
	}
	base.MemoryFill(m, iA+iB, int32(0), c7)
gz:
	if 1 <= l6 {
		goto gA
	}
	fR = -2251799813685248
	goto aA
dO:
	il = 4
	if il < l6 {
		goto gB
	}
	eh = il
gC:
	if l6 < eh {
		goto gD
	}
	c0 = l6
gE:
	im = 4
	if im < c0 {
		goto gF
	}
	c1 = im
gG:
	if 16777217 <= c0 {
		goto gH
	}
	c2 = c1 << 3
	in = c2 + 16
	if uint32(in) < 8193 {
		goto gI
	}
	lb = Fn2534(m, in, 72)
	a = m.M
	r = lb
cS:
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[67]))
	c4 = ir + r
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = c1
	is = r + 16
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = is
	*(*int32)(unsafe.Add(a, uint32(c4))) = l6
	if c2 == iq {
		goto gJ
	}
	base.MemoryFill(m, ir+is, int32(0), c2)
gJ:
	if l6 < 1 {
		goto gK
	}
	ej = 0
	ek = l7
gL:
	K = *(*int64)(unsafe.Add(a, uint32(ek)))
	if 18444492273895866367 < uint64(K) {
		goto gM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = K
cT:
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = na
	Fn2609(m, r, ej, b+1552)
	a = m.M
	it = ej + 1
	if l6 != it {
		ej = it
		ek = ek + 8
		goto gL
	}
gK:
	jI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = jI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = base.F64_convert_i32_u(r)
	nb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jI
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1536, b+1520, b+1504)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto b
dN:
	if 1 <= l6 {
		goto gN
	}
	fU = -2251799813685248
	goto av
dM:
	if 1 <= l6 {
		goto gO
	}
	fV = -2251799813685248
	goto au
dL:
	if 1 <= l6 {
		goto gP
	}
	f0 = -2251799813685248
	goto al
dK:
	if 1 <= l6 {
		goto gQ
	}
	f1 = -2251799813685248
	goto ak
dJ:
	ed = 0
	if 1 < l6 {
		goto gR
	}
	ee = 4
gS:
	if ed < ee {
		goto gT
	}
	cV = ed
gU:
	ib = 4
	if ib < cV {
		goto gV
	}
	cW = ib
gW:
	if 16777217 <= cV {
		goto gX
	}
	cX = cW << 3
	ic = cX + 16
	if uint32(ic) < 8193 {
		goto gY
	}
	k6 = Fn2534(m, ic, 72)
	a = m.M
	q = k6
cU:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[67]))
	cZ = ih + q
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cW
	ii = q + 16
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = ii
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ed
	if cX == ig {
		goto gZ
	}
	base.MemoryFill(m, ih+ii, int32(0), cX)
gZ:
	if l6 < 2 {
		goto ae
	}
	eg = l7 + 8
	ij = l6 + -1
g0:
	J = *(*int64)(unsafe.Add(a, uint32(eg)))
	if 18444492273895866367 < uint64(J) {
		goto g1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = J
cV:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = m8
	Fn2617(m, b+5952, q, b+1168)
	a = m.M
	ik = ij + -1
	if ik != 0 {
		eg = eg + 8
		ij = ik
		goto g0
	}
	goto ae
dI:
	m3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = m6
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l3, b+1088, b+1072)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto b
dH:
	d9 = 0
	cP = 4
	h1 = l6 + -3
	kZ = base.B2i32(l6 < cP)
	if l6 < cP {
		goto g2
	}
	ea = h1
g3:
	if d9 < ea {
		goto g4
	}
	cQ = d9
g5:
	h2 = 4
	if h2 < cQ {
		goto g6
	}
	cR = h2
g7:
	if 16777217 <= cQ {
		goto g8
	}
	cS = cR << 3
	h3 = cS + 16
	if uint32(h3) < 8193 {
		goto g9
	}
	k0 = Fn2534(m, h3, 72)
	a = m.M
	p = k0
cW:
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[67]))
	cU = h7 + p
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = h6
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cR
	h8 = p + 16
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = h8
	*(*int32)(unsafe.Add(a, uint32(cU))) = d9
	if cS == h6 {
		goto ha
	}
	base.MemoryFill(m, h7+h8, int32(0), cS)
ha:
	if l6 < cP {
		goto Y
	}
	ec = l7 + 24
	h9 = h1
hb:
	I = *(*int64)(unsafe.Add(a, uint32(ec)))
	if 18444492273895866367 < uint64(I) {
		goto hc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = I
cX:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = m2
	Fn2617(m, b+5952, p, b+1056)
	a = m.M
	ia = h9 + -1
	if ia != 0 {
		ec = ec + 8
		h9 = ia
		goto hb
	}
	goto Y
dG:
	d5 = 0
	if 1 < l6 {
		goto hd
	}
	d6 = 4
he:
	if d5 < d6 {
		goto hf
	}
	cK = d5
hg:
	hS = 4
	if hS < cK {
		goto hh
	}
	cL = hS
hi:
	if 16777217 <= cK {
		goto hj
	}
	cM = cL << 3
	hT = cM + 16
	if uint32(hT) < 8193 {
		goto hk
	}
	kU = Fn2534(m, hT, 72)
	a = m.M
	o = kU
cY:
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[67]))
	cO = hX + o
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = hW
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cL
	hY = o + 16
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(cO))) = d5
	if cM == hW {
		goto hl
	}
	base.MemoryFill(m, hX+hY, int32(0), cM)
hl:
	if l6 < 2 {
		goto W
	}
	d8 = l7 + 8
	hZ = l6 + -1
hm:
	H = *(*int64)(unsafe.Add(a, uint32(d8)))
	if 18444492273895866367 < uint64(H) {
		goto hn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = H
cZ:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = m0
	Fn2617(m, b+5952, o, b+976)
	a = m.M
	h0 = hZ + -1
	if h0 != 0 {
		d8 = d8 + 8
		hZ = h0
		goto hm
	}
	goto W
dF:
	cE = 0
	if cE < l6 {
		goto ho
	}
	d2 = 4
hp:
	if cE < d2 {
		goto hq
	}
	cF = cE
hr:
	hJ = 4
	if hJ < cF {
		goto hs
	}
	cG = hJ
ht:
	if 16777217 <= cF {
		goto hu
	}
	cH = cG << 3
	hK = cH + 16
	if uint32(hK) < 8193 {
		goto hv
	}
	kO = Fn2534(m, hK, 72)
	a = m.M
	n = kO
c0:
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[67]))
	cJ = hO + n
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cG
	hP = n + 16
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cE
	if cH == hN {
		goto hw
	}
	base.MemoryFill(m, hO+hP, int32(0), cH)
hw:
	if l6 < 1 {
		goto hx
	}
	hQ = l6
	d4 = l7
hy:
	G = *(*int64)(unsafe.Add(a, uint32(d4)))
	if 18444492273895866367 < uint64(G) {
		goto hz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = G
c1:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mX
	Fn2617(m, b+5952, n, b+928)
	a = m.M
	hR = hQ + -1
	if hR != 0 {
		hQ = hR
		d4 = d4 + 8
		goto hy
	}
hx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = base.F64_convert_i32_u(n)
	jH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jH
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mY
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, b+912)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto b
dE:
	dY = 0
	if 1 < l6 {
		goto hA
	}
	dZ = 4
hB:
	if dY < dZ {
		goto hC
	}
	cz = dY
hD:
	hA = 4
	if hA < cz {
		goto hE
	}
	cA = hA
hF:
	if 16777217 <= cz {
		goto hG
	}
	cB = cA << 3
	hB = cB + 16
	if uint32(hB) < 8193 {
		goto hH
	}
	kJ = Fn2534(m, hB, 72)
	a = m.M
	l = kJ
c2:
	hE = 0
	hF = *(*int32)(unsafe.Add(a, _consts[67]))
	cD = hF + l
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = hE
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cA
	hG = l + 16
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(cD))) = dY
	if cB == hE {
		goto hI
	}
	base.MemoryFill(m, hF+hG, int32(0), cB)
hI:
	if l6 < 2 {
		goto U
	}
	hH = l6 + -1
	d1 = l7 + 8
hJ:
	F = *(*int64)(unsafe.Add(a, uint32(d1)))
	if 18444492273895866367 < uint64(F) {
		goto hK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = F
c3:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mV
	Fn2617(m, b+5952, l, b+896)
	a = m.M
	hI = hH + -1
	if hI != 0 {
		hH = hI
		d1 = d1 + 8
		goto hJ
	}
	goto U
dD:
	hr = 4
	if hr < l6 {
		goto hL
	}
	dU = hr
hM:
	if l6 < dU {
		goto hN
	}
	cu = l6
hO:
	hs = 4
	if hs < cu {
		goto hP
	}
	cv = hs
hQ:
	if 16777217 <= cu {
		goto hR
	}
	cw = cv << 3
	ht = cw + 16
	if uint32(ht) < 8193 {
		goto hS
	}
	kE = Fn2534(m, ht, 72)
	a = m.M
	k = kE
c4:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[67]))
	cy = hx + k
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = cv
	hy = k + 16
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(cy))) = l6
	if cw == hw {
		goto hT
	}
	base.MemoryFill(m, hx+hy, int32(0), cw)
hT:
	if 1 <= l6 {
		goto hU
	}
	ga = -2251799813685248
	goto T
dC:
	dQ = 0
	hh = l6 + -2
	if 2 < l6 {
		goto hV
	}
	dR = 4
hW:
	if dQ < dR {
		goto hX
	}
	cp = dQ
hY:
	hi = 4
	if hi < cp {
		goto hZ
	}
	cq = hi
h0:
	if 16777217 <= cp {
		goto h1
	}
	cr = cq << 3
	hj = cr + 16
	if uint32(hj) < 8193 {
		goto h2
	}
	kz = Fn2534(m, hj, 72)
	a = m.M
	j = kz
c5:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[67]))
	ct = hn + j
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cq
	ho = j + 16
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(ct))) = dQ
	if cr == hm {
		goto h3
	}
	base.MemoryFill(m, hn+ho, int32(0), cr)
h3:
	if l6 < 3 {
		goto O
	}
	hp = hh
	dT = l7 + 16
h4:
	D = *(*int64)(unsafe.Add(a, uint32(dT)))
	if 18444492273895866367 < uint64(D) {
		goto h5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = D
c6:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mR
	Fn2617(m, b+5952, j, b+768)
	a = m.M
	hq = hp + -1
	if hq != 0 {
		hp = hq
		dT = dT + 8
		goto h4
	}
	goto O
dB:
	g8 = 4
	if g8 < l6 {
		goto h6
	}
	dM = g8
h7:
	if l6 < dM {
		goto h8
	}
	ck = l6
h9:
	g9 = 4
	if g9 < ck {
		goto ia
	}
	cl = g9
ib:
	if 16777217 <= ck {
		goto ic
	}
	cm = cl << 3
	ha = cm + 16
	if uint32(ha) < 8193 {
		goto id
	}
	ku = Fn2534(m, ha, 72)
	a = m.M
	i = ku
c7:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[67]))
	co = he + i
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cl
	hf = i + 16
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(co))) = l6
	if cm == hd {
		goto ie
	}
	base.MemoryFill(m, he+hf, int32(0), cm)
ie:
	if 1 <= l6 {
		goto ig
	}
	gd = -2251799813685248
	goto N
dA:
	ce = 0
	if ce < l6 {
		goto ih
	}
	dJ = 4
ii:
	if ce < dJ {
		goto ij
	}
	cf = ce
ik:
	gZ = 4
	if gZ < cf {
		goto il
	}
	cg = gZ
im:
	if 16777217 <= cf {
		goto in
	}
	ch = cg << 3
	g0 = ch + 16
	if uint32(g0) < 8193 {
		goto io
	}
	ko = Fn2534(m, g0, 72)
	a = m.M
	h = ko
c8:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[67]))
	cj = g4 + h
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = g3
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cg
	g5 = h + 16
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ce
	if ch == g3 {
		goto ip
	}
	base.MemoryFill(m, g4+g5, int32(0), ch)
ip:
	if l6 < 1 {
		goto iq
	}
	g6 = l6
	dL = l7
ir:
	B = *(*int64)(unsafe.Add(a, uint32(dL)))
	if 18444492273895866367 < uint64(B) {
		goto is
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = B
c9:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mK
	Fn2617(m, b+5952, h, b+576)
	a = m.M
	g7 = g6 + -1
	if g7 != 0 {
		g6 = g7
		dL = dL + 8
		goto ir
	}
iq:
	jG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = jG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = base.F64_convert_i32_u(h)
	mL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jG
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+560, b+544)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto b
dz:
	gQ = 4
	if gQ < l6 {
		goto it
	}
	dF = gQ
iu:
	if l6 < dF {
		goto iv
	}
	b9 = l6
iw:
	gR = 4
	if gR < b9 {
		goto ix
	}
	ca = gR
iy:
	if 16777217 <= b9 {
		goto iz
	}
	cb = ca << 3
	gS = cb + 16
	if uint32(gS) < 8193 {
		goto iA
	}
	kj = Fn2534(m, gS, 72)
	a = m.M
	g = kj
da:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[67]))
	cd = gW + g
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ca
	gX = g + 16
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(cd))) = l6
	if cb == gV {
		goto iB
	}
	base.MemoryFill(m, gW+gX, int32(0), cb)
iB:
	if 1 <= l6 {
		goto iC
	}
	gf = -2251799813685248
	goto K
dy:
	mD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mG
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+448, b+432)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto b
dx:
	if 1 <= l6 {
		goto iD
	}
	gg = -2251799813685248
	goto J
dw:
	if 1 <= l6 {
		goto iE
	}
	gi = -2251799813685248
	goto G
dv:
	b3 = 0
	if b3 < l6 {
		goto iF
	}
	dC = 4
iG:
	if b3 < dC {
		goto iH
	}
	b4 = b3
iI:
	gH = 4
	if gH < b4 {
		goto iJ
	}
	b5 = gH
iK:
	if 16777217 <= b4 {
		goto iL
	}
	b6 = b5 << 3
	gI = b6 + 16
	if uint32(gI) < 8193 {
		goto iM
	}
	kc = Fn2534(m, gI, 72)
	a = m.M
	f = kc
db:
	gL = 0
	gM = *(*int32)(unsafe.Add(a, _consts[67]))
	b8 = gM + f
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = gL
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	gN = f + 16
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(b8))) = b3
	if b6 == gL {
		goto iN
	}
	base.MemoryFill(m, gM+gN, int32(0), b6)
iN:
	if l6 < 1 {
		goto iO
	}
	gO = l6
	dE = l7
iP:
	z = *(*int64)(unsafe.Add(a, uint32(dE)))
	if 18444492273895866367 < uint64(z) {
		goto iQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = z
dc:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mx
	Fn2617(m, b+5952, f, b+304)
	a = m.M
	gP = gO + -1
	if gP != 0 {
		gO = gP
		dE = dE + 8
		goto iP
	}
iO:
	jF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = jF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = base.F64_convert_i32_u(f)
	my = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jF
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+288, b+272, b+256)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto b
du:
	if 1 <= l6 {
		goto iR
	}
	gj = -2251799813685248
	goto F
dt:
	bX = 0
	if bX < l6 {
		goto iS
	}
	dz = 4
iT:
	if bX < dz {
		goto iU
	}
	bY = bX
iV:
	gy = 4
	if gy < bY {
		goto iW
	}
	bZ = gy
iX:
	if 16777217 <= bY {
		goto iY
	}
	b0 = bZ << 3
	gz = b0 + 16
	if uint32(gz) < 8193 {
		goto iZ
	}
	j6 = Fn2534(m, gz, 72)
	a = m.M
	e = j6
dd:
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[67]))
	b2 = gD + e
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = bZ
	gE = e + 16
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(b2))) = bX
	if b0 == gC {
		goto i0
	}
	base.MemoryFill(m, gD+gE, int32(0), b0)
i0:
	if l6 < 1 {
		goto i1
	}
	gF = l6
	dB = l7
i2:
	y = *(*int64)(unsafe.Add(a, uint32(dB)))
	if 18444492273895866367 < uint64(y) {
		goto i3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = y
de:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mu
	Fn2617(m, b+5952, e, b+160)
	a = m.M
	gG = gF + -1
	if gG != 0 {
		gF = gG
		dB = dB + 8
		goto i2
	}
i1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = base.F64_convert_i32_u(e)
	jE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jE
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mv
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l3, b+144)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto b
ds:
	bR = 0
	if bR < l6 {
		goto i4
	}
	dw = 4
i5:
	if bR < dw {
		goto i6
	}
	bS = bR
i7:
	gp = 4
	if gp < bS {
		goto i8
	}
	bT = gp
i9:
	if 16777217 <= bS {
		goto ja
	}
	bU = bT << 3
	gq = bU + 16
	if uint32(gq) < 8193 {
		goto jb
	}
	j0 = Fn2534(m, gq, 72)
	a = m.M
	d = j0
df:
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[67]))
	bW = gu + d
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bT
	gv = d + 16
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(bW))) = bR
	if bU == gt {
		goto jc
	}
	base.MemoryFill(m, gu+gv, int32(0), bU)
jc:
	if l6 < 1 {
		goto jd
	}
	gw = l6
	dy = l7
je:
	x = *(*int64)(unsafe.Add(a, uint32(dy)))
	if 18444492273895866367 < uint64(x) {
		goto jf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = x
dg:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	Fn2617(m, b+5952, d, b+128)
	a = m.M
	gx = gw + -1
	if gx != 0 {
		gw = gx
		dy = dy + 8
		goto je
	}
jd:
	jD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = jD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(d)
	mo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+112, b+96, b+80)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto b
i4:
	dw = l6
	goto i5
i6:
	bS = dw
	goto i7
i8:
	bT = bS
	goto i9
ja:
	Fn2602(m, base.I64_extend_i32_u(bT))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bU+23)>>3))+uint32(_consts[660]))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(gr<<1)+uint32(_consts[240]))))
	dx = gr * 12
	bV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[241])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[242])))
	if !(uint32(j1) <= uint32(bV)) {
		*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[241]))) = bV + gs
		j2 = *(*int32)(unsafe.Add(a, _consts[243]))
		j3 = 72
		*(*uint8)(unsafe.Add(a, uint32(j2+int32(uint32(bV)>>4)))) = uint8(j3)
		d = bV
		goto df
	}
	j4 = Fn2534(m, gs, 72)
	a = m.M
	d = j4
	goto df
jf:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto dg
a:
	return
iS:
	dz = l6
	goto iT
iU:
	bY = dz
	goto iV
iW:
	bZ = bY
	goto iX
iY:
	Fn2602(m, base.I64_extend_i32_u(bZ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b0+23)>>3))+uint32(_consts[660]))))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(gA<<1)+uint32(_consts[240]))))
	dA = gA * 12
	b1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[241])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[242])))
	if !(uint32(j7) <= uint32(b1)) {
		*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[241]))) = b1 + gB
		j8 = *(*int32)(unsafe.Add(a, _consts[243]))
		j9 = 72
		*(*uint8)(unsafe.Add(a, uint32(j8+int32(uint32(b1)>>4)))) = uint8(j9)
		e = b1
		goto dd
	}
	ka = Fn2534(m, gB, 72)
	a = m.M
	e = ka
	goto dd
i3:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto de
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto de
iR:
	Z = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Z
		goto c
	}
	if Z&4398046511104 == 0 {
		gj = Z
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
	goto c
iF:
	dC = l6
	goto iG
iH:
	b4 = dC
	goto iI
iJ:
	b5 = b4
	goto iK
iL:
	Fn2602(m, base.I64_extend_i32_u(b5))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6+23)>>3))+uint32(_consts[660]))))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ<<1)+uint32(_consts[240]))))
	dD = gJ * 12
	b7 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[241])))
	kd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[242])))
	if !(uint32(kd) <= uint32(b7)) {
		*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[241]))) = b7 + gK
		ke = *(*int32)(unsafe.Add(a, _consts[243]))
		kf = 72
		*(*uint8)(unsafe.Add(a, uint32(ke+int32(uint32(b7)>>4)))) = uint8(kf)
		f = b7
		goto db
	}
	kg = Fn2534(m, gK, 72)
	a = m.M
	f = kg
	goto db
iQ:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto dc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto dc
iE:
	aa = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aa)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = aa
		goto e
	}
	if aa&4398046511104 == 0 {
		gi = aa
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
	goto e
iD:
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ab)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = ab
		goto f
	}
	if ab&4398046511104 == 0 {
		gg = ab
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
	goto f
it:
	dF = l6
	goto iu
iv:
	b9 = dF
	goto iw
ix:
	ca = b9
	goto iy
iz:
	Fn2602(m, base.I64_extend_i32_u(ca))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cb+23)>>3))+uint32(_consts[660]))))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT<<1)+uint32(_consts[240]))))
	dG = gT * 12
	cc = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[241])))
	kk = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[242])))
	if !(uint32(kk) <= uint32(cc)) {
		*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[241]))) = cc + gU
		kl = *(*int32)(unsafe.Add(a, _consts[243]))
		km = 72
		*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(cc)>>4)))) = uint8(km)
		g = cc
		goto da
	}
	kn = Fn2534(m, gU, 72)
	a = m.M
	g = kn
	goto da
iC:
	dH = 0
	dI = l7
jg:
	A = *(*int64)(unsafe.Add(a, uint32(dI)))
	if 18444492273895866367 < uint64(A) {
		goto jh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = A
dh:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mI
	Fn2609(m, g, dH, b+528)
	a = m.M
	gY = dH + 1
	if l6 != gY {
		dH = gY
		dI = dI + 8
		goto jg
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ac) {
		goto ji
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = ac
	goto g
jh:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto dh
ji:
	if ac&4398046511104 == 0 {
		gf = ac
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
	goto g
ih:
	dJ = l6
	goto ii
ij:
	cf = dJ
	goto ik
il:
	cg = cf
	goto im
in:
	Fn2602(m, base.I64_extend_i32_u(cg))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
io:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ch+23)>>3))+uint32(_consts[660]))))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g1<<1)+uint32(_consts[240]))))
	dK = g1 * 12
	ci = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[241])))
	kp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[242])))
	if !(uint32(kp) <= uint32(ci)) {
		*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[241]))) = ci + g2
		kq = *(*int32)(unsafe.Add(a, _consts[243]))
		kr = 72
		*(*uint8)(unsafe.Add(a, uint32(kq+int32(uint32(ci)>>4)))) = uint8(kr)
		h = ci
		goto c8
	}
	ks = Fn2534(m, g2, 72)
	a = m.M
	h = ks
	goto c8
is:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto c9
h6:
	dM = l6
	goto h7
h8:
	ck = dM
	goto h9
ia:
	cl = ck
	goto ib
ic:
	Fn2602(m, base.I64_extend_i32_u(cl))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
id:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cm+23)>>3))+uint32(_consts[660]))))
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[240]))))
	dN = hb * 12
	cn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[241])))
	kv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[242])))
	if !(uint32(kv) <= uint32(cn)) {
		*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[241]))) = cn + hc
		kw = *(*int32)(unsafe.Add(a, _consts[243]))
		kx = 72
		*(*uint8)(unsafe.Add(a, uint32(kw+int32(uint32(cn)>>4)))) = uint8(kx)
		i = cn
		goto c7
	}
	ky = Fn2534(m, hc, 72)
	a = m.M
	i = ky
	goto c7
ig:
	dO = l7
	dP = 0
jj:
	C = *(*int64)(unsafe.Add(a, uint32(dO)))
	if 18444492273895866367 < uint64(C) {
		goto jk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = C
di:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mP
	Fn2609(m, i, dP, b+656)
	a = m.M
	hg = dP + 1
	if l6 != hg {
		dO = dO + 8
		dP = hg
		goto jj
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ad) {
		goto jl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = ad
	goto h
jk:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto di
jl:
	if ad&4398046511104 == 0 {
		gd = ad
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	goto h
hV:
	dR = hh
	goto hW
hX:
	cp = dR
	goto hY
hZ:
	cq = cp
	goto h0
h1:
	Fn2602(m, base.I64_extend_i32_u(cq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cr+23)>>3))+uint32(_consts[660]))))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<1)+uint32(_consts[240]))))
	dS = hk * 12
	cs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[241])))
	kA = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[242])))
	if !(uint32(kA) <= uint32(cs)) {
		*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[241]))) = cs + hl
		kB = *(*int32)(unsafe.Add(a, _consts[243]))
		kC = 72
		*(*uint8)(unsafe.Add(a, uint32(kB+int32(uint32(cs)>>4)))) = uint8(kC)
		j = cs
		goto c5
	}
	kD = Fn2534(m, hl, 72)
	a = m.M
	j = kD
	goto c5
h5:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto c6
hL:
	dU = l6
	goto hM
hN:
	cu = dU
	goto hO
hP:
	cv = cu
	goto hQ
hR:
	Fn2602(m, base.I64_extend_i32_u(cv))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cw+23)>>3))+uint32(_consts[660]))))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu<<1)+uint32(_consts[240]))))
	dV = hu * 12
	cx = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[241])))
	kF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[242])))
	if !(uint32(kF) <= uint32(cx)) {
		*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[241]))) = cx + hv
		kG = *(*int32)(unsafe.Add(a, _consts[243]))
		kH = 72
		*(*uint8)(unsafe.Add(a, uint32(kG+int32(uint32(cx)>>4)))) = uint8(kH)
		k = cx
		goto c4
	}
	kI = Fn2534(m, hv, 72)
	a = m.M
	k = kI
	goto c4
hU:
	dW = l7
	dX = 0
jm:
	E = *(*int64)(unsafe.Add(a, uint32(dW)))
	if 18444492273895866367 < uint64(E) {
		goto jn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = E
dj:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mT
	Fn2609(m, k, dX, b+832)
	a = m.M
	hz = dX + 1
	if l6 != hz {
		dW = dW + 8
		dX = hz
		goto jm
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ae) {
		goto jo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = ae
	goto i
jn:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto dj
jo:
	if ae&4398046511104 == 0 {
		ga = ae
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
	goto i
hA:
	dZ = l6 + -1
	goto hB
hC:
	cz = dZ
	goto hD
hE:
	cA = cz
	goto hF
hG:
	Fn2602(m, base.I64_extend_i32_u(cA))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cB+23)>>3))+uint32(_consts[660]))))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(hC<<1)+uint32(_consts[240]))))
	d0 = hC * 12
	cC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[241])))
	kK = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[242])))
	if !(uint32(kK) <= uint32(cC)) {
		*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[241]))) = cC + hD
		kL = *(*int32)(unsafe.Add(a, _consts[243]))
		kM = 72
		*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(cC)>>4)))) = uint8(kM)
		l = cC
		goto c2
	}
	kN = Fn2534(m, hD, 72)
	a = m.M
	l = kN
	goto c2
hK:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto c3
ho:
	d2 = l6
	goto hp
hq:
	cF = d2
	goto hr
hs:
	cG = cF
	goto ht
hu:
	Fn2602(m, base.I64_extend_i32_u(cG))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cH+23)>>3))+uint32(_consts[660]))))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(hL<<1)+uint32(_consts[240]))))
	d3 = hL * 12
	cI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[241])))
	kP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[242])))
	if !(uint32(kP) <= uint32(cI)) {
		*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[241]))) = cI + hM
		kQ = *(*int32)(unsafe.Add(a, _consts[243]))
		kR = 72
		*(*uint8)(unsafe.Add(a, uint32(kQ+int32(uint32(cI)>>4)))) = uint8(kR)
		n = cI
		goto c0
	}
	kS = Fn2534(m, hM, 72)
	a = m.M
	n = kS
	goto c0
hz:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto c1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto c1
hd:
	d6 = l6 + -1
	goto he
hf:
	cK = d6
	goto hg
hh:
	cL = cK
	goto hi
hj:
	Fn2602(m, base.I64_extend_i32_u(cL))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cM+23)>>3))+uint32(_consts[660]))))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(hU<<1)+uint32(_consts[240]))))
	d7 = hU * 12
	cN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[241])))
	kV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[242])))
	if !(uint32(kV) <= uint32(cN)) {
		*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[241]))) = cN + hV
		kW = *(*int32)(unsafe.Add(a, _consts[243]))
		kX = 72
		*(*uint8)(unsafe.Add(a, uint32(kW+int32(uint32(cN)>>4)))) = uint8(kX)
		o = cN
		goto cY
	}
	kY = Fn2534(m, hV, 72)
	a = m.M
	o = kY
	goto cY
hn:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto cZ
g2:
	ea = cP
	goto g3
g4:
	cQ = ea
	goto g5
g6:
	cR = cQ
	goto g7
g8:
	Fn2602(m, base.I64_extend_i32_u(cR))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS+23)>>3))+uint32(_consts[660]))))
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(h4<<1)+uint32(_consts[240]))))
	eb = h4 * 12
	cT = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[241])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[242])))
	if !(uint32(k1) <= uint32(cT)) {
		*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[241]))) = cT + h5
		k2 = *(*int32)(unsafe.Add(a, _consts[243]))
		k3 = 72
		*(*uint8)(unsafe.Add(a, uint32(k2+int32(uint32(cT)>>4)))) = uint8(k3)
		p = cT
		goto cW
	}
	k4 = Fn2534(m, h5, 72)
	a = m.M
	p = k4
	goto cW
hc:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto cX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto cX
gR:
	ee = l6 + -1
	goto gS
gT:
	cV = ee
	goto gU
gV:
	cW = cV
	goto gW
gX:
	Fn2602(m, base.I64_extend_i32_u(cW))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cX+23)>>3))+uint32(_consts[660]))))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(id<<1)+uint32(_consts[240]))))
	ef = id * 12
	cY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[241])))
	k7 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[242])))
	if !(uint32(k7) <= uint32(cY)) {
		*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[241]))) = cY + ie
		k8 = *(*int32)(unsafe.Add(a, _consts[243]))
		k9 = 72
		*(*uint8)(unsafe.Add(a, uint32(k8+int32(uint32(cY)>>4)))) = uint8(k9)
		q = cY
		goto cU
	}
	la = Fn2534(m, ie, 72)
	a = m.M
	q = la
	goto cU
g1:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto cV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto cV
gQ:
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(af)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = af
		goto j
	}
	if af&4398046511104 == 0 {
		f1 = af
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	goto j
gP:
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ag)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ag
		goto k
	}
	if ag&4398046511104 == 0 {
		f0 = ag
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
	goto k
gO:
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = ah
		goto l
	}
	if ah&4398046511104 == 0 {
		fV = ah
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
	goto l
gN:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = ai
		goto m
	}
	if ai&4398046511104 == 0 {
		fU = ai
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
	goto m
gB:
	eh = l6
	goto gC
gD:
	c0 = eh
	goto gE
gF:
	c1 = c0
	goto gG
gH:
	Fn2602(m, base.I64_extend_i32_u(c1))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2+23)>>3))+uint32(_consts[660]))))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(io<<1)+uint32(_consts[240]))))
	ei = io * 12
	c3 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[241])))
	lc = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[242])))
	if !(uint32(lc) <= uint32(c3)) {
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[241]))) = c3 + ip
		ld = *(*int32)(unsafe.Add(a, _consts[243]))
		le = 72
		*(*uint8)(unsafe.Add(a, uint32(ld+int32(uint32(c3)>>4)))) = uint8(le)
		r = c3
		goto cS
	}
	lf = Fn2534(m, ip, 72)
	a = m.M
	r = lf
	goto cS
gM:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto cT
gr:
	el = l6
	goto gs
gt:
	c5 = el
	goto gu
gv:
	c6 = c5
	goto gw
gx:
	Fn2602(m, base.I64_extend_i32_u(c6))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c7+23)>>3))+uint32(_consts[660]))))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(ix<<1)+uint32(_consts[240]))))
	em = ix * 12
	c8 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[241])))
	li = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[242])))
	if !(uint32(li) <= uint32(c8)) {
		*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[241]))) = c8 + iy
		lj = *(*int32)(unsafe.Add(a, _consts[243]))
		lk = 72
		*(*uint8)(unsafe.Add(a, uint32(lj+int32(uint32(c8)>>4)))) = uint8(lk)
		s = c8
		goto cR
	}
	ll = Fn2534(m, iy, 72)
	a = m.M
	s = ll
	goto cR
gA:
	en = 0
	eo = l7
jp:
	L = *(*int64)(unsafe.Add(a, uint32(eo)))
	if 18444492273895866367 < uint64(L) {
		goto jq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = L
dk:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nh
	Fn2609(m, s, en, b+1664)
	a = m.M
	iC = en + 1
	if l6 != iC {
		en = iC
		eo = eo + 8
		goto jp
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(aj) {
		goto jr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = aj
	goto n
jq:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto dk
jr:
	if aj&4398046511104 == 0 {
		fR = aj
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aj)), float64(2.251799813685248e+15))
	goto n
gq:
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ak
		goto o
	}
	if ak&4398046511104 == 0 {
		fP = ak
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ak)), float64(2.251799813685248e+15))
	goto o
gf:
	ep = l6
	goto gg
gh:
	da = ep
	goto gi
gj:
	db = da
	goto gk
gl:
	Fn2602(m, base.I64_extend_i32_u(db))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dc+23)>>3))+uint32(_consts[660]))))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(iG<<1)+uint32(_consts[240]))))
	eq = iG * 12
	dd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[241])))
	ln = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[242])))
	if !(uint32(ln) <= uint32(dd)) {
		*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[241]))) = dd + iH
		lo = *(*int32)(unsafe.Add(a, _consts[243]))
		lp = 72
		*(*uint8)(unsafe.Add(a, uint32(lo+int32(uint32(dd)>>4)))) = uint8(lp)
		t = dd
		goto cQ
	}
	lq = Fn2534(m, iH, 72)
	a = m.M
	t = lq
	goto cQ
gp:
	er = 0
	es = l7
js:
	N = *(*int64)(unsafe.Add(a, uint32(es)))
	if 18444492273895866367 < uint64(N) {
		goto jt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = N
dl:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nj
	Fn2609(m, t, er, b+1824)
	a = m.M
	iL = er + 1
	if l6 != iL {
		er = iL
		es = es + 8
		goto js
	}
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(al) {
		goto ju
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = al
	goto p
jt:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto dl
ju:
	if al&4398046511104 == 0 {
		fN = al
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
	goto p
ge:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = am
		goto q
	}
	if am&4398046511104 == 0 {
		fH = am
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(am)), float64(2.251799813685248e+15))
	goto q
gd:
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = an
		goto r
	}
	if an&4398046511104 == 0 {
		fD = an
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(an)), float64(2.251799813685248e+15))
	goto r
gc:
	ao = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = ao
		goto s
	}
	if ao&4398046511104 == 0 {
		fy = ao
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	goto s
gb:
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = ap
		goto t
	}
	if ap&4398046511104 == 0 {
		fw = ap
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ap)), float64(2.251799813685248e+15))
	goto t
ga:
	aq = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = aq
		goto u
	}
	if aq&4398046511104 == 0 {
		fs = aq
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aq)), float64(2.251799813685248e+15))
	goto u
f0:
	et = l6
	goto f1
f2:
	df = et
	goto f3
f4:
	dg = df
	goto f5
f6:
	Fn2602(m, base.I64_extend_i32_u(dg))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dh+23)>>3))+uint32(_consts[660]))))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(iP<<1)+uint32(_consts[240]))))
	eu = iP * 12
	di = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[241])))
	lt = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[242])))
	if !(uint32(lt) <= uint32(di)) {
		*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[241]))) = di + iQ
		lu = *(*int32)(unsafe.Add(a, _consts[243]))
		lv = 72
		*(*uint8)(unsafe.Add(a, uint32(lu+int32(uint32(di)>>4)))) = uint8(lv)
		u = di
		goto cP
	}
	lw = Fn2534(m, iQ, 72)
	a = m.M
	u = lw
	goto cP
f9:
	ev = 0
	ew = l7
jv:
	O = *(*int64)(unsafe.Add(a, uint32(ew)))
	if 18444492273895866367 < uint64(O) {
		goto jw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = O
dm:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = nr
	Fn2609(m, u, ev, b+2496)
	a = m.M
	iU = ev + 1
	if l6 != iU {
		ev = iU
		ew = ew + 8
		goto jv
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ar) {
		goto jx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ar
	goto v
jw:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto dm
jx:
	if ar&4398046511104 == 0 {
		fr = ar
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ar)), float64(2.251799813685248e+15))
	goto v
fZ:
	as = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(as)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = as
		goto w
	}
	if as&4398046511104 == 0 {
		fo = as
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(as)), float64(2.251799813685248e+15))
	goto w
fY:
	at = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(at)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = at
		goto x
	}
	if at&4398046511104 == 0 {
		fk = at
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(at)), float64(2.251799813685248e+15))
	goto x
fX:
	au = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(au)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = au
		goto y
	}
	if au&4398046511104 == 0 {
		fd = au
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(au)), float64(2.251799813685248e+15))
	goto y
fW:
	av = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(av)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = av
		goto z
	}
	if av&4398046511104 == 0 {
		eZ = av
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(av)), float64(2.251799813685248e+15))
	goto z
fV:
	aw = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aw)) {
		*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aw
		goto A
	}
	if aw&4398046511104 == 0 {
		eN = aw
		goto cv
	}
	iV = b + 4016
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aw)), float64(2.251799813685248e+15))
	goto A
fU:
	ax = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ax)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ax
		goto B
	}
	if ax&4398046511104 == 0 {
		eE = ax
		goto cM
	}
	iW = b + 3824
	*(*int64)(unsafe.Add(a, uint32(iW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(iW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ax)), float64(2.251799813685248e+15))
	goto B
fI:
	ex = l6
	goto fJ
fK:
	dl = ex
	goto fL
fM:
	dm = dl
	goto fN
fO:
	Fn2602(m, base.I64_extend_i32_u(dm))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dn+23)>>3))+uint32(_consts[660]))))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iZ<<1)+uint32(_consts[240]))))
	ey = iZ * 12
	do = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[241])))
	ly = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[242])))
	if !(uint32(ly) <= uint32(do)) {
		*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[241]))) = do + i0
		lz = *(*int32)(unsafe.Add(a, _consts[243]))
		lA = 72
		*(*uint8)(unsafe.Add(a, uint32(lz+int32(uint32(do)>>4)))) = uint8(lA)
		v = do
		goto cN
	}
	lB = Fn2534(m, i0, 72)
	a = m.M
	v = lB
	goto cN
fT:
	if P&4398046511104 != 0 {
		i5 = b + 3680
		*(*int64)(unsafe.Add(a, uint32(i5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto cO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto cO
jy:
	X = b + 3616
	S = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(S) {
		goto jz
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(X))) = S
dn:
	if l6 == 3 {
		goto d9
	}
	Y = b + 3600
	T = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(T) {
		goto jA
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y))) = T
do:
	goto ea
jB:
	W = b + 3632
	R = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(R) {
		goto jC
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(W))) = R
dp:
	if 2 < uint32(l6) {
		goto jy
	}
	goto d8
d6:
	V = b + 3648
	Q = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(Q) {
		goto jD
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = Q
dq:
	if l6 != 1 {
		goto jB
	}
	goto d7
jD:
	if Q&4398046511104 != 0 {
		Fn2513(m, V, Q)
		a = m.M
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto dq
jC:
	if R&4398046511104 != 0 {
		Fn2513(m, W, R)
		a = m.M
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto dp
jz:
	if S&4398046511104 != 0 {
		Fn2513(m, X, S)
		a = m.M
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto dn
jA:
	if T&4398046511104 != 0 {
		Fn2513(m, Y, T)
		a = m.M
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto do
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(eF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(eF))
	goto cx
fA:
	if ay&4398046511104 == 0 {
		eF = ay
		goto cw
	}
	i7 = b + 3808
	*(*int64)(unsafe.Add(a, uint32(i7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ay)), float64(2.251799813685248e+15))
	goto cx
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = int64(uint64(eG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(base.I32_wrap_i64(eG))
	goto cz
fB:
	if az&4398046511104 == 0 {
		eG = az
		goto cy
	}
	i8 = b + 3792
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(az)), float64(2.251799813685248e+15))
	goto cz
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(eH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(eH))
	goto cB
fC:
	if aA&4398046511104 == 0 {
		eH = aA
		goto cA
	}
	i9 = b + 3776
	*(*int64)(unsafe.Add(a, uint32(i9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
	goto cB
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = int64(uint64(eI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(base.I32_wrap_i64(eI))
	goto cD
fD:
	if aB&4398046511104 == 0 {
		eI = aB
		goto cC
	}
	ja = b + 3760
	*(*int64)(unsafe.Add(a, uint32(ja)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ja))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
	goto cD
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = int64(uint64(eJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(eJ))
	goto cF
fE:
	if aC&4398046511104 == 0 {
		eJ = aC
		goto cE
	}
	jb = b + 3744
	*(*int64)(unsafe.Add(a, uint32(jb)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
	goto cF
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(eK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(eK))
	goto cH
fF:
	if aD&4398046511104 == 0 {
		eK = aD
		goto cG
	}
	jc = b + 3728
	*(*int64)(unsafe.Add(a, uint32(jc)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
	goto cH
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(eL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(eL))
	goto cJ
fG:
	if aE&4398046511104 == 0 {
		eL = aE
		goto cI
	}
	jd = b + 3712
	*(*int64)(unsafe.Add(a, uint32(jd)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(eM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(eM))
	goto cL
fH:
	if aF&4398046511104 == 0 {
		eM = aF
		goto cK
	}
	je = b + 3696
	*(*int64)(unsafe.Add(a, uint32(je)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(je))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
	goto cL
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(eO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(eO))
	goto ca
fp:
	if aG&4398046511104 == 0 {
		eO = aG
		goto b9
	}
	jf = b + 4000
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
	goto ca
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = int64(uint64(eP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(eP))
	goto cc
fq:
	if aH&4398046511104 == 0 {
		eP = aH
		goto cb
	}
	jg = b + 3984
	*(*int64)(unsafe.Add(a, uint32(jg)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
	goto cc
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = int64(uint64(eQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(base.I32_wrap_i64(eQ))
	goto ce
fr:
	if aI&4398046511104 == 0 {
		eQ = aI
		goto cd
	}
	jh = b + 3968
	*(*int64)(unsafe.Add(a, uint32(jh)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
	goto ce
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(eR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(eR))
	goto cg
fs:
	if aJ&4398046511104 == 0 {
		eR = aJ
		goto cf
	}
	ji = b + 3952
	*(*int64)(unsafe.Add(a, uint32(ji)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ji))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
	goto cg
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(eS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(eS))
	goto ci
ft:
	if aK&4398046511104 == 0 {
		eS = aK
		goto ch
	}
	jj = b + 3936
	*(*int64)(unsafe.Add(a, uint32(jj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
	goto ci
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = int64(uint64(eT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(eT))
	goto ck
fu:
	if aL&4398046511104 == 0 {
		eT = aL
		goto cj
	}
	jk = b + 3920
	*(*int64)(unsafe.Add(a, uint32(jk)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
	goto ck
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(eU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(eU))
	goto cm
fv:
	if aM&4398046511104 == 0 {
		eU = aM
		goto cl
	}
	jl = b + 3904
	*(*int64)(unsafe.Add(a, uint32(jl)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
	goto cm
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(eV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(eV))
	goto co
fw:
	if aN&4398046511104 == 0 {
		eV = aN
		goto cn
	}
	jm = b + 3888
	*(*int64)(unsafe.Add(a, uint32(jm)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	goto co
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(eW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(eW))
	goto cq
fx:
	if aO&4398046511104 == 0 {
		eW = aO
		goto cp
	}
	jn = b + 3872
	*(*int64)(unsafe.Add(a, uint32(jn)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
	goto cq
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(eX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(eX))
	goto cs
fy:
	if aP&4398046511104 == 0 {
		eX = aP
		goto cr
	}
	jo = b + 3856
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
	goto cs
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = int64(uint64(eY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(eY))
	goto cu
fz:
	if aQ&4398046511104 == 0 {
		eY = aQ
		goto ct
	}
	jp = b + 3840
	*(*int64)(unsafe.Add(a, uint32(jp)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
	goto cu
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = int64(uint64(e0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e0))
	goto bJ
fc:
	if aR&4398046511104 == 0 {
		e0 = aR
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
	goto bJ
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = int64(uint64(e1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e1))
	goto bL
fd:
	if aS&4398046511104 == 0 {
		e1 = aS
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
	goto bL
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = int64(uint64(e2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e2))
	goto bN
fe:
	if aT&4398046511104 == 0 {
		e2 = aT
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aT)), float64(2.251799813685248e+15))
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = int64(uint64(e3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e3))
	goto bP
ff:
	if aU&4398046511104 == 0 {
		e3 = aU
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aU)), float64(2.251799813685248e+15))
	goto bP
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = int64(uint64(e4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e4))
	goto bR
fg:
	if aV&4398046511104 == 0 {
		e4 = aV
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aV)), float64(2.251799813685248e+15))
	goto bR
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = int64(uint64(e5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e5))
	goto bT
fh:
	if aW&4398046511104 == 0 {
		e5 = aW
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = int64(uint64(e6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e6))
	goto bV
fi:
	if aX&4398046511104 == 0 {
		e6 = aX
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
	goto bV
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = int64(uint64(e7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e7))
	goto bX
fj:
	if aY&4398046511104 == 0 {
		e7 = aY
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
	goto bX
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = int64(uint64(e8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e8))
	goto bZ
fk:
	if aZ&4398046511104 == 0 {
		e8 = aZ
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aZ)), float64(2.251799813685248e+15))
	goto bZ
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(e9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(e9))
	goto b1
fl:
	if a0&4398046511104 == 0 {
		e9 = a0
		goto b0
	}
	jq = b + 4080
	*(*int64)(unsafe.Add(a, uint32(jq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
	goto b1
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = int64(uint64(fa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(fa))
	goto b3
fm:
	if a1&4398046511104 == 0 {
		fa = a1
		goto b2
	}
	jr = b + 4064
	*(*int64)(unsafe.Add(a, uint32(jr)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jr))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
	goto b3
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = int64(uint64(fb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(base.I32_wrap_i64(fb))
	goto b5
fn:
	if a2&4398046511104 == 0 {
		fb = a2
		goto b4
	}
	js = b + 4048
	*(*int64)(unsafe.Add(a, uint32(js)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(js))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
	goto b5
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(fc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(fc))
	goto b7
fo:
	if a3&4398046511104 == 0 {
		fc = a3
		goto b6
	}
	jt = b + 4032
	*(*int64)(unsafe.Add(a, uint32(jt)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
	goto b7
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = int64(uint64(fe)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fe))
	goto bw
e6:
	if a4&4398046511104 == 0 {
		fe = a4
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = int64(uint64(ff)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ff))
	goto by
e7:
	if a5&4398046511104 == 0 {
		ff = a5
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
	goto by
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = int64(uint64(fg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fg))
	goto bA
e8:
	if a6&4398046511104 == 0 {
		fg = a6
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = int64(uint64(fh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fh))
	goto bC
e9:
	if a7&4398046511104 == 0 {
		fh = a7
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a7)), float64(2.251799813685248e+15))
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = int64(uint64(fi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fi))
	goto bE
fa:
	if a8&4398046511104 == 0 {
		fi = a8
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = int64(uint64(fj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fj))
	goto bG
fb:
	if a9&4398046511104 == 0 {
		fj = a9
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
	goto bG
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = int64(uint64(fl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fl))
	goto bp
e3:
	if ba&4398046511104 == 0 {
		fl = ba
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ba)), float64(2.251799813685248e+15))
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = int64(uint64(fm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fm))
	goto br
e4:
	if bb&4398046511104 == 0 {
		fm = bb
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bb)), float64(2.251799813685248e+15))
	goto br
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = int64(uint64(fn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fn))
	goto bt
e5:
	if bc&4398046511104 == 0 {
		fn = bc
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bc)), float64(2.251799813685248e+15))
	goto bt
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = int64(uint64(fp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fp))
	goto bk
e1:
	if bd&4398046511104 == 0 {
		fp = bd
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bd)), float64(2.251799813685248e+15))
	goto bk
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = int64(uint64(fq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fq))
	goto bm
e2:
	if be&4398046511104 == 0 {
		fq = be
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(be)), float64(2.251799813685248e+15))
	goto bm
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = int64(uint64(ft)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ft))
	goto bc
eY:
	if bf&4398046511104 == 0 {
		ft = bf
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bf)), float64(2.251799813685248e+15))
	goto bc
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = int64(uint64(fu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fu))
	goto be
eZ:
	if bg&4398046511104 == 0 {
		fu = bg
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bg)), float64(2.251799813685248e+15))
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = int64(uint64(fv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fv))
	goto bg
e0:
	if bh&4398046511104 == 0 {
		fv = bh
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bh)), float64(2.251799813685248e+15))
	goto bg
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = int64(uint64(fx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fx))
	goto a9
eX:
	if bi&4398046511104 == 0 {
		fx = bi
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bi)), float64(2.251799813685248e+15))
	goto a9
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = int64(uint64(fz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fz))
	goto a0
eT:
	if bj&4398046511104 == 0 {
		fz = bj
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bj)), float64(2.251799813685248e+15))
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = int64(uint64(fA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fA))
	goto a2
eU:
	if bk&4398046511104 == 0 {
		fA = bk
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bk)), float64(2.251799813685248e+15))
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = int64(uint64(fB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fB))
	goto a4
eV:
	if bl&4398046511104 == 0 {
		fB = bl
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bl)), float64(2.251799813685248e+15))
	goto a4
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = int64(uint64(fC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fC))
	goto a6
eW:
	if bm&4398046511104 == 0 {
		fC = bm
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bm)), float64(2.251799813685248e+15))
	goto a6
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = int64(uint64(fE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fE))
	goto aT
eQ:
	if bn&4398046511104 == 0 {
		fE = bn
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bn)), float64(2.251799813685248e+15))
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = int64(uint64(fF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fF))
	goto aV
eR:
	if bo&4398046511104 == 0 {
		fF = bo
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bo)), float64(2.251799813685248e+15))
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = int64(uint64(fG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fG))
	goto aX
eS:
	if bp&4398046511104 == 0 {
		fG = bp
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bp)), float64(2.251799813685248e+15))
	goto aX
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = int64(uint64(fI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fI))
	goto aI
eL:
	if bq&4398046511104 == 0 {
		fI = bq
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bq)), float64(2.251799813685248e+15))
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = int64(uint64(fJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fJ))
	goto aK
eM:
	if br&4398046511104 == 0 {
		fJ = br
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(br)), float64(2.251799813685248e+15))
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = int64(uint64(fK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fK))
	goto aM
eN:
	if bs&4398046511104 == 0 {
		fK = bs
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bs)), float64(2.251799813685248e+15))
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = int64(uint64(fL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fL))
	goto aO
eO:
	if bt&4398046511104 == 0 {
		fL = bt
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bt)), float64(2.251799813685248e+15))
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = int64(uint64(fM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fM))
	goto aQ
eP:
	if bu&4398046511104 == 0 {
		fM = bu
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
	goto aQ
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = int64(uint64(fO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fO))
	goto aF
eK:
	if bv&4398046511104 == 0 {
		fO = bv
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
	goto aF
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = int64(uint64(fQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fQ))
	goto aC
eJ:
	if bw&4398046511104 == 0 {
		fQ = bw
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
	goto aC
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = int64(uint64(fS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fS))
	goto ax
eH:
	if bx&4398046511104 == 0 {
		fS = bx
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bx)), float64(2.251799813685248e+15))
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = int64(uint64(fT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fT))
	goto az
eI:
	if by&4398046511104 == 0 {
		fT = by
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(by)), float64(2.251799813685248e+15))
	goto az
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = int64(uint64(fW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fW))
	goto an
eD:
	if bz&4398046511104 == 0 {
		fW = bz
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = int64(uint64(fX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fX))
	goto ap
eE:
	if bA&4398046511104 == 0 {
		fX = bA
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = int64(uint64(fY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fY))
	goto ar
eF:
	if bB&4398046511104 == 0 {
		fY = bB
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bB)), float64(2.251799813685248e+15))
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = int64(uint64(fZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fZ))
	goto at
eG:
	if bC&4398046511104 == 0 {
		fZ = bC
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bC)), float64(2.251799813685248e+15))
	goto at
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = int64(uint64(f2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f2))
	goto ah
eB:
	if bD&4398046511104 == 0 {
		f2 = bD
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bD)), float64(2.251799813685248e+15))
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = int64(uint64(f3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f3))
	goto aj
eC:
	if bE&4398046511104 == 0 {
		f3 = bE
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bE)), float64(2.251799813685248e+15))
	goto aj
ez:
	bF = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bF)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = bF
		goto af
	}
	if bF&4398046511104 == 0 {
		f4 = bF
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bF)), float64(2.251799813685248e+15))
	goto af
ev:
	bG = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bG)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = bG
		goto Z
	}
	if bG&4398046511104 == 0 {
		f5 = bG
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bG)), float64(2.251799813685248e+15))
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = int64(uint64(f6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f6))
	goto ab
ex:
	if bH&4398046511104 == 0 {
		f6 = bH
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bH)), float64(2.251799813685248e+15))
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = int64(uint64(f7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f7))
	goto ad
ey:
	if bI&4398046511104 == 0 {
		f7 = bI
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bI)), float64(2.251799813685248e+15))
	goto ad
et:
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bJ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = bJ
		goto X
	}
	if bJ&4398046511104 == 0 {
		f8 = bJ
		goto eu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bJ)), float64(2.251799813685248e+15))
	goto X
er:
	bK = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bK)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = bK
		goto V
	}
	if bK&4398046511104 == 0 {
		f9 = bK
		goto es
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bK)), float64(2.251799813685248e+15))
	goto V
ef:
	eA = l6
	goto eg
eh:
	dq = eA
	goto ei
ej:
	dr = dq
	goto ek
el:
	Fn2602(m, base.I64_extend_i32_u(dr))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds+23)>>3))+uint32(_consts[660]))))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(jx<<1)+uint32(_consts[240]))))
	eB = jx * 12
	dt = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[241])))
	mc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[242])))
	if !(uint32(mc) <= uint32(dt)) {
		*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[241]))) = dt + jy
		md = *(*int32)(unsafe.Add(a, _consts[243]))
		me = 72
		*(*uint8)(unsafe.Add(a, uint32(md+int32(uint32(dt)>>4)))) = uint8(me)
		w = dt
		goto P
	}
	mf = Fn2534(m, jy, 72)
	a = m.M
	w = mf
	goto P
eo:
	eC = l7
	eD = 0
jE:
	U = *(*int64)(unsafe.Add(a, uint32(eC)))
	if 18444492273895866367 < uint64(U) {
		goto jF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = U
dr:
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = sy
	Fn2609(m, w, eD, b+752)
	a = m.M
	jC = eD + 1
	if l6 != jC {
		eC = eC + 8
		eD = jC
		goto jE
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(bL) {
		goto jG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = bL
	goto Q
jF:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto dr
jG:
	if bL&4398046511104 == 0 {
		gb = bL
		goto ep
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bL)), float64(2.251799813685248e+15))
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = int64(uint64(gc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gc))
	goto S
eq:
	if bM&4398046511104 == 0 {
		gc = bM
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bM)), float64(2.251799813685248e+15))
	goto S
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = int64(uint64(ge)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ge))
	goto M
ee:
	if bN&4398046511104 == 0 {
		ge = bN
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bN)), float64(2.251799813685248e+15))
	goto M
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = int64(uint64(gh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gh))
	goto I
ed:
	if bO&4398046511104 == 0 {
		gh = bO
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bO)), float64(2.251799813685248e+15))
	goto I
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = int64(uint64(gk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gk))
	goto D
eb:
	if bP&4398046511104 == 0 {
		gk = bP
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bP)), float64(2.251799813685248e+15))
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = int64(uint64(gl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gl))
	goto d
ec:
	if bQ&4398046511104 == 0 {
		gl = bQ
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bQ)), float64(2.251799813685248e+15))
	goto d
	goto d
}
