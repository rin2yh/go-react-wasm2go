package p8

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p7"
	"unsafe"
)

func Fn18(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	if l1 == 0 {
		goto a
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		return
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, qc, qd, qe, qf, qg, qh, qi, bf, dQ, qj, qk, dR, ae, dS, dT int64
	var ql, qm, qn, qo, qp, qq, dU, bP, qr, qs, qt, dV, bg, qu, qv, qw int64
	var qx, qy, qz, qA, qB, qC, dW, af, dX, dY, dZ, d0, qD, qE, qF, qG int64
	var qH, qI, qJ, qK, d1, d2, d3, d4, qL, bQ, d5, d6, d7, d8, qM, bR int64
	var d9, ea, qN, qO, eb, ec, qP, qQ, ed, qR, qS, qT, ee, qU, qV, qW int64
	var qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int64
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, bS, ef, rq int64
	var rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG int64
	var rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, eg, bh, rU int64
	var rV, rW, rX, eh, ag, ei, ej, rY, rZ, r0, r1, r2, ek, bi, r3, r4 int64
	var r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk int64
	var sl, sm, sn, so, sp, sq, sr, ss, bT, el, st, su, em, ah, en, eo int64
	var sv, sw, sx, sy, sz, sA, ep, sB, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, eq, sV, sW, sX, er int64
	var ai, es, et, sY, sZ, s0, s1, s2, eu, s3, s4, s5, ev, s6, s7, s8 int64
	var ew, aj, ex, ey, s9, ta, tb, tc, td, ez, te, bU, tf, tg, th, ti int64
	var tj, eA, tk, tl, tm, eB, ak, eC, eD, tn, to, tp, tq, tr, ts, eE int64
	var tt, tu, tv, tw, eF, al, eG, eH, tx, ty, tz, tA, tB, eI, tC, tD int64
	var tE, bV, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, eJ, am, eK int64
	var eL, tQ, tR, tS, tT, tU, tV, eM, tW, tX, tY, tZ, t0, t1, t2, t3 int64
	var eN, t4, t5, t6, eO, an, eP, eQ, t7, t8, t9, ua, ub, uc, eR, ud int64
	var ue, uf, ug, uh, ui, uj, uk, ul, um, eS, eT, un, uo, up, uq, eU int64
	var ur, us, ut, uu, uv, eV, eW, uw, ux, uy, uz, uA, uB, uC, uD, uE int64
	var uF, uG, uH, uI, uJ, uK, uL, uM, uN, eX, uO, uP, uQ, uR, uS, uT int64
	var uU, uV, uW, uX, uY, uZ, eY, u0, u1, u2, eZ, ao, e0, e1, u3, u4 int64
	var u5, u6, u7, u8, e2, e3, e4, u9, va, vb, vc, vd, e5, ve, vf, vg int64
	var vh, vi, bW, vj, vk, e6, e7, vl, vm, bX, bY, vn, vo, vp, vq, vr int64
	var vs, vt, vu, vv, vw, e8, e9, vx, vy, fa, bj, vz, vA, vB, fb, ap int64
	var fc, fd, vC, vD, vE, vF, vG, vH, fe, bZ, vI, vJ, vK, ff, bk, vL int64
	var vM, vN, vO, vP, b0, fg, vQ, vR, fh, aq, fi, fj, vS, vT, vU, vV int64
	var vW, fk, vX, vY, vZ, fl, v0, v1, v2, fm, ar, fn, fo, v3, v4, v5 int64
	var v6, v7, fp, v8, v9, wa, wb, wc, b1, wd, fq, we, wf, wg, wh, wi int64
	var b2, wj, wk, wl, wm, fr, wn, wo, wp, fs, as, ft, fu, wq, wr, ws int64
	var wt, wu, wv, fv, ww, wx, fw, wy, wz, wA, fx, at, fy, fz, wB, wC int64
	var wD, wE, wF, fA, wG, wH, wI, b3, wJ, wK, wL, b4, wM, wN, wO, fB int64
	var fC, wP, wQ, wR, wS, b5, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2 int64
	var w3, w4, w5, fD, fE, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg int64
	var xh, xi, xj, xk, xl, fF, xm, xn, fG, fH, fI, fJ, xo, xp, xq, xr int64
	var xs, xt, xu, xv, fK, au, fL, fM, xw, xx, xy, xz, xA, xB, fN, xC int64
	var xD, xE, xF, xG, xH, xI, xJ, xK, xL, b6, b7, xM, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, b8, x2, x3, x4, b9 int64
	var x5, x6, x7, x8, x9, fO, ya, yb, yc, fP, av, fQ, fR, yd, ye, yf int64
	var yg, yh, yi, fS, yj, yk, yl, ym, fT, aw, fU, fV, yn, yo, yp, yq int64
	var yr, fW, ys, yt, yu, ca, yv, yw, yx, yy, yz, fX, yA, yB, yC, fY int64
	var ax, fZ, f0, yD, yE, yF, yG, yH, yI, f1, yJ, yK, f2, f3, yL, yM int64
	var yN, yO, yP, yQ, f4, yR, yS, yT, f5, ay, f6, f7, yU, yV, yW, yX int64
	var yY, yZ, f8, y0, y1, f9, ga, y2, y3, y4, y5, y6, y7, y8, y9, gb int64
	var za, zb, zc, gc, az, gd, ge, zd, ze, zf, zg, zh, zi, gf, gg, gh int64
	var zj, zk, gi, zl, zm, zn, gj, zo, zp, zq, gk, gl, zr, zs, gm, gn int64
	var zt, zu, zv, zw, zx, zy, cb, cc, zz, zA, zB, zC, zD, zE, zF, zG int64
	var zH, zI, gp, gq, zJ, zK, gr, gs, zL, zM, bl, gt, zN, zO, zP, gu int64
	var aA, gv, gw, zQ, zR, zS, zT, zU, zV, gx, cd, zW, zX, zY, gy, bm int64
	var zZ, z0, z1, z2, z3, z4, z5, ce, gz, z6, z7, gA, aB, gB, gC, z8 int64
	var z9, Aa, Ab, Ac, gD, Ad, Ae, Af, gE, Ag, Ah, Ai, gF, aC, gG, gH int64
	var Aj, Ak, Al, Am, An, gI, Ao, bn, gJ, Ap, Aq, Ar, As, gK, At, Au int64
	var Av, gL, aD, gM, gN, Aw, Ax, Ay, Az, AA, AB, gO, AC, AD, gP, AE int64
	var AF, AG, gQ, aE, gR, gS, AH, AI, AJ, AK, AL, gT, AM, AN, AO, cf int64
	var AP, AQ, AR, gU, gV, AS, AT, AU, AV, gW, gX, AW, AX, AY, AZ, cg int64
	var A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, gY, gZ, Bd int64
	var Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, g0 int64
	var Bt, Bu, g1, g2, g3, g4, Bv, Bw, Bx, By, g5, g6, Bz, BA, BB, BC int64
	var BD, BE, BF, BG, g7, g8, g9, ha, hb, BH, BI, BJ, BK, BL, BM, BN int64
	var hc, hd, he, BO, BP, BQ, BR, hf, aF, hg, hh, BS, BT, BU, BV, BW int64
	var BX, hi, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, ch, ci, B8, B9 int64
	var Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, cj, Co int64
	var Cp, Cq, Cr, Cs, Ct, hj, ck, Cu, Cv, Cw, Cx, Cy, hk, hl, Cz, CA int64
	var cl, CB, CC, CD, cm, CE, CF, CG, CH, CI, hm, CJ, CK, CL, hn, aG int64
	var ho, hp, CM, CN, CO, CP, CQ, CR, hq, CS, CT, hr, CU, CV, CW, hs int64
	var aH, ht, hu, CX, CY, CZ, C0, C1, hv, C2, C3, C4, cn, C5, C6, C7 int64
	var C8, C9, hw, Da, Db, Dc, hx, aI, hy, hz, Dd, De, Df, Dg, Dh, Di int64
	var hA, hB, hC, co, cp, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt int64
	var Du, hD, Dv, Dw, Dx, hE, aJ, hF, hG, Dy, Dz, DA, DB, DC, DD, hH int64
	var hI, hJ, cq, cr, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP int64
	var DQ, DR, hK, DS, DT, DU, hL, aK, hM, hN, DV, DW, DX, DY, DZ, D0 int64
	var hO, hP, hQ, D1, D2, hR, D3, D4, D5, hS, D6, D7, D8, hT, hU, D9 int64
	var Ea, hV, Eb, Ec, Ed, hW, aL, hX, hY, Ee, Ef, Eg, Eh, Ei, Ej, hZ int64
	var h0, h1, Ek, El, h2, Em, En, Eo, h3, Ep, Eq, Er, Es, Et, Eu, Ev int64
	var Ew, Ex, Ey, Ez, EA, EB, h4, EC, ED, EE, h5, aM, h6, h7, EF, EG int64
	var EH, EI, EJ, h8, EK, EL, EM, EN, EO, cs, EP, h9, EQ, ER, ES, ET int64
	var EU, EV, EW, EX, ia, ib, EY, EZ, ic, E0, E1, E2, E3, E4, E5, E6 int64
	var ct, E7, E8, E9, id, ie, Fa, Fb, ig, Fc, Fd, Fe, ih, Ff, Fg, Fh int64
	var ii, ij, Fi, Fj, ik, Fk, Fl, Fm, il, aN, im, in, Fn, Fo, Fp, Fq int64
	var Fr, io, Fs, Ft, Fu, Fv, Fw, cu, Fx, ip, Fy, Fz, FA, FB, FC, FD int64
	var FE, FF, FG, FH, FI, FJ, iq, FK, FL, FM, FN, FO, FP, FQ, cv, FR int64
	var FS, FT, ir, is, FU, FV, it, FW, FX, FY, iu, FZ, F0, F1, iv, iw int64
	var F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh int64
	var Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx int64
	var ix, iy, Gy, Gz, iz, GA, GB, GC, iA, aO, iB, iC, GD, GE, GF, GG int64
	var GH, iD, GI, GJ, GK, GL, GM, iE, iF, GN, GO, iG, GP, GQ, GR, GS int64
	var GT, GU, GV, GW, GX, iH, iI, GY, GZ, iJ, G1, G2, G3, G4, G5, G6 int64
	var G7, cw, G8, G9, Ha, iK, iL, Hb, Hc, iM, Hd, He, Hf, iN, Hg, Hh int64
	var Hi, iO, iP, Hj, Hk, iQ, Hl, Hm, Hn, iR, aP, iS, iT, Ho, Hp, Hq int64
	var Hr, Hs, iU, Ht, Hu, Hv, Hw, Hx, iV, iW, Hy, Hz, iX, HA, HB, HC int64
	var HD, HE, HF, HG, HH, HI, iY, iZ, HJ, HK, i0, HL, HM, HN, HO, HP int64
	var HQ, HR, cx, HS, HT, HU, i1, i2, HV, HW, i3, HX, HY, HZ, i4, H0 int64
	var H1, H2, i5, i6, i7, i8, H3, H4, i9, H5, H6, H7, ja, aQ, jb, jc int64
	var H8, H9, Ia, Ib, Ic, Id, jd, je, jf, Ie, If, jg, Ig, Ih, Ii, jh int64
	var Ij, Ik, Il, ji, jj, Im, In, Io, Ip, Iq, Ir, Is, It, Iu, Iv, Iw int64
	var Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ, IK, IL, IM int64
	var IN, IO, IP, IQ, IR, jk, jl, IS, IT, jm, IU, IV, IW, jn, aR, jo int64
	var jp, IX, IY, IZ, I0, I1, I2, jq, jr, js, I3, I4, jt, I5, I6, I7 int64
	var ju, I8, I9, Ja, jv, jw, jx, jy, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji int64
	var Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, jz, Js, Jt, Ju, Jv, jA, jB int64
	var Jw, Jx, jC, Jy, Jz, JA, jD, aS, jE, jF, JB, JC, JD, JE, JF, JG int64
	var JH, JI, JJ, JK, JL, JM, JN, JO, JP, jG, jH, JQ, JR, JS, JT, jI int64
	var jJ, JU, JV, jK, JW, JX, JY, jL, JZ, J0, J1, J2, J3, jM, jN, J4 int64
	var J5, J6, jO, jP, aT, jQ, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg int64
	var Kh, Ki, Kj, Kk, Kl, Km, jR, aU, jS, Kn, Ko, Kp, Kq, Kr, Ks, Kt int64
	var Ku, Kv, Kw, Kx, Ky, Kz, jT, jU, KA, KB, KC, KD, KE, KF, KG, KH int64
	var KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, jV, jW int64
	var KW, KX int64
	var KY, b, KZ, K0, K1, K2, U, K3, cy, K4, K5, d, jX, cz, K6, K7 int32
	var K8, jY, K9, La, Lb, cA, Lc, T, jZ, Ld, j0, cB, Le, Lf, Lg, Lh int32
	var Li, Lj, Lk, Ll, j1, j2, cC, bo, Lm, Ln, Lo, Lp, bp, Lq, Lr, bq int32
	var j3, j4, j5, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE int32
	var LF, LG, LH, LI, LJ, LK, LL, LM, LN, j6, j7, cD, br, LO, LP, LQ int32
	var LR, bs, LS, LT, bt, j8, j9, ka, LU, LV, LW, LX, cE, LY, LZ, e int32
	var kb, cF, L0, L2, L3, kc, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, kd, Mi int32
	var Mj, f, ke, cG, Mk, Ml, Mm, kf, Mn, Mo, Mp, Mq, Mr, Ms, kg, Mt int32
	var Mu, g, kh, cH, Mv, Mw, Mx, ki, My, Mz, kj, MA, MB, h, kk, cI int32
	var MC, MD, ME, kl, MF, MG, MH, km, MI, MJ, i, kn, cJ, MK, ML, MM int32
	var ko, MN, kp, MO, kq, MP, MQ, j, kr, cK, MR, MS, MT, ks, MU, kt int32
	var MV, MW, MX, ku, MY, MZ, k, kv, cL, M0, M1, M2, kw, M3, M4, M5 int32
	var M6, kx, M7, M8, l, ky, cM, M9, Na, Nb, kz, Nc, Nd, Ne, Nf, kA int32
	var kB, kC, Ng, kD, Nh, Ni, Nj, Nk, cN, Nl, Nm, Nn, No, Np, kE, Nq int32
	var Nr, n, kF, cO, Ns, Nt, Nu, kG, Nv, Nw, Nx, Ny, kH, kI, kJ, Nz int32
	var bu, NA, NB, NC, ND, NE, NF, NG, kK, V, cP, NH, NI, o, kL, cQ int32
	var NJ, NK, NL, kM, NM, NN, NO, NP, bv, NQ, NR, p, kN, cR, NS, NT int32
	var NU, kO, NV, NW, kP, NX, NY, q, kQ, cS, NZ, N0, N1, kR, N2, N3 int32
	var kS, kT, N4, a8, N5, N6, kU, N7, N8, r, kV, cT, N9, Oa, Ob, kW int32
	var Oc, kX, Od, kY, Oe, Of, s, kZ, cU, Og, Oh, Oi, k0, Oj, k1, Ok int32
	var Ol, k2, k3, Om, bw, On, Oo, Op, Oq, Or, Os, Ot, cV, Ou, Ov, k4 int32
	var k5, Ow, cW, Ox, Oy, Oz, t, k6, cX, OA, OB, OC, k7, OD, OE, OF int32
	var cY, OG, OH, OI, OJ, OK, k8, OL, OM, u, k9, cZ, ON, OO, OP, la int32
	var OQ, lb, OR, lc, OS, OT, v, ld, c0, OU, OV, OW, le, OX, lf, OY int32
	var OZ, lg, O0, O1, w, lh, c1, O2, O3, O4, li, O5, O6, O7, O8, lj int32
	var O9, Pa, x, lk, c2, Pb, Pc, Pd, ll, Pe, Pf, Pg, Ph, lm, Pi, Pj int32
	var y, ln, c3, Pk, Pl, Pm, lo, Pn, Po, Pp, Pq, lp, lq, lr, Pr, Ps int32
	var Pt, Pu, Pv, Pw, Px, Py, Pz, PA, ls, W, c4, PB, PC, z, lt, c5 int32
	var PD, PE, PF, lu, PG, PH, PI, PJ, bx, PK, PL, A, lv, c6, PM, PN int32
	var PO, lw, PP, PQ, lx, PR, PS, B, ly, c7, PT, PU, PV, lz, PW, PX int32
	var PY, lA, PZ, P0, C, lB, c8, P1, P2, P3, lC, P4, lD, P5, lE, P6 int32
	var P7, D, lF, c9, P8, P9, Qa, lG, Qb, lH, Qc, lI, lJ, Qd, by, lK int32
	var lL, Qe, bz, Qf, Qg, Qh, Qi, Qj, Qk, Ql, da, Qm, Qn, lM, lN, Qo int32
	var lO, lP, Qp, db, Qq, Qr, Qs, X, lQ, lR, Qt, bA, Qu, Qv, Qw, Qx int32
	var Qy, E, lS, dc, Qz, QA, QB, lT, QC, QD, QE, dd, QF, QG, QH, QI int32
	var QJ, QK, QL, QM, QN, QO, lU, QP, QQ, F, lV, de, QR, QS, QT, lW int32
	var QU, lX, QV, lY, QW, QX, G, lZ, df, QY, QZ, Q0, l7, Q1, l8, Q2 int32
	var Q3, l9, Q4, Q5, H, ma, dg, Q6, Q7, Q8, mb, Q9, Ra, Rb, Rc, mc int32
	var Rd, Re, I, md, dh, Rf, Rg, Rh, me, Ri, Rj, Rk, Rl, mf, Rm, Rn int32
	var J, mg, di, Ro, Rp, Rq, mh, Rr, Rs, Rt, Ru, mi, mj, mk, Rv, Rw int32
	var ml, Rx, Ry, K, mm, dj, Rz, RA, RB, mn, RC, mo, RD, RE, RF, mp int32
	var mq, mr, RG, RH, RI, RJ, RK, RL, RM, RN, RO, RP, RQ, RR, RS, RT int32
	var RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, ms, R4, R5, L, mt, dk int32
	var R6, R7, R8, mu, R9, mv, Sa, mw, mx, Sb, bB, Sc, Sd, Y, my, mz int32
	var Se, bC, Sf, Sg, Sh, Si, mA, mB, mC, Sj, Sk, mD, Sl, Sm, N, mE int32
	var dl, Sn, So, Sp, mF, Sq, mG, Sr, mH, mI, Ss, bD, St, Su, Z, mJ int32
	var mK, Sv, bE, Sw, Sx, Sy, Sz, mL, mM, mN, SA, SB, SC, SD, SE, bF int32
	var SF, SG, SH, SI, SJ, SK, SL, SM, SN, SO, SP, SQ, SR, SS, mO, ST int32
	var SU, O, mP, dm, SV, SW, SX, mQ, SY, mR, SZ, S0, aa, mS, mT, S1 int32
	var a9, S2, S3, ab, mU, mV, S4, bG, S5, S6, S7, S8, mW, mX, mY, S9 int32
	var Ta, mZ, Tb, Tc, P, m0, dn, Td, Te, Tf, m1, Tg, m2, Th, Ti, ac int32
	var m3, m4, Tj, ba, Tk, Tl, ad, m5, m6, Tm, bH, Tn, To, Tp, Tq, m7 int32
	var m8, m9, Tr, Ts, Tt, Tu, na, Tv, Tw, Q, nb, do, Tx, Ty, Tz, nc int32
	var TA, TB, TC, TD, nd, ne, nf, TE, TF, TG, TH, TI, TJ, TK, TL, TM int32
	var TN, TO, TP, TQ, TR, TS, TT, TU, TV, ng, TW, TX, R, nh, dp, TY int32
	var TZ, T0, ni, T1, T2, T3, T4, nj, nk, nl, T5, T6, T7, T8, T9, Ua int32
	var nm, nn, no, np, bI, Ub, dq, Uc, Ud, dr, Ue, Uf, S, nq, ds, Ug int32
	var Uh, Ui, nr, ns, Uj, Uk, Ul, Um, Un, Uo, Up, nt, nu, nv, nw, Uq int32
	var Ur, nx, Us, bJ, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, UC, UD, UE int32
	var UF, UG, UH, UI, UJ int32
	var UK, aV, UL, UM, UN, ny, UO, UP, nz, nA, UQ, UR, US, nB, nC, bb float64
	var bc, UT, UU, UV, UW, UX, dt, UY, UZ, U0, U1, U2, nD, nE, U3, U4 float64
	var U5, nF, bK, nG, U6, U7, nH, nI, nJ, nK, U8, U9, Va, Vb, Vc, nL float64
	var nM, Vd, Ve, nN, nO, Vf, Vg, Vh, nP, nQ, Vi, bL, bM, nR, nS, Vj float64
	var du, nT, nU, Vk, Vl, nV, nW, Vm, aW, nX, dv, nY, Vn, bd, Vo, Vp float64
	var Vq, nZ, Vr, Vs, n0, n1, Vt, Vu, Vv, n2, bN, n3, Vw, Vx, n4, n5 float64
	var n6, n7, n8, n9, Vy, Vz, VA, VB, VC, oa, ob, oc, od, oe, of, og float64
	var oh, VD, dw, oi, oj, ok, ol, dx, om, VE, VF, on, oo, VG, VH, op float64
	var oq, or, os, ot, ou, VI, VJ, VK, VL, VM, ov, ow, VN, VO, ox, oy float64
	var VP, VQ, VR, oz, oA, VS, VT, VU, oB, oC, VV, aX, oD, dy, oE, be float64
	var VW, VX, VY, oF, VZ, V0, oG, oH, V1, V2, V3, oI, bO, oJ, V4, V5 float64
	var oK, oL, oM, oN, V6, V7, V8, V9, Wa, oO, oP, oQ, oR, dz, oS, oT float64
	var oU, oV, oW, Wb, dA, oX, oY, oZ, o0, o1, o2, dB, o3, Wc, Wd, We float64
	var Wf, o4, o5, Wg, Wh, o6, o7, Wi, Wj, o8, o9, pa, pb, pc, Wk, pd float64
	var pe, pf, pg, ph, pi, Wl, Wm, Wn, Wo, Wp, pj, pk, Wq, Wr, pl, pm float64
	var Ws, Wt, Wu, pn, po, Wv, Ww, Wx, pp, pq, Wy, aY, pr, dC, ps, Wz float64
	var WA, pt, pu, WB, aZ, pv, dD, pw, WC, WD, dE, px, py, pz, WE, WF float64
	var WG, WH, pA, pB, a0, pC, dF, pD, WI, WJ, dG, pE, pF, pG, WK, WL float64
	var WM, WN, pH, pI, a1, pJ, dH, pK, WO, WP, dI, pL, WQ, WR, WS, WT float64
	var WU, WV, WW, WX, pM, pN, a2, pO, dJ, pP, WY, WZ, dK, pQ, W0, W1 float64
	var W2, W3, W4, W5, W6, W7, pR, pS, a3, pT, dL, pU, W8, W9, pV, pW float64
	var Xa, a4, pX, dM, pY, Xb, Xc, pZ, p0, Xd, a5, p1, dN, p2, a6, p3 float64
	var dO, p4, p5, p6, Xe, Xf, p7, p8, a7, p9, dP, qa, Xg, qb, Xh, Xi float64
	_ = Ng
	c = 0
	KY = m.G0
	b = KY - 9296
	m.G0 = b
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
	qc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qd
	Fn103(m, b+9280, l1, b+7568)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = qf
	Fn2612(m, b+9264, b+7552, 87856, 1424960)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if K1 != 7 {
		goto aU
	}
	UK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if base.I32_trunc_sat_f64_u(UK) != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	aV = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aV
	K2 = *(*int32)(unsafe.Add(a, _consts[66]))
	U = K2 + l1
	qg = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qg
	UL = *(*float64)(unsafe.Add(a, uint32(U)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = UL
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qi
	Fn2612(m, b+9280, b+2480, 110656, 1425032)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bf
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dQ
	cy = base.I32_wrap_i64(bf)
	if cy != 33 {
		goto cl
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = qk
	K4 = 0
	K5 = m.G0
	d = K5 - 48
	m.G0 = d
	jX = *(*int32)(unsafe.Add(a, _consts[66]))
	UM = *(*float64)(unsafe.Add(a, uint32(b+2464)))
	cz = jX + base.I32_trunc_sat_f64_u(UM)
	K6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if K6 == K4 {
		goto cm
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if K7 != 0 {
		goto cn
	}
cm:
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dR
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dR
h:
	dT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dT
	ql = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ql
	jY = base.I32_wrap_i64(dT)
	if jY == 33 {
		goto co
	}
	if jY != 6 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4665034322607079424
aV:
	m.G0 = d + 48
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qp
	K9 = Fn2593(m, b+2448, 7576, 6)
	a = m.M
	ny = base.F64_convert_i32_s(K9)
cq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ny
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qq
	dU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dU
	UO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(UO, float64(0)) != 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	UP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bf&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(UP) != 0))
cr:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bP
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qr
	if 1 < uint64(bP+-1) {
		goto cs
	}
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	nA = float64(0)
	if base.F64_gt(nz, nA)|base.F64_lt(nz, nA) == 1 {
		goto aW
	}
X:
	qz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qC
	cA = b + 2368
	Lc = m.G0
	T = Lc - 48
	m.G0 = T
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if jZ == 6 {
		goto ct
	}
	if jZ != 33 {
		goto cu
	}
	Ld = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[66]))
	UR = *(*float64)(unsafe.Add(a, uint32(cA)))
	cB = j0 + base.I32_trunc_sat_f64_u(UR)
	Le = *(*int32)(unsafe.Add(a, uint32(cB)))
	if Le == Ld {
		goto cv
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if Lf != 0 {
		goto cw
	}
cv:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = dW
i:
	dY = *(*int64)(unsafe.Add(a, uint32(T)+40))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dZ
	*(*int64)(unsafe.Add(a, uint32(T))) = dZ
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = dY
	Fn1221(m, b+8736, T)
	a = m.M
aX:
	m.G0 = T + 48
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if 1 < uint64(d0+-1) {
		goto cx
	}
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	nC = float64(0)
	if base.F64_gt(nB, nC)|base.F64_lt(nB, nC) == 1 {
		goto aY
	}
aZ:
	Fn2501(m, 42, 68104)
	a = m.M
	UJ = m.ExcPending
	if UJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
cy:
	Fn2501(m, 42, 67560)
	a = m.M
	UI = m.ExcPending
	if UI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn2501(m, 42, 67560)
	a = m.M
	UH = m.ExcPending
	if UH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn2501(m, 42, 67560)
	a = m.M
	UG = m.ExcPending
	if UG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn2501(m, 42, 67560)
	a = m.M
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	KW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = KW
	KX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = KX
	m.G0 = b + 9296
	return
a1:
	Un = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Un == 0 {
		goto cB
	}
	jI = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = jI
	jJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = jJ
	JU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = JV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jJ
	Fn1139(m, b+9280, b+512, b+496, -1554927784)
	a = m.M
	Uo = m.ExcPending
	if Uo != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jK
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = JW
	if jK == 1 {
		nt = b + 8784
		goto cC
	}
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = JY
	Fn1001(m, b+8496, b+480)
	a = m.M
	Up = m.ExcPending
	if Up != 0 {
		goto a
	}
	nt = b + 8496
cC:
	a7 = *(*float64)(unsafe.Add(a, uint32(nt)))
	if base.F64_lt(base.F64_abs(a7), float64(9.223372036854776e+18)) == 0 {
		goto cD
	}
	nv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
cE:
	jL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = jL
	nw = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_convert_i32_s(nv | nw)
	JZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jL
	Fn1531(m, b+9280, b+464, 32800, b+448, 1439864, nw)
	a = m.M
	Uq = m.ExcPending
	if Uq != 0 {
		goto a
	}
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = J3
	if bI == 0 {
		goto a2
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Xg = *(*float64)(unsafe.Add(a, uint32(l2)))
	nx = 0
	if base.B2i32(Ur != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Xg) != nx) == nx {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jN
	qb = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qb
	Us = *(*int32)(unsafe.Add(a, _consts[66]))
	bJ = Us + l1
	J4 = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+3424)))
	Xh = *(*float64)(unsafe.Add(a, uint32(bJ)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Xh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J5
	J6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J6
	Fn2612(m, b+9280, b+368, 87840, 1439936)
	a = m.M
	Ut = m.ExcPending
	if Ut != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jP
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = aT
	jQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Ka
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	Kb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Kc
	Fn2440(m, b+9280, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	Uu = m.ExcPending
	if Uu != 0 {
		goto a
	}
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ke
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if Uv == 0 {
		goto cA
	}
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ki
	Fn1531(m, b+9280, b+256, 87840, b+240, 1440008, 1)
	a = m.M
	Uw = m.ExcPending
	if Uw != 0 {
		goto a
	}
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qb
	Kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Km
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+3424)))
	Xi = *(*float64)(unsafe.Add(a, uint32(bJ)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jR
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jR
	jS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aU
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Kn
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	Ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Kp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ko
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Kt
	Fn2440(m, b+9280, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	Ux = m.ExcPending
	if Ux != 0 {
		goto a
	}
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Kv
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if Uy == 0 {
		goto cz
	}
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Kw
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Kz
	Fn1531(m, b+9280, b+128, 87840, b+112, 1440080, 1)
	a = m.M
	Uz = m.ExcPending
	if Uz != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jT
a3:
	KI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = KL
	Fn2612(m, b+9280, b+96, 97256, 1440152)
	a = m.M
	UB = m.ExcPending
	if UB != 0 {
		goto a
	}
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = KN
	UC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if UC == 0 {
		goto cy
	}
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = KR
	Fn1531(m, b+9280, b+80, 87936, b+64, 1440224, 1)
	a = m.M
	UD = m.ExcPending
	if UD != 0 {
		goto a
	}
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = KU
	KV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = KV
	Fn2612(m, b+9280, b+48, 87840, 1440296)
	a = m.M
	UE = m.ExcPending
	if UE != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jW
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jV
	*(*int64)(unsafe.Add(a, uint32(l2))) = jW
	goto a0
Y:
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = JP
	Fn2612(m, b+9280, b+560, 69848, 1439792)
	a = m.M
	Ul = m.ExcPending
	if Ul != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jG
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = JR
	Fn1693(m, b+9280, b+544, b+528)
	a = m.M
	Um = m.ExcPending
	if Um != 0 {
		goto a
	}
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = JT
	goto a1
cF:
	Fn2501(m, 42, 67560)
	a = m.M
	Uk = m.ExcPending
	if Uk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Jb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Jg
	Fn127(m, b+9280, b, b+720, b+704)
	a = m.M
	T6 = m.ExcPending
	if T6 != 0 {
		goto a
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T7 != 9 {
		goto cG
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Ji
	Fn1099(m, b+9280, b+672)
	a = m.M
	T8 = m.ExcPending
	if T8 != 0 {
		goto a
	}
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Jk
cH:
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if Jp == 1 {
		nm = b + 9264
		goto cI
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Jr
	Fn1001(m, b+9280, b+656)
	a = m.M
	Ua = m.ExcPending
	if Ua != 0 {
		goto a
	}
	nm = b + 9280
cI:
	a6 = *(*float64)(unsafe.Add(a, uint32(nm)))
	if base.F64_lt(base.F64_abs(a6), float64(9.223372036854776e+18)) == 0 {
		goto cJ
	}
	no = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
cK:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	np = 1
	bI = int32(uint32(no)>>7) & np
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(bI)
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(jz+-1) {
		goto cL
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	p6 = float64(0)
	dq = base.F64_gt(p5, p6) | base.F64_lt(p5, p6) ^ 1
a4:
	if dq == 0 {
		goto cM
	}
	if bI == 0 {
		goto cN
	}
cM:
	Ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Jv
	Fn2612(m, b+9280, b+624, 87856, 1439648)
	a = m.M
	Uc = m.ExcPending
	if Uc != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = jA
	if bI == 0 {
		goto Y
	}
	Jw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Jx
	Fn2612(m, b+9280, b+608, 91592, 1439720)
	a = m.M
	Ud = m.ExcPending
	if Ud != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jC
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Jy
	dr = base.I32_wrap_i64(jC)
	if dr != 33 {
		goto cO
	}
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = JA
	Ue = 0
	Uf = m.G0
	S = Uf - 48
	m.G0 = S
	nq = *(*int32)(unsafe.Add(a, _consts[66]))
	Xe = *(*float64)(unsafe.Add(a, uint32(b+592)))
	ds = nq + base.I32_trunc_sat_f64_u(Xe)
	Ug = *(*int32)(unsafe.Add(a, uint32(ds)))
	if Ug == Ue {
		goto cP
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if Uh != 0 {
		goto cQ
	}
cP:
	jD = 0
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = jD
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = jD
j:
	jF = *(*int64)(unsafe.Add(a, uint32(S)+40))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = jF
	JB = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = JB
	nr = base.I32_wrap_i64(jF)
	if nr == 33 {
		goto cR
	}
	if nr != 6 {
		goto cS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 4665034322607079424
a5:
	m.G0 = S + 48
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = JF
	ns = Fn2593(m, b+576, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	if ns != 0 {
		goto cT
	}
	p7 = float64(1)
cU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p7
	if ns == 0 {
		goto a6
	}
	goto Y
Z:
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = IT
	Fn2612(m, b+9280, b+3600, 99008, 1435040)
	a = m.M
	TV = m.ExcPending
	if TV != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jm
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = IU
	ng = base.I32_wrap_i64(jm)
	if ng != 33 {
		goto cV
	}
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = IW
	TW = 0
	TX = m.G0
	R = TX - 48
	m.G0 = R
	nh = *(*int32)(unsafe.Add(a, _consts[66]))
	Xb = *(*float64)(unsafe.Add(a, uint32(b+3584)))
	dp = nh + base.I32_trunc_sat_f64_u(Xb)
	TY = *(*int32)(unsafe.Add(a, uint32(dp)))
	if TY == TW {
		goto cW
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if TZ != 0 {
		goto cX
	}
cW:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = jn
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = jn
k:
	jp = *(*int64)(unsafe.Add(a, uint32(R)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = jp
	IX = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = IX
	ni = base.I32_wrap_i64(jp)
	if ni == 33 {
		goto cY
	}
	if ni != 6 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 4665034322607079424
a7:
	m.G0 = R + 48
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = I1
	T1 = Fn2593(m, b+3568, 7560, 8)
	a = m.M
	p0 = base.F64_convert_i32_s(T1)
c0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p0
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = I2
	jq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jq
	Xd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(Xd, float64(0)) != 0 {
		goto c1
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T2 == 0 {
		goto cF
	}
	jr = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = jr
	js = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = js
	I3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = I4
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = js
	Fn1139(m, b+9280, b+3552, b+3536, -1554927784)
	a = m.M
	T3 = m.ExcPending
	if T3 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jt
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = I5
	if jt == 1 {
		nj = b + 8784
		goto c2
	}
	I6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = I7
	Fn1001(m, b+8496, b+3520)
	a = m.M
	T4 = m.ExcPending
	if T4 != 0 {
		goto a
	}
	nj = b + 8496
c2:
	a5 = *(*float64)(unsafe.Add(a, uint32(nj)))
	if base.F64_lt(base.F64_abs(a5), float64(9.223372036854776e+18)) == 0 {
		goto c3
	}
	nl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
c4:
	ju = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ju
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_s(nl | 4194308)
	I8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = Ja
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ju
	Fn1531(m, b+9280, b+3504, 32800, b+3488, 1435112, 1)
	a = m.M
	T5 = m.ExcPending
	if T5 != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jv
c1:
	jx = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jx
	jy = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jx
	goto d
c5:
	Fn2501(m, 42, 67560)
	a = m.M
	TU = m.ExcPending
	if TU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn2501(m, 42, 67560)
	a = m.M
	TT = m.ExcPending
	if TT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn2501(m, 42, 67560)
	a = m.M
	TS = m.ExcPending
	if TS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn2501(m, 42, 67560)
	a = m.M
	TR = m.ExcPending
	if TR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn2501(m, 42, 67560)
	a = m.M
	TQ = m.ExcPending
	if TQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn2501(m, 42, 67560)
	a = m.M
	TP = m.ExcPending
	if TP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Iz
	TJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if TJ == 0 {
		goto c7
	}
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ID
	Fn1531(m, b+9280, b+2576, 67544, b+2560, 1434824, 1)
	a = m.M
	TK = m.ExcPending
	if TK != 0 {
		goto a
	}
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = IF
	TL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if TL == 0 {
		goto c6
	}
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = IJ
	Fn1531(m, b+9280, b+2544, 97256, b+2528, 1434896, 1)
	a = m.M
	TM = m.ExcPending
	if TM != 0 {
		goto a
	}
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = IL
	TN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if TN == 0 {
		goto c5
	}
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = IP
	Fn1531(m, b+9280, b+2512, 67600, b+2496, 1434968, 1)
	a = m.M
	TO = m.ExcPending
	if TO != 0 {
		goto a
	}
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = IR
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jk
	goto d
ab:
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = H4
	Fn2612(m, b+9280, b+2768, 99008, 1434536)
	a = m.M
	Tu = m.ExcPending
	if Tu != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i9
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = H5
	na = base.I32_wrap_i64(i9)
	if na != 33 {
		goto db
	}
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = H7
	Tv = 0
	Tw = m.G0
	Q = Tw - 48
	m.G0 = Q
	nb = *(*int32)(unsafe.Add(a, _consts[66]))
	W8 = *(*float64)(unsafe.Add(a, uint32(b+2752)))
	do = nb + base.I32_trunc_sat_f64_u(W8)
	Tx = *(*int32)(unsafe.Add(a, uint32(do)))
	if Tx == Tv {
		goto dc
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if Ty != 0 {
		goto dd
	}
dc:
	ja = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = ja
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = ja
l:
	jc = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = jc
	H8 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = H8
	nc = base.I32_wrap_i64(jc)
	if nc == 33 {
		goto de
	}
	if nc != 6 {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 4665034322607079424
a8:
	m.G0 = Q + 48
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Ic
	TA = Fn2593(m, b+2736, 7560, 8)
	a = m.M
	pW = base.F64_convert_i32_s(TA)
dg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = pW
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Id
	jd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jd
	Xa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.F64_eq(Xa, float64(0)) != 0 {
		goto dh
	}
	TB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if TB == 0 {
		goto da
	}
	je = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = je
	jf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = jf
	Ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = If
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jf
	Fn1139(m, b+9280, b+2720, b+2704, -1554927784)
	a = m.M
	TC = m.ExcPending
	if TC != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jg
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Ig
	if jg == 1 {
		nd = b + 8784
		goto di
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Ii
	Fn1001(m, b+8496, b+2688)
	a = m.M
	TD = m.ExcPending
	if TD != 0 {
		goto a
	}
	nd = b + 8496
di:
	a4 = *(*float64)(unsafe.Add(a, uint32(nd)))
	if base.F64_lt(base.F64_abs(a4), float64(9.223372036854776e+18)) == 0 {
		goto dj
	}
	nf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
dk:
	jh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = jh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = base.F64_convert_i32_s(nf | 4194308)
	Ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Ik
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Il
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jh
	Fn1531(m, b+9280, b+2672, 32800, b+2656, 1434608, 1)
	a = m.M
	TE = m.ExcPending
	if TE != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ji
dh:
	TF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if TF == 0 {
		goto c9
	}
	Im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Im
	In = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = In
	Io = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Ip
	Fn1531(m, b+9280, b+2640, 87976, b+2624, 1434680, 1)
	a = m.M
	TG = m.ExcPending
	if TG != 0 {
		goto a
	}
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ir
	TH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if TH == 0 {
		goto c8
	}
	Is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Is
	It = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Iv
	Fn1531(m, b+9280, b+2608, 87936, b+2592, 1434752, 1)
	a = m.M
	TI = m.ExcPending
	if TI != 0 {
		goto a
	}
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ix
	goto aa
e:
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Gz
	Fn2612(m, b+9280, b+6560, 99032, 1438640)
	a = m.M
	SS = m.ExcPending
	if SS != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iz
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = GA
	mO = base.I32_wrap_i64(iz)
	if mO != 33 {
		goto dl
	}
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = GC
	ST = 0
	SU = m.G0
	O = SU - 48
	m.G0 = O
	mP = *(*int32)(unsafe.Add(a, _consts[66]))
	WO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	dm = mP + base.I32_trunc_sat_f64_u(WO)
	SV = *(*int32)(unsafe.Add(a, uint32(dm)))
	if SV == ST {
		goto dm
	}
	SW = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if SW != 0 {
		goto dn
	}
dm:
	iA = 0
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = iA
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = iA
m:
	iC = *(*int64)(unsafe.Add(a, uint32(O)+40))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = iC
	GD = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = GD
	mQ = base.I32_wrap_i64(iC)
	if mQ == 33 {
		goto do
	}
	if mQ != 6 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 4665034322607079424
a9:
	m.G0 = O + 48
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = GH
	SY = Fn2593(m, b+6528, 7560, 8)
	a = m.M
	mR = base.B2i32(SY == 0)
dq:
	iD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iD
	dI = base.F64_convert_i32_u(mR)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dI
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = GI
	pL = float64(0)
	if base.F64_gt(dI, pL)|base.F64_lt(dI, pL) != 0 {
		goto dr
	}
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = GM
	Fn2612(m, b+9280, b+6512, 87976, 1438712)
	a = m.M
	SZ = m.ExcPending
	if SZ != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iF
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = GO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = iE
	S0 = m.G0
	aa = S0 - 32
	m.G0 = aa
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if iG != 1 {
		goto ds
	}
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	WQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	WR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	a9 = base.B2i32(GP == 1) & base.F64_eq(WQ, WR)
ac:
	m.G0 = aa + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_s(a9)
	if a9 == 0 {
		goto dt
	}
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = GX
	Fn2612(m, b+9280, b+6464, 87936, 1438784)
	a = m.M
	S2 = m.ExcPending
	if S2 != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iI
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = GZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = iH
	S3 = m.G0
	ab = S3 - 32
	m.G0 = ab
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if iJ != 1 {
		goto du
	}
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	WU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	WV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	bG = base.B2i32(G1 == 1) & base.F64_eq(WU, WV)
ad:
	m.G0 = ab + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_s(bG)
dt:
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = G7
dr:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cw
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = G8
	if 1 < uint64(cw+-1) {
		goto dv
	}
	pM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	pN = float64(0)
	if base.F64_gt(pM, pN)|base.F64_lt(pM, pN) != 1 {
		goto ae
	}
ba:
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Hk
	Fn2612(m, b+9280, b+6320, 107944, 1438928)
	a = m.M
	Ta = m.ExcPending
	if Ta != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iQ
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Hl
	mZ = base.I32_wrap_i64(iQ)
	if mZ != 33 {
		goto dw
	}
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Hn
	Tb = 0
	Tc = m.G0
	P = Tc - 48
	m.G0 = P
	m0 = *(*int32)(unsafe.Add(a, _consts[66]))
	WY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	dn = m0 + base.I32_trunc_sat_f64_u(WY)
	Td = *(*int32)(unsafe.Add(a, uint32(dn)))
	if Td == Tb {
		goto dx
	}
	Te = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if Te != 0 {
		goto dy
	}
dx:
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = iR
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = iR
n:
	iT = *(*int64)(unsafe.Add(a, uint32(P)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = iT
	Ho = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = Ho
	m1 = base.I32_wrap_i64(iT)
	if m1 == 33 {
		goto dz
	}
	if m1 != 6 {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 4665034322607079424
bb:
	m.G0 = P + 48
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Hs
	Tg = Fn2593(m, b+6288, 7560, 8)
	a = m.M
	m2 = base.B2i32(Tg == 0)
dB:
	iU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = iU
	dK = base.F64_convert_i32_u(m2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dK
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ht
	pQ = float64(0)
	if base.F64_gt(dK, pQ)|base.F64_lt(dK, pQ) != 0 {
		goto dC
	}
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Hx
	Fn2612(m, b+9280, b+6272, 87976, 1439000)
	a = m.M
	Th = m.ExcPending
	if Th != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iW
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = iV
	Ti = m.G0
	ac = Ti - 32
	m.G0 = ac
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if iX != 1 {
		goto dD
	}
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	W0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	W1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	ba = base.B2i32(HA == 1) & base.F64_eq(W0, W1)
af:
	m.G0 = ac + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_s(ba)
	if ba == 0 {
		goto dE
	}
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = HI
	Fn2612(m, b+9280, b+6224, 87936, 1439072)
	a = m.M
	Tk = m.ExcPending
	if Tk != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iZ
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = HK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = iY
	Tl = m.G0
	ad = Tl - 32
	m.G0 = ad
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if i0 != 1 {
		goto dF
	}
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	W4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	W5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	bH = base.B2i32(HL == 1) & base.F64_eq(W4, W5)
ag:
	m.G0 = ad + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_s(bH)
dE:
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = HR
dC:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = HS
	if 1 < uint64(cx+-1) {
		goto dG
	}
	pR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	pS = float64(0)
	if base.F64_gt(pR, pS)|base.F64_lt(pR, pS) != 1 {
		goto ah
	}
bc:
	i7 = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i7
	i8 = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i7
	goto d
dH:
	Fn2501(m, 42, 67560)
	a = m.M
	SR = m.ExcPending
	if SR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	Fn2501(m, 42, 67560)
	a = m.M
	SQ = m.ExcPending
	if SQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn2501(m, 42, 67560)
	a = m.M
	SP = m.ExcPending
	if SP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn2501(m, 42, 67560)
	a = m.M
	SO = m.ExcPending
	if SO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn2501(m, 42, 67560)
	a = m.M
	SN = m.ExcPending
	if SN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn2501(m, 42, 67560)
	a = m.M
	SM = m.ExcPending
	if SM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn2501(m, 42, 67560)
	a = m.M
	SL = m.ExcPending
	if SL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Ge = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Gf
	SF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if SF == 0 {
		goto dJ
	}
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Gj
	Fn1531(m, b+9280, b+4528, 67544, b+4512, 1438424, 1)
	a = m.M
	SG = m.ExcPending
	if SG != 0 {
		goto a
	}
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Gl
	SH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if SH == 0 {
		goto dI
	}
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Gp
	Fn1531(m, b+9280, b+4496, 97256, b+4480, 1438496, 1)
	a = m.M
	SI = m.ExcPending
	if SI != 0 {
		goto a
	}
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Gr
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if SJ == 0 {
		goto dH
	}
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Gv
	Fn1531(m, b+9280, b+4464, 67600, b+4448, 1438568, 1)
	a = m.M
	SK = m.ExcPending
	if SK != 0 {
		goto a
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Gx
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ix
	goto d
aj:
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = EB
	Fn2612(m, b+9280, b+5072, 99032, 1437704)
	a = m.M
	R3 = m.ExcPending
	if R3 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = h4
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = EC
	ms = base.I32_wrap_i64(h4)
	if ms != 33 {
		goto dO
	}
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = EE
	R4 = 0
	R5 = m.G0
	L = R5 - 48
	m.G0 = L
	mt = *(*int32)(unsafe.Add(a, _consts[66]))
	WC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	dk = mt + base.I32_trunc_sat_f64_u(WC)
	R6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if R6 == R4 {
		goto dP
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if R7 != 0 {
		goto dQ
	}
dP:
	h5 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = h5
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = h5
o:
	h7 = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = h7
	EF = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = EF
	mu = base.I32_wrap_i64(h7)
	if mu == 33 {
		goto dR
	}
	if mu != 6 {
		goto dS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 4665034322607079424
bd:
	m.G0 = L + 48
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = EJ
	R9 = Fn2593(m, b+5040, 7560, 8)
	a = m.M
	mv = base.B2i32(R9 == 0)
dT:
	h8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h8
	dE = base.F64_convert_i32_u(mv)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dE
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = EK
	px = float64(0)
	if base.F64_gt(dE, px)|base.F64_lt(dE, px) != 0 {
		goto dU
	}
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = EO
	Fn2612(m, b+9280, b+5024, 87976, 1437776)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cs
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = EP
	py = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	pz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if h9 != 1 {
		goto dV
	}
	bB = base.B2i32(cs == 1) & base.F64_eq(py, pz)
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_s(bB)
	if bB == 0 {
		goto bf
	}
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = EX
	Fn2612(m, b+9280, b+4976, 87936, 1437848)
	a = m.M
	Sc = m.ExcPending
	if Sc != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ib
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = EZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ia
	Sd = m.G0
	Y = Sd - 32
	m.G0 = Y
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if ic != 1 {
		goto dW
	}
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	WE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	WF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	bC = base.B2i32(E0 == 1) & base.F64_eq(WE, WF)
ak:
	m.G0 = Y + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_s(bC)
bf:
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E6
dU:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ct
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E7
	if 1 < uint64(ct+-1) {
		goto dX
	}
	pA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	pB = float64(0)
	if base.F64_gt(pA, pB)|base.F64_lt(pA, pB) != 1 {
		goto al
	}
bg:
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Fj
	Fn2612(m, b+9280, b+4832, 107944, 1437992)
	a = m.M
	Sk = m.ExcPending
	if Sk != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ik
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fk
	mD = base.I32_wrap_i64(ik)
	if mD != 33 {
		goto dY
	}
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Fm
	Sl = 0
	Sm = m.G0
	N = Sm - 48
	m.G0 = N
	mE = *(*int32)(unsafe.Add(a, _consts[66]))
	WI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	dl = mE + base.I32_trunc_sat_f64_u(WI)
	Sn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if Sn == Sl {
		goto dZ
	}
	So = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if So != 0 {
		goto d0
	}
dZ:
	il = 0
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = il
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = il
p:
	in = *(*int64)(unsafe.Add(a, uint32(N)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = in
	Fn = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = Fn
	mF = base.I32_wrap_i64(in)
	if mF == 33 {
		goto d1
	}
	if mF != 6 {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 4665034322607079424
bh:
	m.G0 = N + 48
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Fr
	Sq = Fn2593(m, b+4800, 7560, 8)
	a = m.M
	mG = base.B2i32(Sq == 0)
d3:
	io = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = io
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = io
	dG = base.F64_convert_i32_u(mG)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dG
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Fs
	pE = float64(0)
	if base.F64_gt(dG, pE)|base.F64_lt(dG, pE) != 0 {
		goto d4
	}
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = Fw
	Fn2612(m, b+9280, b+4784, 87976, 1438064)
	a = m.M
	Sr = m.ExcPending
	if Sr != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cu
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Fx
	pF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	pG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ip != 1 {
		goto d5
	}
	bD = base.B2i32(cu == 1) & base.F64_eq(pF, pG)
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_s(bD)
	if bD == 0 {
		goto bj
	}
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = FF
	Fn2612(m, b+8928, b+4736, 87936, 1438136)
	a = m.M
	St = m.ExcPending
	if St != 0 {
		goto a
	}
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = FJ
	Su = m.G0
	Z = Su - 32
	m.G0 = Z
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if iq != 1 {
		goto d6
	}
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	WK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	WL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	bE = base.B2i32(FK == 1) & base.F64_eq(WK, WL)
am:
	m.G0 = Z + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_s(bE)
bj:
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = FQ
d4:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cv
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = FR
	if 1 < uint64(cv+-1) {
		goto d7
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	pI = float64(0)
	if base.F64_gt(pH, pI)|base.F64_lt(pH, pI) != 1 {
		goto an
	}
bk:
	SB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if SB == 0 {
		goto dL
	}
	F2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = F5
	Fn1531(m, b+9280, b+4592, 87976, b+4576, 1438280, 1)
	a = m.M
	SC = m.ExcPending
	if SC != 0 {
		goto a
	}
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F7
	SD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if SD == 0 {
		goto dK
	}
	F8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = Gb
	Fn1531(m, b+9280, b+4560, 87936, b+4544, 1438352, 1)
	a = m.M
	SE = m.ExcPending
	if SE != 0 {
		goto a
	}
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Gd
	bF = b + 8960
	goto ai
d8:
	Fn2501(m, 42, 67560)
	a = m.M
	R2 = m.ExcPending
	if R2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn2501(m, 42, 67560)
	a = m.M
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Ez
	Fn2499(m, b+6768)
	a = m.M
	R0 = m.ExcPending
	if R0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Fn2501(m, 42, 67560)
	a = m.M
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Fn2501(m, 42, 67560)
	a = m.M
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn2501(m, 42, 67560)
	a = m.M
	RX = m.ExcPending
	if RX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Ex
	Fn2499(m, b+3680)
	a = m.M
	RW = m.ExcPending
	if RW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	Fn2501(m, 42, 67560)
	a = m.M
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn2501(m, 42, 67560)
	a = m.M
	RU = m.ExcPending
	if RU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	Fn2501(m, 42, 67560)
	a = m.M
	RT = m.ExcPending
	if RT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn2501(m, 42, 67560)
	a = m.M
	RS = m.ExcPending
	if RS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Ev
	Fn2499(m, b+912)
	a = m.M
	RR = m.ExcPending
	if RR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	Fn2501(m, 42, 67560)
	a = m.M
	RQ = m.ExcPending
	if RQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn2501(m, 42, 67560)
	a = m.M
	RP = m.ExcPending
	if RP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	Fn2501(m, 42, 67560)
	a = m.M
	RO = m.ExcPending
	if RO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn2501(m, 42, 67560)
	a = m.M
	RN = m.ExcPending
	if RN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn2501(m, 42, 67560)
	a = m.M
	RM = m.ExcPending
	if RM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
em:
	Fn2501(m, 42, 67560)
	a = m.M
	RL = m.ExcPending
	if RL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn2501(m, 42, 67560)
	a = m.M
	RK = m.ExcPending
	if RK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn2501(m, 42, 67560)
	a = m.M
	RJ = m.ExcPending
	if RJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	Fn2501(m, 42, 67560)
	a = m.M
	RI = m.ExcPending
	if RI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	Fn2501(m, 42, 67560)
	a = m.M
	RH = m.ExcPending
	if RH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Vn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = base.I32_trunc_sat_f64_u(Vn)
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bW != 7 {
		goto bo
	}
	if bu != 0 {
		goto bo
	}
	vj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = vk
	Fn2612(m, b+9280, b+4432, 87856, 1431944)
	a = m.M
	NA = m.ExcPending
	if NA != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e6
	vl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = vm
	Fn2612(m, b+9280, b+4416, 87976, 1432016)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bX
	vn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	vo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = vn
	Fn370(m, b+8880, l1, b+4400, b+4384)
	a = m.M
	NC = m.ExcPending
	if NC != 0 {
		goto a
	}
	ND = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if ND == 0 {
		goto ee
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = vs
	Fn1531(m, b+9280, b+4368, 67544, b+4352, 1432088, 1)
	a = m.M
	NE = m.ExcPending
	if NE != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = vw
	Fn2612(m, b+9280, b+4336, 67600, 1432160)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e8
	vx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = vy
	Fn2612(m, b+9280, b+4320, 110656, 1432232)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fa
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bj
	bd = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	kK = *(*int32)(unsafe.Add(a, _consts[66]))
	V = kK + l1
	vz = int64(*(*uint8)(unsafe.Add(a, uint32(V)+3456)))
	Vo = *(*float64)(unsafe.Add(a, uint32(V)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vz
	cP = base.I32_wrap_i64(bj)
	if cP != 33 {
		goto er
	}
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = vB
	NH = 0
	NI = m.G0
	o = NI - 48
	m.G0 = o
	kL = *(*int32)(unsafe.Add(a, _consts[66]))
	Vp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	cQ = kL + base.I32_trunc_sat_f64_u(Vp)
	NJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if NJ == NH {
		goto es
	}
	NK = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if NK != 0 {
		goto et
	}
es:
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = fb
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = fb
q:
	fd = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fd
	vC = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = vC
	kM = base.I32_wrap_i64(fd)
	if kM == 33 {
		goto eu
	}
	if kM != 6 {
		goto ev
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 4665034322607079424
bp:
	m.G0 = o + 48
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = vG
	NM = Fn2593(m, b+4288, 7576, 6)
	a = m.M
	nZ = base.F64_convert_i32_s(NM)
ew:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nZ
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vH
	fe = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fe
	Vr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(Vr, float64(0)) != 0 {
		goto ex
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	Vs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bj&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Vs) != 0))
ex:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bZ
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vI
	if 1 < uint64(bZ+-1) {
		goto ey
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	n1 = float64(0)
	if base.F64_gt(n0, n1)|base.F64_lt(n0, n1) == 1 {
		goto bq
	}
ao:
	vO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = vP
	Fn2612(m, b+9280, b+4208, 110672, 1432304)
	a = m.M
	NP = m.ExcPending
	if NP != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b0
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = fg
	bv = base.I32_wrap_i64(b0)
	if bv != 33 {
		goto ez
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = vR
	NQ = 0
	NR = m.G0
	p = NR - 48
	m.G0 = p
	kN = *(*int32)(unsafe.Add(a, _consts[66]))
	Vu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	cR = kN + base.I32_trunc_sat_f64_u(Vu)
	NS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if NS == NQ {
		goto eA
	}
	NT = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if NT != 0 {
		goto eB
	}
eA:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fh
r:
	fj = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fj
	vS = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = vS
	kO = base.I32_wrap_i64(fj)
	if kO == 33 {
		goto eC
	}
	if kO != 6 {
		goto eD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 4665034322607079424
br:
	m.G0 = p + 48
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = vW
	NV = Fn2593(m, b+4176, 7560, 8)
	a = m.M
	bN = base.F64_convert_i32_s(NV)
eE:
	fk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bN
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vX
	n3 = float64(0)
	if base.F64_gt(bN, n3)|base.F64_lt(bN, n3) != 0 {
		goto eF
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = vZ
	Fn2612(m, b+9280, b+4160, 107944, 1432376)
	a = m.M
	NW = m.ExcPending
	if NW != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fl
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v0
	kP = base.I32_wrap_i64(fl)
	if kP != 33 {
		goto eG
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = v2
	NX = 0
	NY = m.G0
	q = NY - 48
	m.G0 = q
	kQ = *(*int32)(unsafe.Add(a, _consts[66]))
	Vw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	cS = kQ + base.I32_trunc_sat_f64_u(Vw)
	NZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if NZ == NX {
		goto eH
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if N0 != 0 {
		goto eI
	}
eH:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = fm
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fm
s:
	fo = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fo
	v3 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = v3
	kR = base.I32_wrap_i64(fo)
	if kR == 33 {
		goto eJ
	}
	if kR != 6 {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 4665034322607079424
bs:
	m.G0 = q + 48
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = v7
	N2 = Fn2593(m, b+4128, 7560, 8)
	a = m.M
	n5 = base.F64_convert_i32_s(N2)
eL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = n5
	fp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fp
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = v8
eF:
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = wc
	Fn2612(m, b+9280, b+4112, 87904, 1432448)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b1
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wd
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if b1 != 1 {
		goto eM
	}
	a8 = base.B2i32(fq != 1) | base.F64_ne(n7, n6)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wi
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(a8)
	if 1 < uint64(b2+-1) {
		goto eN
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	n9 = float64(0)
	if base.F64_gt(n8, n9)|base.F64_lt(n8, n9) != 1 {
		goto aq
	}
bt:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b3
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wJ
	if 1 < uint64(b3+-1) {
		goto eO
	}
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ob = float64(0)
	if base.F64_gt(oa, ob)|base.F64_lt(oa, ob) != 1 {
		goto ar
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	*(*int64)(unsafe.Add(a, uint32(V)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	VD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	Op = 2
	*(*uint8)(unsafe.Add(a, uint32(kK+base.I32_trunc_sat_f64_u(VD))+2576)) = uint8(Op)
	w4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = w5
	Fn2612(m, b+9280, b+3808, 87936, 1433240)
	a = m.M
	Oq = m.ExcPending
	if Oq != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fD
	Or = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if Or == 0 {
		goto ed
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = w9
	Fn1531(m, b+9280, b+3792, 97256, b+3776, 1433312, 1)
	a = m.M
	Os = m.ExcPending
	if Os != 0 {
		goto a
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = xj
	Fn614(m, b+9280, l1, b+3760, b+3744, b+3728, b+3712)
	a = m.M
	Ot = m.ExcPending
	if Ot != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2560)))
	dw = *(*float64)(unsafe.Add(a, uint32(V)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(cV) & 255
	if 1 < uint32((cV+-1)&255) {
		goto eP
	}
	oi = float64(0)
	if base.F64_gt(dw, oi)|base.F64_lt(dw, oi) == 1 {
		goto bu
	}
as:
	xm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = xn
	Fn2612(m, b+9280, b+3664, 87936, 1433384)
	a = m.M
	Ov = m.ExcPending
	if Ov != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fG
	if a8 != 0 {
		goto c
	}
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if fJ != 1 {
		goto eQ
	}
	if fI != 1 {
		goto c
	}
	if base.F64_eq(ok, ol) != 0 {
		goto at
	}
c:
	if bv != 33 {
		goto eR
	}
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = xv
	Oy = 0
	Oz = m.G0
	t = Oz - 48
	m.G0 = t
	k6 = *(*int32)(unsafe.Add(a, _consts[66]))
	VE = *(*float64)(unsafe.Add(a, uint32(b+3472)))
	cX = k6 + base.I32_trunc_sat_f64_u(VE)
	OA = *(*int32)(unsafe.Add(a, uint32(cX)))
	if OA == Oy {
		goto eS
	}
	OB = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if OB != 0 {
		goto eT
	}
eS:
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = fK
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = fK
t:
	fM = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = fM
	xw = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = xw
	k7 = base.I32_wrap_i64(fM)
	if k7 == 33 {
		goto eU
	}
	if k7 != 6 {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 4665034322607079424
bv:
	m.G0 = t + 48
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = xA
	OD = Fn2593(m, b+3456, 7560, 8)
	a = m.M
	oo = base.F64_convert_i32_s(OD)
eW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = oo
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xB
	fN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fN
	VG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(VG, float64(0)) != 0 {
		goto eX
	}
	xC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = xJ
	Fn118(m, b+9280, l1, b+3440, b+3424, b+3408, b+3392)
	a = m.M
	OE = m.ExcPending
	if OE != 0 {
		goto a
	}
	xK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = xL
	Fn2612(m, b+9280, b+3376, 87936, 1433456)
	a = m.M
	OF = m.ExcPending
	if OF != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b6
eX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2576)))
	VH = *(*float64)(unsafe.Add(a, uint32(V)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = VH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(cY) & 255
	if 1 < uint32((cY+-1)&255) {
		goto eY
	}
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oq = float64(0)
	if base.F64_gt(op, oq)|base.F64_lt(op, oq) != 1 {
		goto au
	}
bw:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = b8
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = x2
	if 1 < uint64(b8+-1) {
		goto eZ
	}
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	os = float64(0)
	if base.F64_gt(or, os)|base.F64_lt(or, os) == 1 {
		goto bx
	}
	goto ab
cl:
	ny = base.F64_convert_i32_u(base.B2i32(2 < uint32(cy&-5)) & base.B2i32(cy&-129 != 67))
	goto cq
cn:
	K8 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(jX+K8)))
	if ae == 0 {
		dS = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = dS
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = dS
		goto h
	}
	if !(18444492273895866367 < uint64(ae)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
		goto h
	}
	if ae&4398046511104 != 0 {
		Fn2482(m, d+32, ae)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto h
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4665051914793123840
	goto aV
co:
	qm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = qn
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 195
	UN = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(UN))
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aV
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2992)))
	UQ = *(*float64)(unsafe.Add(a, uint32(U)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = UQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dV
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bg
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qw
	Fn1682(m, b+9280, b+2416, b+2400, b+2384)
	a = m.M
	Lb = m.ExcPending
	if Lb != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qy
	goto X
cs:
	if bP == 0 {
		goto X
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qt
	La = Fn2487(m, b+2432)
	a = m.M
	if La == 0 {
		goto X
	}
	goto aW
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 2
	Lh = *(*int32)(unsafe.Add(a, _consts[66]))
	US = *(*float64)(unsafe.Add(a, uint32(cA)))
	Li = *(*int32)(unsafe.Add(a, uint32(Lh+base.I32_trunc_sat_f64_u(US))))
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(Li)+uint32(_consts[237]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_convert_i32_u(int32(uint32(Lj)>>4) & 1)
	goto aX
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 0
	goto aX
cw:
	Lg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	af = *(*int64)(unsafe.Add(a, uint32(j0+Lg)))
	if af == 0 {
		dX = 0
		*(*int64)(unsafe.Add(a, uint32(T)+40)) = dX
		*(*int64)(unsafe.Add(a, uint32(T)+32)) = dX
		goto i
	}
	if !(18444492273895866367 < uint64(af)) {
		*(*int64)(unsafe.Add(a, uint32(T)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(T)+32)) = af
		goto i
	}
	if af&4398046511104 != 0 {
		Fn2482(m, T+32, af)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(T)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto i
aY:
	Ll = 4
	j1 = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(j1<<1)+uint32(_consts[239]))))
	cC = j1 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[240])))
	Lm = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[241])))
	if uint32(Lm) <= uint32(bo) {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[240]))) = bo + j2
	Ln = *(*int32)(unsafe.Add(a, _consts[242]))
	Lo = 7
	*(*uint8)(unsafe.Add(a, uint32(Ln+int32(uint32(bo)>>4)))) = uint8(Lo)
	bp = bo
e1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(bp)
	Lq = 0
	Lr = *(*int32)(unsafe.Add(a, _consts[66]))
	bq = Lr + bp
	*(*uint16)(unsafe.Add(a, uint32(bq)+2)) = uint16(Ll)
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(Lq)
	*(*int64)(unsafe.Add(a, uint32(bq)+4)) = 65536
	j3 = bp + 16
	j4 = 2147483647
	if uint32(j3) < uint32(j4) {
		goto e2
	}
	j5 = j4
e3:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = j5
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qG
	Fn2612(m, b+9184, b+2336, 328, 1425104)
	a = m.M
	Ls = m.ExcPending
	if Ls != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = qK
	Fn1148(m, b+9280, b+2320, b+2304)
	a = m.M
	Lt = m.ExcPending
	if Lt != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	d2 = d1 + -1
	if 3 < uint64(d2) {
		goto av
	}
	switch base.I32_wrap_i64(d2) {
	default:
	case 1, 2:
		goto av
	case 3:
		goto e4
	}
	d3 = base.I64_reinterpret_f64(bb)
	if 18444492273895866367 < uint64(d3) {
		goto e5
	}
	d4 = d3
e6:
	bQ = d4
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = bQ
	bc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	d6 = d5 + -1
	if 3 < uint64(d6) {
		goto aw
	}
	switch base.I32_wrap_i64(d6) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto e7
	}
	d7 = base.I64_reinterpret_f64(bc)
	if 18444492273895866367 < uint64(d7) {
		goto e8
	}
	d8 = d7
e9:
	bR = d8
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = bR
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ea
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ea
	Fn1718(m, b+9280, b+2288, b+2272, b+2256, 2, b+8720)
	a = m.M
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ec
	qP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eb
	Fn2612(m, b+9280, b+2240, 97256, 1425176)
	a = m.M
	Lx = m.ExcPending
	if Lx != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ed
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qR
	if base.I32_wrap_i64(ed) != 7 {
		goto fa
	}
	UT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(UT) == 0 {
		goto bA
	}
fa:
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qT
	Fn2612(m, b+9280, b+2224, 97256, 1425248)
	a = m.M
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ee
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qU
	if base.I32_wrap_i64(ee) != 0 {
		goto fb
	}
	UU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(UU) == 0 {
		goto bA
	}
fb:
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qW
	Fn2612(m, b+9168, b+2208, 97256, 1425320)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qY
fc:
	LA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if LA == 0 {
		goto eq
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = q2
	Fn1531(m, b+9280, b+2192, 87936, b+2176, 1425392, 1)
	a = m.M
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aV
	q5 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q5
	UV = *(*float64)(unsafe.Add(a, uint32(U)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = UV
	LC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if LC == 0 {
		goto ep
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = q9
	Fn1531(m, b+9280, b+2160, 67624, b+2144, 1425464, 1)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rb
	LE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if LE == 0 {
		goto eo
	}
	rc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = rf
	Fn1531(m, b+9280, b+2128, 87856, b+2112, 1425536, 1)
	a = m.M
	LF = m.ExcPending
	if LF != 0 {
		goto a
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rh
	LG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if LG == 0 {
		goto en
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = rl
	Fn1531(m, b+9280, b+2096, 101656, b+2080, 1425608, 1)
	a = m.M
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = rp
	Fn2612(m, b+9280, b+2064, 87856, 1425680)
	a = m.M
	LI = m.ExcPending
	if LI != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bS
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ef
	if base.I32_wrap_i64(bS) == 0 {
		goto em
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rt
	Fn1531(m, b+9280, b+2048, 67544, b+2032, 1425752, 1)
	a = m.M
	LJ = m.ExcPending
	if LJ != 0 {
		goto a
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rx
	Fn2612(m, b+9280, b+2016, 87936, 1425824)
	a = m.M
	LK = m.ExcPending
	if LK != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rz
	LL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if LL == 0 {
		goto el
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = rD
	Fn1531(m, b+9280, b+2000, 97256, b+1984, 1425896, 1)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rH
	LN = 2
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(j6<<1)+uint32(_consts[239]))))
	cD = j6 * 12
	br = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[240])))
	LO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[241])))
	if uint32(LO) <= uint32(br) {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[240]))) = br + j7
	LP = *(*int32)(unsafe.Add(a, _consts[242]))
	LQ = 7
	*(*uint8)(unsafe.Add(a, uint32(LP+int32(uint32(br)>>4)))) = uint8(LQ)
	bs = br
fe:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(bs)
	LS = 0
	LT = *(*int32)(unsafe.Add(a, _consts[66]))
	bt = LT + bs
	*(*uint16)(unsafe.Add(a, uint32(bt)+2)) = uint16(LN)
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(LS)
	*(*int64)(unsafe.Add(a, uint32(bt)+4)) = 65536
	j8 = bs + 16
	j9 = 2147483647
	if uint32(j8) < uint32(j9) {
		goto ff
	}
	ka = j9
fg:
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ka
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rJ
	LU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if LU == 0 {
		goto ek
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = rN
	Fn1531(m, b+9280, b+1968, 67616, b+1952, 1425968, 1)
	a = m.M
	LV = m.ExcPending
	if LV != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = rR
	Fn687(m, b+9280, b+1936)
	a = m.M
	LW = m.ExcPending
	if LW != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = rT
	Fn2612(m, b+9280, b+1920, 110656, 1426040)
	a = m.M
	LX = m.ExcPending
	if LX != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eg
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rV
	cE = base.I32_wrap_i64(bh)
	if cE != 33 {
		goto fh
	}
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rX
	LY = 0
	LZ = m.G0
	e = LZ - 48
	m.G0 = e
	kb = *(*int32)(unsafe.Add(a, _consts[66]))
	UW = *(*float64)(unsafe.Add(a, uint32(b+1904)))
	cF = kb + base.I32_trunc_sat_f64_u(UW)
	L0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if L0 == LY {
		goto fi
	}
	L2 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if L2 != 0 {
		goto fj
	}
fi:
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eh
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eh
u:
	ej = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ej
	rY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = rY
	kc = base.I32_wrap_i64(ej)
	if kc == 33 {
		goto fk
	}
	if kc != 6 {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = 4665034322607079424
bB:
	m.G0 = e + 48
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = r2
	Ma = Fn2593(m, b+1888, 7576, 6)
	a = m.M
	dt = base.F64_convert_i32_s(Ma)
fm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dt
	if base.F64_eq(dt, float64(0)) != 0 {
		goto bC
	}
	if bh&4294967295 != 7 {
		goto fn
	}
	UY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(UY) == 0 {
		goto bC
	}
fn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aV
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2992)))
	UZ = *(*float64)(unsafe.Add(a, uint32(U)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = UZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ek
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bi
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = r5
	Fn1682(m, b+9280, b+1872, b+1856, b+1840)
	a = m.M
	Mb = m.ExcPending
	if Mb != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = r7
fo:
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if Mc == 0 {
		goto ej
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = sc
	Fn1531(m, b+9280, b+1824, 67600, b+1808, 1426112, 1)
	a = m.M
	Md = m.ExcPending
	if Md != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = si
	Fn2612(m, b+9280, b+1792, 87936, 1426184)
	a = m.M
	Me = m.ExcPending
	if Me != 0 {
		goto a
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sk
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if Mf == 0 {
		goto ei
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = so
	Fn1531(m, b+9280, b+1776, 97256, b+1760, 1426256, 1)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ss
	Fn2612(m, b+9280, b+1744, 110672, 1426328)
	a = m.M
	Mh = m.ExcPending
	if Mh != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bT
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = el
	kd = base.I32_wrap_i64(bT)
	if kd != 33 {
		goto fp
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = su
	Mi = 0
	Mj = m.G0
	f = Mj - 48
	m.G0 = f
	ke = *(*int32)(unsafe.Add(a, _consts[66]))
	U1 = *(*float64)(unsafe.Add(a, uint32(b+1728)))
	cG = ke + base.I32_trunc_sat_f64_u(U1)
	Mk = *(*int32)(unsafe.Add(a, uint32(cG)))
	if Mk == Mi {
		goto fq
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if Ml != 0 {
		goto fr
	}
fq:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = em
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = em
v:
	eo = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eo
	sv = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = sv
	kf = base.I32_wrap_i64(eo)
	if kf == 33 {
		goto fs
	}
	if kf != 6 {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 4665034322607079424
bD:
	m.G0 = f + 48
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = sz
	Mn = Fn2593(m, b+1712, 7560, 8)
	a = m.M
	nE = base.F64_convert_i32_s(Mn)
fu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nE
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sA
	ep = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ep
	U3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(U3, float64(0)) != 0 {
		goto fv
	}
	sB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = sI
	Fn118(m, b+9280, l1, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	Mo = m.ExcPending
	if Mo != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = sM
	Fn2612(m, b+9280, b+1632, 87936, 1426760)
	a = m.M
	Mp = m.ExcPending
	if Mp != 0 {
		goto a
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sO
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if Mq == 0 {
		goto eh
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = sS
	Fn1531(m, b+9152, b+1616, 97256, b+1600, 1426832, 1)
	a = m.M
	Mr = m.ExcPending
	if Mr != 0 {
		goto a
	}
fv:
	sT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = sU
	Fn2612(m, b+9280, b+1584, 110672, 1426904)
	a = m.M
	Ms = m.ExcPending
	if Ms != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eq
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sV
	kg = base.I32_wrap_i64(eq)
	if kg != 33 {
		goto fw
	}
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = sX
	Mt = 0
	Mu = m.G0
	g = Mu - 48
	m.G0 = g
	kh = *(*int32)(unsafe.Add(a, _consts[66]))
	U4 = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	cH = kh + base.I32_trunc_sat_f64_u(U4)
	Mv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if Mv == Mt {
		goto fx
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if Mw != 0 {
		goto fy
	}
fx:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = er
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = er
w:
	et = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = et
	sY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = sY
	ki = base.I32_wrap_i64(et)
	if ki == 33 {
		goto fz
	}
	if ki != 6 {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = 4665034322607079424
bE:
	m.G0 = g + 48
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = s2
	My = Fn2593(m, b+1552, 7560, 8)
	a = m.M
	bK = base.F64_convert_i32_s(My)
fB:
	eu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s3
	nG = float64(0)
	if base.F64_gt(bK, nG)|base.F64_lt(bK, nG) != 0 {
		goto fC
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = s5
	Fn2612(m, b+9280, b+1536, 107944, 1426976)
	a = m.M
	Mz = m.ExcPending
	if Mz != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ev
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s6
	kj = base.I32_wrap_i64(ev)
	if kj != 33 {
		goto fD
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = s8
	MA = 0
	MB = m.G0
	h = MB - 48
	m.G0 = h
	kk = *(*int32)(unsafe.Add(a, _consts[66]))
	U6 = *(*float64)(unsafe.Add(a, uint32(b+1520)))
	cI = kk + base.I32_trunc_sat_f64_u(U6)
	MC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if MC == MA {
		goto fE
	}
	MD = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if MD != 0 {
		goto fF
	}
fE:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ew
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ew
x:
	ey = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ey
	s9 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = s9
	kl = base.I32_wrap_i64(ey)
	if kl == 33 {
		goto fG
	}
	if kl != 6 {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 4665034322607079424
bF:
	m.G0 = h + 48
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = td
	MF = Fn2593(m, b+1504, 7560, 8)
	a = m.M
	nI = base.F64_convert_i32_s(MF)
fI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nI
	ez = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ez
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = te
fC:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bU
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tf
	if 1 < uint64(bU+-1) {
		goto fJ
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	nK = float64(0)
	if base.F64_gt(nJ, nK)|base.F64_lt(nJ, nK) != 1 {
		goto ax
	}
bG:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bV
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tF
	if 1 < uint64(bV+-1) {
		goto fK
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	nM = float64(0)
	if base.F64_gt(nL, nM)|base.F64_lt(nL, nM) != 1 {
		goto ay
	}
bH:
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = uZ
	Fn2612(m, b+9280, b+848, 99008, 1431800)
	a = m.M
	Np = m.ExcPending
	if Np != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eY
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u0
	kE = base.I32_wrap_i64(eY)
	if kE != 33 {
		goto fL
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u2
	Nq = 0
	Nr = m.G0
	n = Nr - 48
	m.G0 = n
	kF = *(*int32)(unsafe.Add(a, _consts[66]))
	Vk = *(*float64)(unsafe.Add(a, uint32(b+832)))
	cO = kF + base.I32_trunc_sat_f64_u(Vk)
	Ns = *(*int32)(unsafe.Add(a, uint32(cO)))
	if Ns == Nq {
		goto fM
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if Nt != 0 {
		goto fN
	}
fM:
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = eZ
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = eZ
y:
	e1 = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = e1
	u3 = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = u3
	kG = base.I32_wrap_i64(e1)
	if kG == 33 {
		goto fO
	}
	if kG != 6 {
		goto fP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 4665034322607079424
bI:
	m.G0 = n + 48
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u7
	Nv = Fn2593(m, b+816, 7560, 8)
	a = m.M
	nW = base.F64_convert_i32_s(Nv)
fQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nW
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u8
	e2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e2
	Vm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(Vm, float64(0)) != 0 {
		goto fR
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Nw == 0 {
		goto ef
	}
	e3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = e3
	e4 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = e4
	u9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = va
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e3
	Fn1139(m, b+8784, b+800, b+784, -1554927784)
	a = m.M
	Nx = m.ExcPending
	if Nx != 0 {
		goto a
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if vb == 1 {
		kH = b + 8784
		goto fS
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = vd
	Fn1001(m, b+8496, b+768)
	a = m.M
	Ny = m.ExcPending
	if Ny != 0 {
		goto a
	}
	kH = b + 8496
fS:
	aW = *(*float64)(unsafe.Add(a, uint32(kH)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto fT
	}
	kJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
fU:
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = e5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_s(kJ | 4194308)
	ve = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e5
	Fn1531(m, b+9280, b+752, 32800, b+736, 1431872, 1)
	a = m.M
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vi
fR:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
	goto d
cx:
	if d0 == 0 {
		goto aZ
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qE
	Lk = Fn2487(m, b+2352)
	a = m.M
	if Lk == 0 {
		goto aZ
	}
	goto aY
e0:
	Lp = Fn2503(m, j2, 7)
	a = m.M
	bp = Lp
	goto e1
e2:
	j5 = j3
	goto e3
av:
	bQ = d1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bb)) | -2251799813685248
	goto by
e4:
	if base.F64_ge(bb, float64(0)) == 0 {
		goto fV
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) != 0 {
		goto av
	}
fV:
	qL = Fn2603(m, bb)
	a = m.M
	Lu = m.ExcPending
	if Lu != 0 {
		goto a
	}
	bQ = qL
	goto by
e5:
	d4 = 9221120237041090560
	goto e6
aw:
	bR = d5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bc)) | -2251799813685248
	goto bz
e7:
	if base.F64_ge(bc, float64(0)) == 0 {
		goto fW
	}
	if base.F64_lt(bc, float64(4.294967296e+09)) != 0 {
		goto aw
	}
fW:
	qM = Fn2603(m, bc)
	a = m.M
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	bR = qM
	goto bz
e8:
	d8 = 9221120237041090560
	goto e9
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	goto fc
fd:
	LR = Fn2503(m, j7, 7)
	a = m.M
	bs = LR
	goto fe
ff:
	ka = j8
	goto fg
fh:
	dt = base.F64_convert_i32_u(base.B2i32(2 < uint32(cE&-5)) & base.B2i32(cE&-129 != 67))
	goto fm
fj:
	L3 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	ag = *(*int64)(unsafe.Add(a, uint32(kb+L3)))
	if ag == 0 {
		ei = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ei
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ei
		goto u
	}
	if !(18444492273895866367 < uint64(ag)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ag
		goto u
	}
	if ag&4398046511104 != 0 {
		Fn2482(m, e+32, ag)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto u
fl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = 4665051914793123840
	goto bB
fk:
	rZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r0
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = 195
	UX = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(UX))
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aV
	r8 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r8
	U0 = *(*float64)(unsafe.Add(a, uint32(U)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U0
	goto fo
fp:
	if kd == 6 {
		goto fX
	}
	nD = float64(0)
fY:
	nE = nD
	goto fu
fr:
	Mm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(ke+Mm)))
	if ah == 0 {
		en = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = en
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = en
		goto v
	}
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = ah
		goto v
	}
	if ah&4398046511104 != 0 {
		Fn2482(m, f+32, ah)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto v
ft:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 4665051914793123840
	goto bD
fs:
	sw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = sx
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 195
	U2 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U2))
	goto bD
fX:
	nD = float64(1)
	goto fY
fw:
	if kg == 6 {
		goto fZ
	}
	nF = float64(0)
f0:
	bK = nF
	goto fB
fy:
	Mx = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(kh+Mx)))
	if ai == 0 {
		es = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = es
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = es
		goto w
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = ai
		goto w
	}
	if ai&4398046511104 != 0 {
		Fn2482(m, g+32, ai)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto w
fA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = 4665051914793123840
	goto bE
fz:
	sZ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = s0
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 195
	U5 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U5))
	goto bE
fZ:
	nF = float64(1)
	goto f0
fD:
	if kj == 6 {
		goto f1
	}
	nH = float64(0)
f2:
	nI = nH
	goto fI
fF:
	ME = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aj = *(*int64)(unsafe.Add(a, uint32(kk+ME)))
	if aj == 0 {
		ex = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = ex
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = ex
		goto x
	}
	if !(18444492273895866367 < uint64(aj)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = aj
		goto x
	}
	if aj&4398046511104 != 0 {
		Fn2482(m, h+32, aj)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(aj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aj))
	goto x
fH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 4665051914793123840
	goto bF
fG:
	ta = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = tb
	Fn1283(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 195
	U7 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U7))
	goto bF
f1:
	nH = float64(1)
	goto f2
ax:
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = tj
	Fn2612(m, b+9280, b+1472, 110704, 1427048)
	a = m.M
	MH = m.ExcPending
	if MH != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eA
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tk
	km = base.I32_wrap_i64(eA)
	if km != 33 {
		goto f3
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = tm
	MI = 0
	MJ = m.G0
	i = MJ - 48
	m.G0 = i
	kn = *(*int32)(unsafe.Add(a, _consts[66]))
	U8 = *(*float64)(unsafe.Add(a, uint32(b+1456)))
	cJ = kn + base.I32_trunc_sat_f64_u(U8)
	MK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if MK == MI {
		goto f4
	}
	ML = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if ML != 0 {
		goto f5
	}
f4:
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eB
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eB
z:
	eD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eD
	tn = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = tn
	ko = base.I32_wrap_i64(eD)
	if ko == 33 {
		goto f6
	}
	if ko != 6 {
		goto f7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 4665034322607079424
bJ:
	m.G0 = i + 48
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = tr
	MN = Fn2593(m, b+1440, 7560, 8)
	a = m.M
	kp = base.B2i32(MN == 0)
f8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(kp)
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ts
	eE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eE
	Va = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.F64_eq(Va, float64(0)) != 0 {
		goto f9
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = tu
	Fn2612(m, b+9104, b+1424, 110736, 1427120)
	a = m.M
	MO = m.ExcPending
	if MO != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if kq != 33 {
		goto ga
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = tw
	MP = 0
	MQ = m.G0
	j = MQ - 48
	m.G0 = j
	kr = *(*int32)(unsafe.Add(a, _consts[66]))
	Vb = *(*float64)(unsafe.Add(a, uint32(b+1408)))
	cK = kr + base.I32_trunc_sat_f64_u(Vb)
	MR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if MR == MP {
		goto gb
	}
	MS = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if MS != 0 {
		goto gc
	}
gb:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = eF
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eF
A:
	eH = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eH
	tx = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = tx
	ks = base.I32_wrap_i64(eH)
	if ks == 33 {
		goto gd
	}
	if ks != 6 {
		goto ge
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 4665034322607079424
bK:
	m.G0 = j + 48
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tB
	MU = Fn2593(m, b+1392, 7560, 8)
	a = m.M
	kt = base.B2i32(MU == 0)
gf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(kt)
	eI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eI
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tC
f9:
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tE
	goto bG
fJ:
	if bU == 0 {
		goto ax
	}
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = th
	MG = Fn2487(m, b+1488)
	a = m.M
	if MG != 0 {
		goto bG
	}
	goto ax
f3:
	kp = base.B2i32(km != 6)
	goto f8
f5:
	MM = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ak = *(*int64)(unsafe.Add(a, uint32(kn+MM)))
	if ak == 0 {
		eC = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = eC
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = eC
		goto z
	}
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ak
		goto z
	}
	if ak&4398046511104 != 0 {
		Fn2482(m, i+32, ak)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(ak)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ak))
	goto z
f7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 4665051914793123840
	goto bJ
f6:
	to = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = tp
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 195
	U9 = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U9))
	goto bJ
ga:
	kt = base.B2i32(kq != 6)
	goto gf
gc:
	MT = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	al = *(*int64)(unsafe.Add(a, uint32(kr+MT)))
	if al == 0 {
		eG = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = eG
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = eG
		goto A
	}
	if !(18444492273895866367 < uint64(al)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = al
		goto A
	}
	if al&4398046511104 != 0 {
		Fn2482(m, j+32, al)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	goto A
ge:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = 4665051914793123840
	goto bK
gd:
	ty = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = tz
	Fn1283(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 195
	Vc = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vc))
	goto bK
ay:
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = tJ
	Fn2612(m, b+9136, b+1360, 97256, 1427192)
	a = m.M
	MW = m.ExcPending
	if MW != 0 {
		goto a
	}
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = tN
	Fn2612(m, b+9120, b+1344, 110736, 1427264)
	a = m.M
	MX = m.ExcPending
	if MX != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ku != 33 {
		goto gg
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = tP
	MY = 0
	MZ = m.G0
	k = MZ - 48
	m.G0 = k
	kv = *(*int32)(unsafe.Add(a, _consts[66]))
	Vd = *(*float64)(unsafe.Add(a, uint32(b+1328)))
	cL = kv + base.I32_trunc_sat_f64_u(Vd)
	M0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if M0 == MY {
		goto gh
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if M1 != 0 {
		goto gi
	}
gh:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eJ
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eJ
B:
	eL = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eL
	tQ = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = tQ
	kw = base.I32_wrap_i64(eL)
	if kw == 33 {
		goto gj
	}
	if kw != 6 {
		goto gk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 4665034322607079424
bL:
	m.G0 = k + 48
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tU
	M3 = Fn2593(m, b+1312, 7560, 8)
	a = m.M
	nO = base.F64_convert_i32_s(M3)
gl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nO
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tV
	eM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eM
	Vf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.F64_eq(Vf, float64(0)) != 0 {
		goto gm
	}
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tX
	Fn2612(m, b+9072, b+1296, 110736, 1427336)
	a = m.M
	M4 = m.ExcPending
	if M4 != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = t1
	Fn1693(m, b+9088, b+1280, b+1264)
	a = m.M
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
gm:
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t3
	Fn2612(m, b+9280, b+1248, 110704, 1427408)
	a = m.M
	M6 = m.ExcPending
	if M6 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eN
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t4
	kx = base.I32_wrap_i64(eN)
	if kx != 33 {
		goto gn
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = t6
	M7 = 0
	M8 = m.G0
	l = M8 - 48
	m.G0 = l
	ky = *(*int32)(unsafe.Add(a, _consts[66]))
	Vg = *(*float64)(unsafe.Add(a, uint32(b+1232)))
	cM = ky + base.I32_trunc_sat_f64_u(Vg)
	M9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if M9 == M7 {
		goto gp
	}
	Na = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if Na != 0 {
		goto gq
	}
gp:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = eO
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = eO
C:
	eQ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = eQ
	t7 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = t7
	kz = base.I32_wrap_i64(eQ)
	if kz == 33 {
		goto gr
	}
	if kz != 6 {
		goto gs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = 4665034322607079424
bM:
	m.G0 = l + 48
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ub
	Nc = Fn2593(m, b+1216, 7560, 8)
	a = m.M
	nQ = base.F64_convert_i32_s(Nc)
gt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nQ
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uc
	eR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eR
	Vi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(Vi, float64(0)) != 0 {
		goto gu
	}
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ue
	Fn2612(m, b+9024, b+1200, 110704, 1427480)
	a = m.M
	Nd = m.ExcPending
	if Nd != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ui
	Fn1693(m, b+9040, b+1184, b+1168)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
gu:
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = um
	Fn2612(m, b+9008, b+1152, 97256, 1427552)
	a = m.M
	Nf = m.ExcPending
	if Nf != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if eT != 1 {
		goto gv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	kA = base.B2i32(eS != 1) | base.F64_ne(bL, bM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(kA)
	if kA != 0 {
		goto D
	}
az:
	uE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = uL
	Fn614(m, b+9280, l1, b+992, b+976, b+960, b+944)
	a = m.M
	Nk = m.ExcPending
	if Nk != 0 {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2560)))
	du = *(*float64)(unsafe.Add(a, uint32(U)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(cN) & 255
	if 1 < uint32((cN+-1)&255) {
		goto gw
	}
	nT = float64(0)
	if base.F64_gt(du, nT)|base.F64_lt(du, nT) == 1 {
		goto bN
	}
aA:
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = uR
	Fn2612(m, b+8960, b+896, 87936, 1431656)
	a = m.M
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if Nn == 0 {
		goto eg
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = uV
	Fn1531(m, b+9280, b+880, 97256, b+864, 1431728, 1)
	a = m.M
	No = m.ExcPending
	if No != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = uX
	goto bH
fK:
	if bV == 0 {
		goto ay
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = tH
	MV = Fn2487(m, b+1376)
	a = m.M
	if MV != 0 {
		goto bH
	}
	goto ay
gg:
	if ku == 6 {
		goto gx
	}
	nN = float64(0)
gy:
	nO = nN
	goto gl
gi:
	M2 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	am = *(*int64)(unsafe.Add(a, uint32(kv+M2)))
	if am == 0 {
		eK = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = eK
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = eK
		goto B
	}
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = am
		goto B
	}
	if am&4398046511104 != 0 {
		Fn2482(m, k+32, am)
		a = m.M
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(am)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(am))
	goto B
gk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 4665051914793123840
	goto bL
gj:
	tR = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = tS
	Fn1283(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 195
	Ve = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Ve))
	goto bL
gx:
	nN = float64(1)
	goto gy
gn:
	if kx == 6 {
		goto gz
	}
	nP = float64(0)
gA:
	nQ = nP
	goto gt
gq:
	Nb = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	an = *(*int64)(unsafe.Add(a, uint32(ky+Nb)))
	if an == 0 {
		eP = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = eP
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = eP
		goto C
	}
	if !(18444492273895866367 < uint64(an)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = an
		goto C
	}
	if an&4398046511104 != 0 {
		Fn2482(m, l+32, an)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(an)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(an))
	goto C
gs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = 4665051914793123840
	goto bM
gr:
	t8 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = t9
	Fn1283(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 195
	Vh = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vh))
	goto bM
gz:
	nP = float64(1)
	goto gA
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aV
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3312)))
	Vj = *(*float64)(unsafe.Add(a, uint32(U)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eU
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ur
	Fn2612(m, b+8944, b+1104, 67448, 1427624)
	a = m.M
	Nh = m.ExcPending
	if Nh != 0 {
		goto a
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = uv
	Fn2612(m, b+8912, b+1088, 97256, 1427696)
	a = m.M
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	eV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eV
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = eW
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = uD
	Fn2439(m, b+8992, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	Nj = m.ExcPending
	if Nj != 0 {
		goto a
	}
	goto az
gv:
	kB = base.I32_wrap_i64(eS)
	kC = base.I32_wrap_i64(eT)
	if kC&-129 != 67 {
		goto gB
	}
	if kB&-129 == 67 {
		goto gC
	}
gB:
	if kC == kB {
		goto gD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4607182418800017408
	goto D
gC:
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = uq
	kD = Fn2594(m, b+1136, b+1120)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if kD != 0 {
		goto gE
	}
	nS = float64(1)
gF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nS
	if kD != 0 {
		goto az
	}
	goto D
gD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	Ng = base.B2i32(base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM))
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM) {
		goto gG
	}
	nR = float64(0)
gH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nR
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bM) {
		goto D
	}
	goto az
gG:
	nR = float64(1)
	goto gH
gE:
	nS = float64(0)
	goto gF
bN:
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(U)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = eX
	nU = *(*float64)(unsafe.Add(a, uint32(U)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = nU
	if eX != 7 {
		goto bn
	}
	if base.I32_trunc_sat_f64_u(nU) != 0 {
		goto bn
	}
	goto aA
gw:
	if cN&255 == 0 {
		goto aA
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = uN
	Nl = Fn2487(m, b+928)
	a = m.M
	if Nl == 0 {
		goto aA
	}
	goto bN
fL:
	if kE == 6 {
		goto gI
	}
	nV = float64(0)
gJ:
	nW = nV
	goto fQ
fN:
	Nu = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	ao = *(*int64)(unsafe.Add(a, uint32(kF+Nu)))
	if ao == 0 {
		e0 = 0
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = e0
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = e0
		goto y
	}
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = ao
		goto y
	}
	if ao&4398046511104 != 0 {
		Fn2482(m, n+32, ao)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto y
fP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 4665051914793123840
	goto bI
fO:
	u4 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = u5
	Fn1283(m, n+32, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 195
	Vl = *(*float64)(unsafe.Add(a, uint32(n)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vl))
	goto bI
gI:
	nV = float64(1)
	goto gJ
fT:
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		kI = 0
		goto gK
	}
	nX = float64(4.294967296e+09)
	dv = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), nX)), aW)
	if base.F64_lt(dv, float64(0)) != 0 {
		goto gL
	}
	nY = dv
gM:
	kI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nY))
gK:
	kJ = kI
	goto fU
gL:
	nY = base.F64_add(dv, nX)
	goto gM
bo:
	zr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = zs
	Fn2612(m, b+9280, b+7536, 87856, 1435184)
	a = m.M
	Ps = m.ExcPending
	if Ps != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gm
	zt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = zw
	Fn109(m, b+9280, b+7520, b+7504)
	a = m.M
	Pt = m.ExcPending
	if Pt != 0 {
		goto a
	}
	zx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = zy
	Fn2612(m, b+9280, b+7488, 87976, 1435760)
	a = m.M
	Pu = m.ExcPending
	if Pu != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cb
	zz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	zA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = zz
	Fn370(m, b+8848, l1, b+7472, b+7456)
	a = m.M
	Pv = m.ExcPending
	if Pv != 0 {
		goto a
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if Pw == 0 {
		goto eb
	}
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = zE
	Fn1531(m, b+9280, b+7440, 67544, b+7424, 1435832, 1)
	a = m.M
	Px = m.ExcPending
	if Px != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = zI
	Fn2612(m, b+9280, b+7408, 87904, 1435904)
	a = m.M
	Py = m.ExcPending
	if Py != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = gp
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = zK
	Fn2612(m, b+9280, b+7392, 67600, 1435976)
	a = m.M
	Pz = m.ExcPending
	if Pz != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gr
	zL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = zM
	Fn2612(m, b+9280, b+7376, 110656, 1436048)
	a = m.M
	PA = m.ExcPending
	if PA != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bl
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	be = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gt
	ls = *(*int32)(unsafe.Add(a, _consts[66]))
	W = ls + l1
	zN = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = zN
	VW = *(*float64)(unsafe.Add(a, uint32(W)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = VW
	c4 = base.I32_wrap_i64(bl)
	if c4 != 33 {
		goto gN
	}
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = zP
	PB = 0
	PC = m.G0
	z = PC - 48
	m.G0 = z
	lt = *(*int32)(unsafe.Add(a, _consts[66]))
	VX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	c5 = lt + base.I32_trunc_sat_f64_u(VX)
	PD = *(*int32)(unsafe.Add(a, uint32(c5)))
	if PD == PB {
		goto gO
	}
	PE = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if PE != 0 {
		goto gP
	}
gO:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = gu
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = gu
E:
	gw = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = gw
	zQ = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = zQ
	lu = base.I32_wrap_i64(gw)
	if lu == 33 {
		goto gQ
	}
	if lu != 6 {
		goto gR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 4665034322607079424
bO:
	m.G0 = z + 48
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = zU
	PG = Fn2593(m, b+7344, 7576, 6)
	a = m.M
	oF = base.F64_convert_i32_s(PG)
gS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = oF
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = zV
	gx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gx
	VZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_eq(VZ, float64(0)) != 0 {
		goto gT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	V0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.B2i32(bl&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(V0) != 0))
gT:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cd
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zW
	if 1 < uint64(cd+-1) {
		goto gU
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	oH = float64(0)
	if base.F64_gt(oG, oH)|base.F64_lt(oG, oH) == 1 {
		goto bP
	}
aB:
	z4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = z5
	Fn2612(m, b+9280, b+7264, 110672, 1436120)
	a = m.M
	PJ = m.ExcPending
	if PJ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ce
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gz
	bx = base.I32_wrap_i64(ce)
	if bx != 33 {
		goto gV
	}
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = z7
	PK = 0
	PL = m.G0
	A = PL - 48
	m.G0 = A
	lv = *(*int32)(unsafe.Add(a, _consts[66]))
	V2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	c6 = lv + base.I32_trunc_sat_f64_u(V2)
	PM = *(*int32)(unsafe.Add(a, uint32(c6)))
	if PM == PK {
		goto gW
	}
	PN = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if PN != 0 {
		goto gX
	}
gW:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = gA
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = gA
F:
	gC = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = gC
	z8 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = z8
	lw = base.I32_wrap_i64(gC)
	if lw == 33 {
		goto gY
	}
	if lw != 6 {
		goto gZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 4665034322607079424
bQ:
	m.G0 = A + 48
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = Ac
	PP = Fn2593(m, b+7232, 7560, 8)
	a = m.M
	bO = base.F64_convert_i32_s(PP)
g0:
	gD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bO
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ad
	oJ = float64(0)
	if base.F64_gt(bO, oJ)|base.F64_lt(bO, oJ) != 0 {
		goto g1
	}
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = Af
	Fn2612(m, b+9280, b+7216, 107944, 1436192)
	a = m.M
	PQ = m.ExcPending
	if PQ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gE
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ag
	lx = base.I32_wrap_i64(gE)
	if lx != 33 {
		goto g2
	}
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = Ai
	PR = 0
	PS = m.G0
	B = PS - 48
	m.G0 = B
	ly = *(*int32)(unsafe.Add(a, _consts[66]))
	V4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	c7 = ly + base.I32_trunc_sat_f64_u(V4)
	PT = *(*int32)(unsafe.Add(a, uint32(c7)))
	if PT == PR {
		goto g3
	}
	PU = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if PU != 0 {
		goto g4
	}
g3:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = gF
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = gF
G:
	gH = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = gH
	Aj = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = Aj
	lz = base.I32_wrap_i64(gH)
	if lz == 33 {
		goto g5
	}
	if lz != 6 {
		goto g6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = 4665034322607079424
bR:
	m.G0 = B + 48
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = An
	PW = Fn2593(m, b+7184, 7560, 8)
	a = m.M
	oL = base.F64_convert_i32_s(PW)
g7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oL
	gI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gI
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ao
g1:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bn
	if 1 < uint64(bn+-1) {
		goto g8
	}
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	oN = float64(0)
	if base.F64_gt(oM, oN)|base.F64_lt(oM, oN) != 1 {
		goto aC
	}
bS:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cf
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = AP
	if 1 < uint64(cf+-1) {
		goto g9
	}
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	oP = float64(0)
	if base.F64_gt(oO, oP)|base.F64_lt(oO, oP) != 1 {
		goto aD
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	*(*int64)(unsafe.Add(a, uint32(W)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	Wb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	Qh = 2
	*(*uint8)(unsafe.Add(a, uint32(ls+base.I32_trunc_sat_f64_u(Wb))+2576)) = uint8(Qh)
	Bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = Bc
	Fn2612(m, b+9280, b+6896, 87936, 1436408)
	a = m.M
	Qi = m.ExcPending
	if Qi != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gY
	Qj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if Qj == 0 {
		goto ea
	}
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = Bg
	Fn1531(m, b+9280, b+6880, 97256, b+6864, 1436480, 1)
	a = m.M
	Qk = m.ExcPending
	if Qk != 0 {
		goto a
	}
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = Bq
	Fn614(m, b+9280, l1, b+6848, b+6832, b+6816, b+6800)
	a = m.M
	Ql = m.ExcPending
	if Ql != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2560)))
	dA = *(*float64)(unsafe.Add(a, uint32(W)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(da) & 255
	if 1 < uint32((da+-1)&255) {
		goto ha
	}
	oX = float64(0)
	if base.F64_gt(dA, oX)|base.F64_lt(dA, oX) == 1 {
		goto bT
	}
aE:
	Bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Bu
	Fn2612(m, b+9280, b+6752, 87936, 1436552)
	a = m.M
	Qn = m.ExcPending
	if Qn != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g1
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if g4 != 1 {
		goto hb
	}
	if g3 != 1 {
		goto b
	}
	if base.F64_eq(oZ, o0) != 0 {
		goto aF
	}
b:
	if bx != 33 {
		goto hc
	}
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = BR
	Qx = 0
	Qy = m.G0
	E = Qy - 48
	m.G0 = E
	lS = *(*int32)(unsafe.Add(a, _consts[66]))
	Wg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	dc = lS + base.I32_trunc_sat_f64_u(Wg)
	Qz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if Qz == Qx {
		goto hd
	}
	QA = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if QA != 0 {
		goto he
	}
hd:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = hf
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = hf
H:
	hh = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = hh
	BS = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = BS
	lT = base.I32_wrap_i64(hh)
	if lT == 33 {
		goto hf
	}
	if lT != 6 {
		goto hg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 4665034322607079424
bU:
	m.G0 = E + 48
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = BW
	QC = Fn2593(m, b+6064, 7560, 8)
	a = m.M
	o7 = base.F64_convert_i32_s(QC)
hh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o7
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BX
	hi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hi
	Wi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(Wi, float64(0)) != 0 {
		goto hi
	}
	BY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = B5
	Fn118(m, b+9280, l1, b+6048, b+6032, b+6016, b+6000)
	a = m.M
	QD = m.ExcPending
	if QD != 0 {
		goto a
	}
	B6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = B7
	Fn2612(m, b+9280, b+5984, 87936, 1436768)
	a = m.M
	QE = m.ExcPending
	if QE != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ch
hi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = be
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2576)))
	Wj = *(*float64)(unsafe.Add(a, uint32(W)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Wj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(dd) & 255
	if 1 < uint32((dd+-1)&255) {
		goto hj
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	o9 = float64(0)
	if base.F64_gt(o8, o9)|base.F64_lt(o8, o9) != 1 {
		goto aG
	}
bV:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cj
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Co
	if 1 < uint64(cj+-1) {
		goto hk
	}
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	pb = float64(0)
	if base.F64_gt(pa, pb)|base.F64_lt(pa, pb) != 1 {
		goto aH
	}
bW:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cl
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = CB
	if 1 < uint64(cl+-1) {
		goto hl
	}
	pf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	pg = float64(0)
	if base.F64_gt(pf, pg)|base.F64_lt(pf, pg) == 1 {
		goto bX
	}
	goto aj
er:
	nZ = base.F64_convert_i32_u(base.B2i32(2 < uint32(cP&-5)) & base.B2i32(cP&-129 != 67))
	goto ew
et:
	NL = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ap = *(*int64)(unsafe.Add(a, uint32(kL+NL)))
	if ap == 0 {
		fc = 0
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = fc
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = fc
		goto q
	}
	if !(18444492273895866367 < uint64(ap)) {
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = ap
		goto q
	}
	if ap&4398046511104 != 0 {
		Fn2482(m, o+32, ap)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = int64(uint64(ap)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ap))
	goto q
ev:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 4665051914793123840
	goto bp
eu:
	vD = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vE
	Fn1283(m, o+32, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 195
	Vq = *(*float64)(unsafe.Add(a, uint32(o)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vq))
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2992)))
	Vt = *(*float64)(unsafe.Add(a, uint32(V)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Vt
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = bk
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = vN
	Fn1682(m, b+9216, b+4256, b+4240, b+4224)
	a = m.M
	NO = m.ExcPending
	if NO != 0 {
		goto a
	}
	goto ao
ey:
	if bZ == 0 {
		goto ao
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = vK
	NN = Fn2487(m, b+4272)
	a = m.M
	if NN == 0 {
		goto ao
	}
	goto bq
ez:
	if bv == 6 {
		goto hm
	}
	n2 = float64(0)
hn:
	bN = n2
	goto eE
eB:
	NU = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aq = *(*int64)(unsafe.Add(a, uint32(kN+NU)))
	if aq == 0 {
		fi = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = fi
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = fi
		goto r
	}
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = aq
		goto r
	}
	if aq&4398046511104 != 0 {
		Fn2482(m, p+32, aq)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(aq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aq))
	goto r
eD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 4665051914793123840
	goto br
eC:
	vT = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = vU
	Fn1283(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = 195
	Vv = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vv))
	goto br
hm:
	n2 = float64(1)
	goto hn
eG:
	if kP == 6 {
		goto ho
	}
	n4 = float64(0)
hp:
	n5 = n4
	goto eL
eI:
	N1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(kQ+N1)))
	if ar == 0 {
		fn = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = fn
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = fn
		goto s
	}
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = ar
		goto s
	}
	if ar&4398046511104 != 0 {
		Fn2482(m, q+32, ar)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(ar)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ar))
	goto s
eK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 4665051914793123840
	goto bs
eJ:
	v4 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v5
	Fn1283(m, q+32, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 195
	Vx = *(*float64)(unsafe.Add(a, uint32(q)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vx))
	goto bs
ho:
	n4 = float64(1)
	goto hp
eM:
	kS = base.I32_wrap_i64(fq)
	kT = base.I32_wrap_i64(b1)
	if kT&-129 != 67 {
		goto hq
	}
	if kS&-129 == 67 {
		we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = we
		wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = wf
		wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		*(*int64)(unsafe.Add(a, uint32(b)+4080)) = wg
		wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		*(*int64)(unsafe.Add(a, uint32(b)+4088)) = wh
		N4 = Fn2594(m, b+4096, b+4080)
		a = m.M
		a8 = base.B2i32(N4 == 0)
		goto ap
	}
hq:
	if kT != kS {
		a8 = 1
		goto ap
	}
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(n7) != base.I32_trunc_sat_f64_u(n6))
	goto ap
aq:
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = wm
	Fn2612(m, b+9280, b+4048, 110872, 1432520)
	a = m.M
	N6 = m.ExcPending
	if N6 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fr
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wn
	kU = base.I32_wrap_i64(fr)
	if kU != 33 {
		goto hr
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = wp
	N7 = 0
	N8 = m.G0
	r = N8 - 48
	m.G0 = r
	kV = *(*int32)(unsafe.Add(a, _consts[66]))
	Vy = *(*float64)(unsafe.Add(a, uint32(b+4032)))
	cT = kV + base.I32_trunc_sat_f64_u(Vy)
	N9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if N9 == N7 {
		goto hs
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if Oa != 0 {
		goto ht
	}
hs:
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = fs
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = fs
I:
	fu = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fu
	wq = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = wq
	kW = base.I32_wrap_i64(fu)
	if kW == 33 {
		goto hu
	}
	if kW != 6 {
		goto hv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = 4665034322607079424
bY:
	m.G0 = r + 48
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = wu
	Oc = Fn2593(m, b+4016, 7560, 8)
	a = m.M
	kX = base.B2i32(Oc == 0)
hw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(kX)
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wv
	fv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fv
	VA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(VA, float64(0)) != 0 {
		goto hx
	}
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = wx
	Fn2612(m, b+9280, b+4000, 110912, 1432592)
	a = m.M
	Od = m.ExcPending
	if Od != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fw
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = wy
	kY = base.I32_wrap_i64(fw)
	if kY != 33 {
		goto hy
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = wA
	Oe = 0
	Of = m.G0
	s = Of - 48
	m.G0 = s
	kZ = *(*int32)(unsafe.Add(a, _consts[66]))
	VB = *(*float64)(unsafe.Add(a, uint32(b+3984)))
	cU = kZ + base.I32_trunc_sat_f64_u(VB)
	Og = *(*int32)(unsafe.Add(a, uint32(cU)))
	if Og == Oe {
		goto hz
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if Oh != 0 {
		goto hA
	}
hz:
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = fx
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = fx
J:
	fz = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = fz
	wB = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = wB
	k0 = base.I32_wrap_i64(fz)
	if k0 == 33 {
		goto hB
	}
	if k0 != 6 {
		goto hC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = 4665034322607079424
bZ:
	m.G0 = s + 48
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = wF
	Oj = Fn2593(m, b+3968, 7560, 8)
	a = m.M
	k1 = base.B2i32(Oj == 0)
hD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(k1)
	fA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fA
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wG
hx:
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wI
	goto bt
eN:
	if b2 == 0 {
		goto aq
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = wk
	N5 = Fn2487(m, b+4064)
	a = m.M
	if N5 != 0 {
		goto bt
	}
	goto aq
hr:
	kX = base.B2i32(kU != 6)
	goto hw
ht:
	Ob = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	as = *(*int64)(unsafe.Add(a, uint32(kV+Ob)))
	if as == 0 {
		ft = 0
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = ft
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = ft
		goto I
	}
	if !(18444492273895866367 < uint64(as)) {
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = as
		goto I
	}
	if as&4398046511104 != 0 {
		Fn2482(m, r+32, as)
		a = m.M
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = int64(uint64(as)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(as))
	goto I
hv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = 4665051914793123840
	goto bY
hu:
	wr = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ws
	Fn1283(m, r+32, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = 195
	Vz = *(*float64)(unsafe.Add(a, uint32(r)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Vz))
	goto bY
hy:
	k1 = base.B2i32(kY != 6)
	goto hD
hA:
	Oi = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	at = *(*int64)(unsafe.Add(a, uint32(kZ+Oi)))
	if at == 0 {
		fy = 0
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = fy
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = fy
		goto J
	}
	if !(18444492273895866367 < uint64(at)) {
		*(*int64)(unsafe.Add(a, uint32(s)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(s)+32)) = at
		goto J
	}
	if at&4398046511104 != 0 {
		Fn2482(m, s+32, at)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = int64(uint64(at)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(at))
	goto J
hC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = 4665051914793123840
	goto bZ
hB:
	wC = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = wD
	Fn1283(m, s+32, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 195
	VC = *(*float64)(unsafe.Add(a, uint32(s)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VC))
	goto bZ
ar:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b4
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wM
	if 1 < uint64(b4+-1) {
		goto hE
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	od = float64(0)
	if base.F64_gt(oc, od)|base.F64_lt(oc, od) != 1 {
		goto aI
	}
b0:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b5
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wT
	if 1 < uint64(b5+-1) {
		goto hF
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	oh = float64(0)
	if base.F64_gt(og, oh)|base.F64_lt(og, oh) == 1 {
		goto b1
	}
	goto f
eO:
	if b3 == 0 {
		goto ar
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = wL
	Ok = Fn2487(m, b+3952)
	a = m.M
	if Ok != 0 {
		goto f
	}
	goto ar
aI:
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if fC != 1 {
		goto hG
	}
	bw = base.B2i32(fB != 1) | base.F64_ne(oe, of)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(bw)
	goto b0
hE:
	if b4 == 0 {
		goto aI
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = wO
	Ol = Fn2487(m, b+3936)
	a = m.M
	if Ol != 0 {
		goto b0
	}
	goto aI
hG:
	k2 = base.I32_wrap_i64(fB)
	k3 = base.I32_wrap_i64(fC)
	if k3&-129 != 67 {
		goto hH
	}
	if k2&-129 == 67 {
		wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		*(*int64)(unsafe.Add(a, uint32(b)+3928)) = wP
		wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		*(*int64)(unsafe.Add(a, uint32(b)+3920)) = wQ
		wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+3904)) = wR
		wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+3912)) = wS
		Om = Fn2594(m, b+3920, b+3904)
		a = m.M
		bw = base.B2i32(Om == 0)
		goto aJ
	}
hH:
	if k3 != k2 {
		bw = 1
		goto aJ
	}
	bw = base.B2i32(base.I32_trunc_sat_f64_u(oe) != base.I32_trunc_sat_f64_u(of))
	goto aJ
b1:
	wW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	w1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = w1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = w0
	Fn120(m, b+9280, l1, b+3872, b+3856, b+3840, b+3824)
	a = m.M
	Oo = m.ExcPending
	if Oo != 0 {
		goto a
	}
	goto f
hF:
	if b5 == 0 {
		goto f
	}
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = wV
	On = Fn2487(m, b+3888)
	a = m.M
	if On == 0 {
		goto f
	}
	goto b1
bu:
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = fF
	oj = *(*float64)(unsafe.Add(a, uint32(V)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = oj
	if fF != 7 {
		goto bm
	}
	if base.I32_trunc_sat_f64_u(oj) != 0 {
		goto bm
	}
	goto as
eP:
	if cV&255 == 0 {
		goto as
	}
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = xl
	Ou = Fn2487(m, b+3696)
	a = m.M
	if Ou == 0 {
		goto as
	}
	goto bu
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bd
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2576)))
	dx = *(*float64)(unsafe.Add(a, uint32(V)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(cW) & 255
	if 1 < uint32((cW+-1)&255) {
		goto hI
	}
	om = float64(0)
	if base.F64_gt(dx, om)|base.F64_lt(dx, om) == 1 {
		goto c
	}
	goto Z
eQ:
	k4 = base.I32_wrap_i64(fI)
	k5 = base.I32_wrap_i64(fJ)
	if k5&-129 != 67 {
		goto hJ
	}
	if k4&-129 == 67 {
		goto hK
	}
hJ:
	if k5 != k4 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ok) == base.I32_trunc_sat_f64_u(ol) {
		goto at
	}
	goto c
hK:
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = xr
	Ow = Fn2594(m, b+3648, b+3632)
	a = m.M
	if Ow == 0 {
		goto c
	}
	goto at
hI:
	if cW&255 == 0 {
		goto Z
	}
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = xt
	Ox = Fn2487(m, b+3616)
	a = m.M
	if Ox == 0 {
		goto Z
	}
	goto c
eR:
	if bv == 6 {
		goto hL
	}
	on = float64(0)
hM:
	oo = on
	goto eW
eT:
	OC = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	au = *(*int64)(unsafe.Add(a, uint32(k6+OC)))
	if au == 0 {
		fL = 0
		*(*int64)(unsafe.Add(a, uint32(t)+40)) = fL
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = fL
		goto t
	}
	if !(18444492273895866367 < uint64(au)) {
		*(*int64)(unsafe.Add(a, uint32(t)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = au
		goto t
	}
	if au&4398046511104 != 0 {
		Fn2482(m, t+32, au)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = int64(uint64(au)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(au))
	goto t
eV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 4665051914793123840
	goto bv
eU:
	xx = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = xy
	Fn1283(m, t+32, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	VF = *(*float64)(unsafe.Add(a, uint32(t)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VF))
	goto bv
hL:
	on = float64(1)
	goto hM
au:
	xO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	xR = *(*int64)(unsafe.Add(a, uint32(l4)))
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = xT
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = xR
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = xQ
	xU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = x1
	Fn119(m, b+9152, l1, b+3344, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	OH = m.ExcPending
	if OH != 0 {
		goto a
	}
	goto bw
eY:
	if cY&255 == 0 {
		goto au
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = xN
	OG = Fn2487(m, b+3360)
	a = m.M
	if OG != 0 {
		goto bw
	}
	goto au
bx:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b9
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x5
	if 1 < uint64(b9+-1) {
		goto hN
	}
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	ou = float64(0)
	if base.F64_gt(ot, ou)|base.F64_lt(ot, ou) != 1 {
		goto aK
	}
b2:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ca
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = yv
	if 1 < uint64(ca+-1) {
		goto hO
	}
	ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	ow = float64(0)
	if base.F64_gt(ov, ow)|base.F64_lt(ov, ow) != 1 {
		goto aL
	}
b3:
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = y9
	Fn2612(m, b+9280, b+2896, 99008, 1434392)
	a = m.M
	Ph = m.ExcPending
	if Ph != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gb
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = za
	lm = base.I32_wrap_i64(gb)
	if lm != 33 {
		goto hP
	}
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = zc
	Pi = 0
	Pj = m.G0
	y = Pj - 48
	m.G0 = y
	ln = *(*int32)(unsafe.Add(a, _consts[66]))
	VT = *(*float64)(unsafe.Add(a, uint32(b+2880)))
	c3 = ln + base.I32_trunc_sat_f64_u(VT)
	Pk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if Pk == Pi {
		goto hQ
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if Pl != 0 {
		goto hR
	}
hQ:
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = gc
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = gc
K:
	ge = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ge
	zd = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = zd
	lo = base.I32_wrap_i64(ge)
	if lo == 33 {
		goto hS
	}
	if lo != 6 {
		goto hT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = 4665034322607079424
b4:
	m.G0 = y + 48
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = zh
	Pn = Fn2593(m, b+2864, 7560, 8)
	a = m.M
	oC = base.F64_convert_i32_s(Pn)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oC
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = zi
	gf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gf
	VV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(VV, float64(0)) != 0 {
		goto aa
	}
	Po = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Po == 0 {
		goto ec
	}
	gg = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = gg
	gh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = gh
	zj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gh
	Fn1139(m, b+9280, b+2848, b+2832, -1554927784)
	a = m.M
	Pp = m.ExcPending
	if Pp != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = gi
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = zl
	if gi == 1 {
		lp = b + 8784
		goto hV
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = zn
	Fn1001(m, b+8496, b+2816)
	a = m.M
	Pq = m.ExcPending
	if Pq != 0 {
		goto a
	}
	lp = b + 8496
hV:
	aX = *(*float64)(unsafe.Add(a, uint32(lp)))
	if base.F64_lt(base.F64_abs(aX), float64(9.223372036854776e+18)) == 0 {
		goto hW
	}
	lr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
hX:
	gj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = gj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = base.F64_convert_i32_s(lr | 4194308)
	zo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = zq
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gj
	Fn1531(m, b+9280, b+2800, 32800, b+2784, 1434464, 1)
	a = m.M
	Pr = m.ExcPending
	if Pr != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gk
	goto aa
eZ:
	if b8 == 0 {
		goto ab
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = x4
	OI = Fn2487(m, b+3232)
	a = m.M
	if OI == 0 {
		goto ab
	}
	goto bx
aK:
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = x9
	Fn2612(m, b+9280, b+3200, 110704, 1433960)
	a = m.M
	OK = m.ExcPending
	if OK != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fO
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ya
	k8 = base.I32_wrap_i64(fO)
	if k8 != 33 {
		goto hY
	}
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = yc
	OL = 0
	OM = m.G0
	u = OM - 48
	m.G0 = u
	k9 = *(*int32)(unsafe.Add(a, _consts[66]))
	VI = *(*float64)(unsafe.Add(a, uint32(b+3184)))
	cZ = k9 + base.I32_trunc_sat_f64_u(VI)
	ON = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ON == OL {
		goto hZ
	}
	OO = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if OO != 0 {
		goto h0
	}
hZ:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = fP
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fP
L:
	fR = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fR
	yd = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = yd
	la = base.I32_wrap_i64(fR)
	if la == 33 {
		goto h1
	}
	if la != 6 {
		goto h2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = 4665034322607079424
b5:
	m.G0 = u + 48
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = yh
	OQ = Fn2593(m, b+3168, 7560, 8)
	a = m.M
	lb = base.B2i32(OQ == 0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(lb)
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yi
	fS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fS
	VK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.F64_eq(VK, float64(0)) != 0 {
		goto h4
	}
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = yk
	Fn2612(m, b+9056, b+3152, 110736, 1434032)
	a = m.M
	OR = m.ExcPending
	if OR != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if lc != 33 {
		goto h5
	}
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ym
	OS = 0
	OT = m.G0
	v = OT - 48
	m.G0 = v
	ld = *(*int32)(unsafe.Add(a, _consts[66]))
	VL = *(*float64)(unsafe.Add(a, uint32(b+3136)))
	c0 = ld + base.I32_trunc_sat_f64_u(VL)
	OU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if OU == OS {
		goto h6
	}
	OV = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if OV != 0 {
		goto h7
	}
h6:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = fT
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fT
M:
	fV = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fV
	yn = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = yn
	le = base.I32_wrap_i64(fV)
	if le == 33 {
		goto h8
	}
	if le != 6 {
		goto h9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 4665034322607079424
b6:
	m.G0 = v + 48
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = yr
	OX = Fn2593(m, b+3120, 7560, 8)
	a = m.M
	lf = base.B2i32(OX == 0)
ia:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(lf)
	fW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fW
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ys
h4:
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = yu
	goto b2
hN:
	if b9 == 0 {
		goto aK
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = x7
	OJ = Fn2487(m, b+3216)
	a = m.M
	if OJ != 0 {
		goto b2
	}
	goto aK
hY:
	lb = base.B2i32(k8 != 6)
	goto h3
h0:
	OP = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	av = *(*int64)(unsafe.Add(a, uint32(k9+OP)))
	if av == 0 {
		fQ = 0
		*(*int64)(unsafe.Add(a, uint32(u)+40)) = fQ
		*(*int64)(unsafe.Add(a, uint32(u)+32)) = fQ
		goto L
	}
	if !(18444492273895866367 < uint64(av)) {
		*(*int64)(unsafe.Add(a, uint32(u)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(u)+32)) = av
		goto L
	}
	if av&4398046511104 != 0 {
		Fn2482(m, u+32, av)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = int64(uint64(av)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(av))
	goto L
h2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = 4665051914793123840
	goto b5
h1:
	ye = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = yf
	Fn1283(m, u+32, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = 195
	VJ = *(*float64)(unsafe.Add(a, uint32(u)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VJ))
	goto b5
h5:
	lf = base.B2i32(lc != 6)
	goto ia
h7:
	OW = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aw = *(*int64)(unsafe.Add(a, uint32(ld+OW)))
	if aw == 0 {
		fU = 0
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = fU
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = fU
		goto M
	}
	if !(18444492273895866367 < uint64(aw)) {
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = aw
		goto M
	}
	if aw&4398046511104 != 0 {
		Fn2482(m, v+32, aw)
		a = m.M
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = int64(uint64(aw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aw))
	goto M
h9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 4665051914793123840
	goto b6
h8:
	yo = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = yp
	Fn1283(m, v+32, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = 195
	VM = *(*float64)(unsafe.Add(a, uint32(v)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VM))
	goto b6
aL:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = yz
	Fn2612(m, b+9280, b+3088, 110736, 1434104)
	a = m.M
	OZ = m.ExcPending
	if OZ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fX
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = yA
	lg = base.I32_wrap_i64(fX)
	if lg != 33 {
		goto ib
	}
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = yC
	O0 = 0
	O1 = m.G0
	w = O1 - 48
	m.G0 = w
	lh = *(*int32)(unsafe.Add(a, _consts[66]))
	VN = *(*float64)(unsafe.Add(a, uint32(b+3072)))
	c1 = lh + base.I32_trunc_sat_f64_u(VN)
	O2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if O2 == O0 {
		goto ic
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if O3 != 0 {
		goto id
	}
ic:
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = fY
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fY
N:
	f0 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = f0
	yD = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = yD
	li = base.I32_wrap_i64(f0)
	if li == 33 {
		goto ie
	}
	if li != 6 {
		goto ig
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 4665034322607079424
b7:
	m.G0 = w + 48
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = yH
	O5 = Fn2593(m, b+3056, 7560, 8)
	a = m.M
	oy = base.F64_convert_i32_s(O5)
ih:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oy
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yI
	f1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = f1
	VP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(VP, float64(0)) != 0 {
		goto ii
	}
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = yK
	Fn2612(m, b+9280, b+3040, 110736, 1434176)
	a = m.M
	O6 = m.ExcPending
	if O6 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = f2
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = yM
	Fn1693(m, b+9280, b+3024, b+3008)
	a = m.M
	O7 = m.ExcPending
	if O7 != 0 {
		goto a
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yO
ii:
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = yQ
	Fn2612(m, b+9280, b+2992, 110704, 1434248)
	a = m.M
	O8 = m.ExcPending
	if O8 != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f4
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = yR
	lj = base.I32_wrap_i64(f4)
	if lj != 33 {
		goto ij
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = yT
	O9 = 0
	Pa = m.G0
	x = Pa - 48
	m.G0 = x
	lk = *(*int32)(unsafe.Add(a, _consts[66]))
	VQ = *(*float64)(unsafe.Add(a, uint32(b+2976)))
	c2 = lk + base.I32_trunc_sat_f64_u(VQ)
	Pb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if Pb == O9 {
		goto ik
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if Pc != 0 {
		goto il
	}
ik:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = f5
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = f5
O:
	f7 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = f7
	yU = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = yU
	ll = base.I32_wrap_i64(f7)
	if ll == 33 {
		goto im
	}
	if ll != 6 {
		goto in
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 4665034322607079424
b8:
	m.G0 = x + 48
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = yY
	Pe = Fn2593(m, b+2960, 7560, 8)
	a = m.M
	oA = base.F64_convert_i32_s(Pe)
io:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oA
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = yZ
	f8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f8
	VS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if base.F64_eq(VS, float64(0)) != 0 {
		goto ip
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = y1
	Fn2612(m, b+9280, b+2944, 110704, 1434320)
	a = m.M
	Pf = m.ExcPending
	if Pf != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f9
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = y3
	Fn1693(m, b+9280, b+2928, b+2912)
	a = m.M
	Pg = m.ExcPending
	if Pg != 0 {
		goto a
	}
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = y5
ip:
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y7
	goto b3
hO:
	if ca == 0 {
		goto aL
	}
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = yx
	OY = Fn2487(m, b+3104)
	a = m.M
	if OY != 0 {
		goto b3
	}
	goto aL
ib:
	if lg == 6 {
		goto iq
	}
	ox = float64(0)
ir:
	oy = ox
	goto ih
id:
	O4 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ax = *(*int64)(unsafe.Add(a, uint32(lh+O4)))
	if ax == 0 {
		fZ = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = fZ
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = fZ
		goto N
	}
	if !(18444492273895866367 < uint64(ax)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = ax
		goto N
	}
	if ax&4398046511104 != 0 {
		Fn2482(m, w+32, ax)
		a = m.M
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(ax)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ax))
	goto N
ig:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 4665051914793123840
	goto b7
ie:
	yE = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = yF
	Fn1283(m, w+32, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 195
	VO = *(*float64)(unsafe.Add(a, uint32(w)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VO))
	goto b7
iq:
	ox = float64(1)
	goto ir
ij:
	if lj == 6 {
		goto is
	}
	oz = float64(0)
it:
	oA = oz
	goto io
il:
	Pd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ay = *(*int64)(unsafe.Add(a, uint32(lk+Pd)))
	if ay == 0 {
		f6 = 0
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = f6
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = f6
		goto O
	}
	if !(18444492273895866367 < uint64(ay)) {
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = ay
		goto O
	}
	if ay&4398046511104 != 0 {
		Fn2482(m, x+32, ay)
		a = m.M
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = int64(uint64(ay)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ay))
	goto O
in:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 4665051914793123840
	goto b8
im:
	yV = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = yW
	Fn1283(m, x+32, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = 195
	VR = *(*float64)(unsafe.Add(a, uint32(x)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VR))
	goto b8
is:
	oz = float64(1)
	goto it
hP:
	if lm == 6 {
		goto iu
	}
	oB = float64(0)
iv:
	oC = oB
	goto hU
hR:
	Pm = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	az = *(*int64)(unsafe.Add(a, uint32(ln+Pm)))
	if az == 0 {
		gd = 0
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = gd
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = gd
		goto K
	}
	if !(18444492273895866367 < uint64(az)) {
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = az
		goto K
	}
	if az&4398046511104 != 0 {
		Fn2482(m, y+32, az)
		a = m.M
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = int64(uint64(az)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(az))
	goto K
hT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = 4665051914793123840
	goto b4
hS:
	ze = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = zf
	Fn1283(m, y+32, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = 195
	VU = *(*float64)(unsafe.Add(a, uint32(y)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VU))
	goto b4
iu:
	oB = float64(1)
	goto iv
hW:
	if 9218868437227405311 < base.I64_reinterpret_f64(aX)&9223372036854775807 {
		lq = 0
		goto iw
	}
	oD = float64(4.294967296e+09)
	dy = base.F64_copysign(base.F64_sub(aX, base.F64_mul(base.F64_trunc(base.F64_mul(aX, float64(2.3283064365386963e-10))), oD)), aX)
	if base.F64_lt(dy, float64(0)) != 0 {
		goto ix
	}
	oE = dy
iy:
	lq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oE))
iw:
	lr = lq
	goto hX
ix:
	oE = base.F64_add(dy, oD)
	goto iy
gN:
	oF = base.F64_convert_i32_u(base.B2i32(2 < uint32(c4&-5)) & base.B2i32(c4&-129 != 67))
	goto gS
gP:
	PF = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(lt+PF)))
	if aA == 0 {
		gv = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = gv
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = gv
		goto E
	}
	if !(18444492273895866367 < uint64(aA)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = aA
		goto E
	}
	if aA&4398046511104 != 0 {
		Fn2482(m, z+32, aA)
		a = m.M
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(aA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aA))
	goto E
gR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 4665051914793123840
	goto bO
gQ:
	zR = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = zS
	Fn1283(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = 195
	VY = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(VY))
	goto bO
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = be
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2992)))
	V1 = *(*float64)(unsafe.Add(a, uint32(W)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gy
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = bm
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = z1
	Fn1682(m, b+9280, b+7312, b+7296, b+7280)
	a = m.M
	PI = m.ExcPending
	if PI != 0 {
		goto a
	}
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z3
	goto aB
gU:
	if cd == 0 {
		goto aB
	}
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = zY
	PH = Fn2487(m, b+7328)
	a = m.M
	if PH == 0 {
		goto aB
	}
	goto bP
gV:
	if bx == 6 {
		goto iz
	}
	oI = float64(0)
iA:
	bO = oI
	goto g0
gX:
	PO = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(lv+PO)))
	if aB == 0 {
		gB = 0
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = gB
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = gB
		goto F
	}
	if !(18444492273895866367 < uint64(aB)) {
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = aB
		goto F
	}
	if aB&4398046511104 != 0 {
		Fn2482(m, A+32, aB)
		a = m.M
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	goto F
gZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 4665051914793123840
	goto bQ
gY:
	z9 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = Aa
	Fn1283(m, A+32, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = 195
	V3 = *(*float64)(unsafe.Add(a, uint32(A)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V3))
	goto bQ
iz:
	oI = float64(1)
	goto iA
g2:
	if lx == 6 {
		goto iB
	}
	oK = float64(0)
iC:
	oL = oK
	goto g7
g4:
	PV = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(ly+PV)))
	if aC == 0 {
		gG = 0
		*(*int64)(unsafe.Add(a, uint32(B)+40)) = gG
		*(*int64)(unsafe.Add(a, uint32(B)+32)) = gG
		goto G
	}
	if !(18444492273895866367 < uint64(aC)) {
		*(*int64)(unsafe.Add(a, uint32(B)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(B)+32)) = aC
		goto G
	}
	if aC&4398046511104 != 0 {
		Fn2482(m, B+32, aC)
		a = m.M
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto G
g6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = 4665051914793123840
	goto bR
g5:
	Ak = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = Al
	Fn1283(m, B+32, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = 195
	V5 = *(*float64)(unsafe.Add(a, uint32(B)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V5))
	goto bR
iB:
	oK = float64(1)
	goto iC
aC:
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = As
	Fn2612(m, b+9280, b+7152, 110872, 1436264)
	a = m.M
	PY = m.ExcPending
	if PY != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gK
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = At
	lA = base.I32_wrap_i64(gK)
	if lA != 33 {
		goto iD
	}
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Av
	PZ = 0
	P0 = m.G0
	C = P0 - 48
	m.G0 = C
	lB = *(*int32)(unsafe.Add(a, _consts[66]))
	V6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	c8 = lB + base.I32_trunc_sat_f64_u(V6)
	P1 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if P1 == PZ {
		goto iE
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if P2 != 0 {
		goto iF
	}
iE:
	gL = 0
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = gL
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = gL
P:
	gN = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = gN
	Aw = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = Aw
	lC = base.I32_wrap_i64(gN)
	if lC == 33 {
		goto iG
	}
	if lC != 6 {
		goto iH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = 4665034322607079424
b9:
	m.G0 = C + 48
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = AA
	P4 = Fn2593(m, b+7120, 7560, 8)
	a = m.M
	lD = base.B2i32(P4 == 0)
iI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(lD)
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = AB
	gO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = gO
	V8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_eq(V8, float64(0)) != 0 {
		goto iJ
	}
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = AD
	Fn2612(m, b+9280, b+7104, 110912, 1436336)
	a = m.M
	P5 = m.ExcPending
	if P5 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gP
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = AE
	lE = base.I32_wrap_i64(gP)
	if lE != 33 {
		goto iK
	}
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = AG
	P6 = 0
	P7 = m.G0
	D = P7 - 48
	m.G0 = D
	lF = *(*int32)(unsafe.Add(a, _consts[66]))
	V9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[399])))
	c9 = lF + base.I32_trunc_sat_f64_u(V9)
	P8 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if P8 == P6 {
		goto iL
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if P9 != 0 {
		goto iM
	}
iL:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = gQ
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = gQ
Q:
	gS = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = gS
	AH = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = AH
	lG = base.I32_wrap_i64(gS)
	if lG == 33 {
		goto iN
	}
	if lG != 6 {
		goto iO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = 4665034322607079424
ca:
	m.G0 = D + 48
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = AL
	Qb = Fn2593(m, b+7072, 7560, 8)
	a = m.M
	lH = base.B2i32(Qb == 0)
iP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(lH)
	gT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = gT
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = AM
iJ:
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AO
	goto bS
g8:
	if bn == 0 {
		goto aC
	}
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Aq
	PX = Fn2487(m, b+7168)
	a = m.M
	if PX != 0 {
		goto bS
	}
	goto aC
iD:
	lD = base.B2i32(lA != 6)
	goto iI
iF:
	P3 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(lB+P3)))
	if aD == 0 {
		gM = 0
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = gM
		*(*int64)(unsafe.Add(a, uint32(C)+32)) = gM
		goto P
	}
	if !(18444492273895866367 < uint64(aD)) {
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(C)+32)) = aD
		goto P
	}
	if aD&4398046511104 != 0 {
		Fn2482(m, C+32, aD)
		a = m.M
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto P
iH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = 4665051914793123840
	goto b9
iG:
	Ax = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = Ay
	Fn1283(m, C+32, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = 195
	V7 = *(*float64)(unsafe.Add(a, uint32(C)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V7))
	goto b9
iK:
	lH = base.B2i32(lE != 6)
	goto iP
iM:
	Qa = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(lF+Qa)))
	if aE == 0 {
		gR = 0
		*(*int64)(unsafe.Add(a, uint32(D)+40)) = gR
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = gR
		goto Q
	}
	if !(18444492273895866367 < uint64(aE)) {
		*(*int64)(unsafe.Add(a, uint32(D)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(D)+32)) = aE
		goto Q
	}
	if aE&4398046511104 != 0 {
		Fn2482(m, D+32, aE)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = int64(uint64(aE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aE))
	goto Q
iO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = 4665051914793123840
	goto ca
iN:
	AI = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = AJ
	Fn1283(m, D+32, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = 195
	Wa = *(*float64)(unsafe.Add(a, uint32(D)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wa))
	goto ca
aD:
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gV != 1 {
		goto iQ
	}
	by = base.B2i32(gU != 1) | base.F64_ne(oQ, oR)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	dz = base.F64_convert_i32_u(by)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dz
	oS = float64(0)
	if base.F64_gt(dz, oS)|base.F64_lt(dz, oS) != 0 {
		goto iR
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if gX != 1 {
		goto iS
	}
	bz = base.B2i32(gW != 1) | base.F64_ne(oT, oU)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(bz)
iR:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cg
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = A0
	if 1 < uint64(cg+-1) {
		goto iT
	}
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oW = float64(0)
	if base.F64_gt(oV, oW)|base.F64_lt(oV, oW) == 1 {
		goto cb
	}
	goto g
g9:
	if cf == 0 {
		goto aD
	}
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = AR
	Qc = Fn2487(m, b+7056)
	a = m.M
	if Qc != 0 {
		goto g
	}
	goto aD
iQ:
	lI = base.I32_wrap_i64(gU)
	lJ = base.I32_wrap_i64(gV)
	if lJ&-129 != 67 {
		goto iU
	}
	if lI&-129 == 67 {
		AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = AS
		AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = AT
		AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = AU
		AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = AV
		Qd = Fn2594(m, b+7040, b+7024)
		a = m.M
		by = base.B2i32(Qd == 0)
		goto aM
	}
iU:
	if lJ != lI {
		by = 1
		goto aM
	}
	by = base.B2i32(base.I32_trunc_sat_f64_u(oQ) != base.I32_trunc_sat_f64_u(oR))
	goto aM
iS:
	lK = base.I32_wrap_i64(gW)
	lL = base.I32_wrap_i64(gX)
	if lL&-129 != 67 {
		goto iV
	}
	if lK&-129 == 67 {
		AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = AW
		AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = AX
		AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = AY
		AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = AZ
		Qe = Fn2594(m, b+7008, b+6992)
		a = m.M
		bz = base.B2i32(Qe == 0)
		goto aN
	}
iV:
	if lL != lK {
		bz = 1
		goto aN
	}
	bz = base.B2i32(base.I32_trunc_sat_f64_u(oT) != base.I32_trunc_sat_f64_u(oU))
	goto aN
cb:
	A3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	A8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = Ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = A8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = A7
	Fn120(m, b+9280, l1, b+6960, b+6944, b+6928, b+6912)
	a = m.M
	Qg = m.ExcPending
	if Qg != 0 {
		goto a
	}
	goto g
iT:
	if cg == 0 {
		goto g
	}
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = A2
	Qf = Fn2487(m, b+6976)
	a = m.M
	if Qf == 0 {
		goto g
	}
	goto cb
bT:
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = g0
	oY = *(*float64)(unsafe.Add(a, uint32(W)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = oY
	if g0 != 7 {
		goto bl
	}
	if base.I32_trunc_sat_f64_u(oY) != 0 {
		goto bl
	}
	goto aE
ha:
	if da&255 == 0 {
		goto aE
	}
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = Bs
	Qm = Fn2487(m, b+6784)
	a = m.M
	if Qm == 0 {
		goto aE
	}
	goto bT
aF:
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if g6 != 1 {
		goto iW
	}
	if g5 != 1 {
		goto b
	}
	if base.F64_eq(o1, o2) != 0 {
		goto aO
	}
	goto b
hb:
	lM = base.I32_wrap_i64(g3)
	lN = base.I32_wrap_i64(g4)
	if lN&-129 != 67 {
		goto iX
	}
	if lM&-129 == 67 {
		goto iY
	}
iX:
	if lN != lM {
		goto b
	}
	if base.I32_trunc_sat_f64_u(oZ) == base.I32_trunc_sat_f64_u(o0) {
		goto aF
	}
	goto b
iY:
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = By
	Qo = Fn2594(m, b+6736, b+6720)
	a = m.M
	if Qo == 0 {
		goto b
	}
	goto aF
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	db = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2576)))
	dB = *(*float64)(unsafe.Add(a, uint32(W)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(db) & 255
	if 1 < uint32((db+-1)&255) {
		goto iZ
	}
	o3 = float64(0)
	if base.F64_gt(dB, o3)|base.F64_lt(dB, o3) != 1 {
		goto aP
	}
	goto b
iW:
	lO = base.I32_wrap_i64(g5)
	lP = base.I32_wrap_i64(g6)
	if lP&-129 != 67 {
		goto i0
	}
	if lO&-129 == 67 {
		goto i1
	}
i0:
	if lP != lO {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o1) == base.I32_trunc_sat_f64_u(o2) {
		goto aO
	}
	goto b
i1:
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = BC
	Qp = Fn2594(m, b+6704, b+6688)
	a = m.M
	if Qp == 0 {
		goto b
	}
	goto aO
aP:
	if bW != 7 {
		goto i2
	}
	if bu == 0 {
		goto e
	}
i2:
	BF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = BG
	Fn2612(m, b+9280, b+6656, 87920, 1436624)
	a = m.M
	Qr = m.ExcPending
	if Qr != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g8
	g9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = g9
	ha = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = g7
	Qs = m.G0
	X = Qs - 32
	m.G0 = X
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	if hb != 1 {
		goto i3
	}
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	Wc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	Wd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	bA = base.B2i32(BH == 1) & base.F64_eq(Wc, Wd)
aQ:
	m.G0 = X + 32
	if bA != 0 {
		goto e
	}
	BM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = BN
	Fn2612(m, b+9280, b+6608, 87920, 1436696)
	a = m.M
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = hc
	Fn102(m, b+9280, l1, b+6592)
	a = m.M
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if 1 < uint64(he+-1) {
		goto i4
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	o5 = float64(0)
	if base.F64_gt(o4, o5)|base.F64_lt(o4, o5) == 1 {
		goto b
	}
	goto e
iZ:
	if db&255 == 0 {
		goto aP
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = BE
	Qq = Fn2487(m, b+6672)
	a = m.M
	if Qq != 0 {
		goto b
	}
	goto aP
i3:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
	lR = base.I32_wrap_i64(hb)
	if lR&-129 != 67 {
		goto i5
	}
	if lQ&-129 == 67 {
		BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = BI
		BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = BJ
		BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
		*(*int64)(unsafe.Add(a, uint32(X))) = BK
		BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443])))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = BL
		Qt = Fn2594(m, X+16, X)
		a = m.M
		bA = Qt
		goto aQ
	}
i5:
	if lR != lQ {
		bA = 0
		goto aQ
	}
	We = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	Wf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	bA = base.B2i32(base.I32_trunc_sat_f64_u(We) == base.I32_trunc_sat_f64_u(Wf))
	goto aQ
i4:
	if he == 0 {
		goto e
	}
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = BP
	Qw = Fn2487(m, b+6576)
	a = m.M
	if Qw == 0 {
		goto e
	}
	goto b
hc:
	if bx == 6 {
		goto i6
	}
	o6 = float64(0)
i7:
	o7 = o6
	goto hh
he:
	QB = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aF = *(*int64)(unsafe.Add(a, uint32(lS+QB)))
	if aF == 0 {
		hg = 0
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = hg
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = hg
		goto H
	}
	if !(18444492273895866367 < uint64(aF)) {
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = aF
		goto H
	}
	if aF&4398046511104 != 0 {
		Fn2482(m, E+32, aF)
		a = m.M
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = int64(uint64(aF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aF))
	goto H
hg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 4665051914793123840
	goto bU
hf:
	BT = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = BU
	Fn1283(m, E+32, E)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = 195
	Wh = *(*float64)(unsafe.Add(a, uint32(E)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wh))
	goto bU
i6:
	o6 = float64(1)
	goto i7
aG:
	Ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = Cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = Cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = Cc
	Cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = Cn
	Fn119(m, b+9152, l1, b+5952, b+5936, b+5920, b+5904, b+5888, b+5872, b+5856)
	a = m.M
	QG = m.ExcPending
	if QG != 0 {
		goto a
	}
	goto bV
hj:
	if dd&255 == 0 {
		goto aG
	}
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = B9
	QF = Fn2487(m, b+5968)
	a = m.M
	if QF != 0 {
		goto bV
	}
	goto aG
aH:
	if bW == 7 {
		goto i8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4607182418800017408
i9:
	Cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Cs
	Fn2612(m, b+9280, b+5824, 87920, 1436840)
	a = m.M
	QI = m.ExcPending
	if QI != 0 {
		goto a
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ct
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	Wk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(hj) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Wk) != 0))
ja:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ck
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Cu
	if 1 < uint64(ck+-1) {
		goto jb
	}
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	pe = float64(0)
	if base.F64_gt(pd, pe)|base.F64_lt(pd, pe) == 1 {
		goto cc
	}
aR:
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = CA
	goto bW
hk:
	if cj == 0 {
		goto aH
	}
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Cq
	QH = Fn2487(m, b+5840)
	a = m.M
	if QH != 0 {
		goto bW
	}
	goto aH
i8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	if bu != 0 {
		goto jc
	}
	pc = float64(0)
jd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pc
	if bu == 0 {
		goto ja
	}
	goto i9
jc:
	pc = float64(1)
	goto jd
cc:
	Cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = Cy
	Fn2612(m, b+9280, b+5792, 87920, 1436912)
	a = m.M
	QK = m.ExcPending
	if QK != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = hk
	Fn102(m, b+9104, l1, b+5776)
	a = m.M
	QL = m.ExcPending
	if QL != 0 {
		goto a
	}
	goto aR
jb:
	if ck == 0 {
		goto aR
	}
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = Cw
	QJ = Fn2487(m, b+5808)
	a = m.M
	if QJ == 0 {
		goto aR
	}
	goto cc
bX:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cm
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = CE
	if 1 < uint64(cm+-1) {
		goto je
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	pi = float64(0)
	if base.F64_gt(ph, pi)|base.F64_lt(ph, pi) != 1 {
		goto aS
	}
cd:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cn
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C5
	if 1 < uint64(cn+-1) {
		goto jf
	}
	pj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	pk = float64(0)
	if base.F64_gt(pj, pk)|base.F64_lt(pj, pk) != 1 {
		goto aT
	}
ce:
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = DR
	Fn2612(m, b+9280, b+5328, 99032, 1437416)
	a = m.M
	Rl = m.ExcPending
	if Rl != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hK
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = DS
	mf = base.I32_wrap_i64(hK)
	if mf != 33 {
		goto jg
	}
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = DU
	Rm = 0
	Rn = m.G0
	J = Rn - 48
	m.G0 = J
	mg = *(*int32)(unsafe.Add(a, _consts[66]))
	Ww = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	di = mg + base.I32_trunc_sat_f64_u(Ww)
	Ro = *(*int32)(unsafe.Add(a, uint32(di)))
	if Ro == Rm {
		goto jh
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if Rp != 0 {
		goto ji
	}
jh:
	hL = 0
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = hL
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = hL
R:
	hN = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = hN
	DV = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = DV
	mh = base.I32_wrap_i64(hN)
	if mh == 33 {
		goto jj
	}
	if mh != 6 {
		goto jk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 4665034322607079424
cf:
	m.G0 = J + 48
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = DZ
	Rr = Fn2593(m, b+5296, 7560, 8)
	a = m.M
	pq = base.F64_convert_i32_s(Rr)
jl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pq
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = D0
	hO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hO
	Wy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(Wy, float64(0)) != 0 {
		goto jm
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Rs == 0 {
		goto d9
	}
	hP = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = hP
	hQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = hQ
	D1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = D2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = hQ
	Fn1139(m, b+9280, b+5280, b+5264, -1554927784)
	a = m.M
	Rt = m.ExcPending
	if Rt != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hR
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = D3
	if hR == 1 {
		mi = b + 8784
		goto jn
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = D5
	Fn1001(m, b+8496, b+5248)
	a = m.M
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	mi = b + 8496
jn:
	aY = *(*float64)(unsafe.Add(a, uint32(mi)))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto jo
	}
	mk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
jp:
	hS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = hS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = base.F64_convert_i32_s(mk | 4)
	D6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = D8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = hS
	Fn1531(m, b+9280, b+5232, 32800, b+5216, 1437488, 1)
	a = m.M
	Rv = m.ExcPending
	if Rv != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hT
jm:
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Ea
	Fn2612(m, b+9280, b+5200, 107944, 1437560)
	a = m.M
	Rw = m.ExcPending
	if Rw != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hV
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Eb
	ml = base.I32_wrap_i64(hV)
	if ml != 33 {
		goto jq
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = Ed
	Rx = 0
	Ry = m.G0
	K = Ry - 48
	m.G0 = K
	mm = *(*int32)(unsafe.Add(a, _consts[66]))
	Wz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	dj = mm + base.I32_trunc_sat_f64_u(Wz)
	Rz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if Rz == Rx {
		goto jr
	}
	RA = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if RA != 0 {
		goto js
	}
jr:
	hW = 0
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = hW
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = hW
S:
	hY = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = hY
	Ee = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = Ee
	mn = base.I32_wrap_i64(hY)
	if mn == 33 {
		goto jt
	}
	if mn != 6 {
		goto ju
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 4665034322607079424
cg:
	m.G0 = K + 48
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = Ei
	RC = Fn2593(m, b+5168, 7560, 8)
	a = m.M
	pu = base.F64_convert_i32_s(RC)
jv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pu
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Ej
	hZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hZ
	mo = b + 8992
	WB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.F64_eq(WB, float64(0)) != 0 {
		bF = mo
		goto ai
	}
	RD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if RD == 0 {
		goto d8
	}
	h0 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = h0
	h1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = h1
	Ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = El
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = h1
	Fn1139(m, b+9280, b+5152, b+5136, -1554927784)
	a = m.M
	RE = m.ExcPending
	if RE != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h2
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Em
	if h2 == 1 {
		mp = b + 8784
		goto jw
	}
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = Eo
	Fn1001(m, b+9280, b+5120)
	a = m.M
	RF = m.ExcPending
	if RF != 0 {
		goto a
	}
	mp = b + 9280
jw:
	aZ = *(*float64)(unsafe.Add(a, uint32(mp)))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto jx
	}
	mr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
jy:
	h3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = h3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = base.F64_convert_i32_s(mr | 1024)
	Ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = h3
	Fn1531(m, b+8976, b+5104, 32800, b+5088, 1437632, 1)
	a = m.M
	RG = m.ExcPending
	if RG != 0 {
		goto a
	}
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Et
	bF = mo
	goto ai
hl:
	if cl == 0 {
		goto aj
	}
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = CD
	QM = Fn2487(m, b+5760)
	a = m.M
	if QM == 0 {
		goto aj
	}
	goto bX
aS:
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = CI
	Fn2612(m, b+9280, b+5728, 111032, 1436984)
	a = m.M
	QO = m.ExcPending
	if QO != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = hm
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = CJ
	lU = base.I32_wrap_i64(hm)
	if lU != 33 {
		goto jz
	}
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = CL
	QP = 0
	QQ = m.G0
	F = QQ - 48
	m.G0 = F
	lV = *(*int32)(unsafe.Add(a, _consts[66]))
	Wl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	de = lV + base.I32_trunc_sat_f64_u(Wl)
	QR = *(*int32)(unsafe.Add(a, uint32(de)))
	if QR == QP {
		goto jA
	}
	QS = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if QS != 0 {
		goto jB
	}
jA:
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = hn
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = hn
T:
	hp = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = hp
	CM = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = CM
	lW = base.I32_wrap_i64(hp)
	if lW == 33 {
		goto jC
	}
	if lW != 6 {
		goto jD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = 4665034322607079424
ch:
	m.G0 = F + 48
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = CQ
	QU = Fn2593(m, b+5696, 7560, 8)
	a = m.M
	lX = base.B2i32(QU == 0)
jE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(lX)
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = CR
	hq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hq
	Wn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(Wn, float64(0)) != 0 {
		goto jF
	}
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = CT
	Fn2612(m, b+9280, b+5680, 111064, 1437056)
	a = m.M
	QV = m.ExcPending
	if QV != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hr
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = CU
	lY = base.I32_wrap_i64(hr)
	if lY != 33 {
		goto jG
	}
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = CW
	QW = 0
	QX = m.G0
	G = QX - 48
	m.G0 = G
	lZ = *(*int32)(unsafe.Add(a, _consts[66]))
	Wo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	df = lZ + base.I32_trunc_sat_f64_u(Wo)
	QY = *(*int32)(unsafe.Add(a, uint32(df)))
	if QY == QW {
		goto jH
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if QZ != 0 {
		goto jI
	}
jH:
	hs = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = hs
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = hs
U:
	hu = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = hu
	CX = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = CX
	l7 = base.I32_wrap_i64(hu)
	if l7 == 33 {
		goto jJ
	}
	if l7 != 6 {
		goto jK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 4665034322607079424
ci:
	m.G0 = G + 48
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = C1
	Q1 = Fn2593(m, b+5648, 7560, 8)
	a = m.M
	l8 = base.B2i32(Q1 == 0)
jL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(l8)
	hv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hv
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = C2
jF:
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = C4
	goto cd
je:
	if cm == 0 {
		goto aS
	}
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = CG
	QN = Fn2487(m, b+5744)
	a = m.M
	if QN != 0 {
		goto cd
	}
	goto aS
jz:
	lX = base.B2i32(lU != 6)
	goto jE
jB:
	QT = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(lV+QT)))
	if aG == 0 {
		ho = 0
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = ho
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = ho
		goto T
	}
	if !(18444492273895866367 < uint64(aG)) {
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = aG
		goto T
	}
	if aG&4398046511104 != 0 {
		Fn2482(m, F+32, aG)
		a = m.M
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = int64(uint64(aG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(F)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aG))
	goto T
jD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = 4665051914793123840
	goto ch
jC:
	CN = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = CO
	Fn1283(m, F+32, F)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = 195
	Wm = *(*float64)(unsafe.Add(a, uint32(F)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wm))
	goto ch
jG:
	l8 = base.B2i32(lY != 6)
	goto jL
jI:
	Q0 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(lZ+Q0)))
	if aH == 0 {
		ht = 0
		*(*int64)(unsafe.Add(a, uint32(G)+40)) = ht
		*(*int64)(unsafe.Add(a, uint32(G)+32)) = ht
		goto U
	}
	if !(18444492273895866367 < uint64(aH)) {
		*(*int64)(unsafe.Add(a, uint32(G)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(G)+32)) = aH
		goto U
	}
	if aH&4398046511104 != 0 {
		Fn2482(m, G+32, aH)
		a = m.M
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto U
jK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = 4665051914793123840
	goto ci
jJ:
	CY = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = CZ
	Fn1283(m, G+32, G)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = 195
	Wp = *(*float64)(unsafe.Add(a, uint32(G)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wp))
	goto ci
aT:
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = C9
	Fn2612(m, b+9280, b+5616, 111064, 1437128)
	a = m.M
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hw
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Da
	l9 = base.I32_wrap_i64(hw)
	if l9 != 33 {
		goto jM
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = Dc
	Q4 = 0
	Q5 = m.G0
	H = Q5 - 48
	m.G0 = H
	ma = *(*int32)(unsafe.Add(a, _consts[66]))
	Wq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	dg = ma + base.I32_trunc_sat_f64_u(Wq)
	Q6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if Q6 == Q4 {
		goto jN
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if Q7 != 0 {
		goto jO
	}
jN:
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = hx
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = hx
V:
	hz = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = hz
	Dd = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = Dd
	mb = base.I32_wrap_i64(hz)
	if mb == 33 {
		goto jP
	}
	if mb != 6 {
		goto jQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = 4665034322607079424
cj:
	m.G0 = H + 48
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Dh
	Q9 = Fn2593(m, b+5584, 7560, 8)
	a = m.M
	pm = base.F64_convert_i32_s(Q9)
jR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pm
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Di
	hA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hA
	Ws = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(Ws, float64(0)) != 0 {
		goto jS
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = hB
	Fn2612(m, b+9280, b+5568, 111064, 1437200)
	a = m.M
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = co
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = Dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = co
	Dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Dq
	Fn2439(m, b+9280, b+5552, b+5536, b+5520, b+5504, b+5488)
	a = m.M
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ds
jS:
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Du
	Fn2612(m, b+9280, b+5472, 111032, 1437272)
	a = m.M
	Rc = m.ExcPending
	if Rc != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = hD
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Dv
	mc = base.I32_wrap_i64(hD)
	if mc != 33 {
		goto jT
	}
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Dx
	Rd = 0
	Re = m.G0
	I = Re - 48
	m.G0 = I
	md = *(*int32)(unsafe.Add(a, _consts[66]))
	Wt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	dh = md + base.I32_trunc_sat_f64_u(Wt)
	Rf = *(*int32)(unsafe.Add(a, uint32(dh)))
	if Rf == Rd {
		goto jU
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if Rg != 0 {
		goto jV
	}
jU:
	hE = 0
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = hE
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = hE
W:
	hG = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hG
	Dy = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = Dy
	me = base.I32_wrap_i64(hG)
	if me == 33 {
		goto jW
	}
	if me != 6 {
		goto jX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 4665034322607079424
ck:
	m.G0 = I + 48
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = DC
	Ri = Fn2593(m, b+5440, 7560, 8)
	a = m.M
	po = base.F64_convert_i32_s(Ri)
jY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = po
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = DD
	hH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hH
	Wv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.F64_eq(Wv, float64(0)) != 0 {
		goto jZ
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = hI
	Fn2612(m, b+9280, b+5424, 111032, 1437344)
	a = m.M
	Rj = m.ExcPending
	if Rj != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cq
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = DF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = cq
	DG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = DL
	Fn2439(m, b+9280, b+5408, b+5392, b+5376, b+5360, b+5344)
	a = m.M
	Rk = m.ExcPending
	if Rk != 0 {
		goto a
	}
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = DN
jZ:
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = DP
	goto ce
jf:
	if cn == 0 {
		goto aT
	}
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = C7
	Q2 = Fn2487(m, b+5632)
	a = m.M
	if Q2 != 0 {
		goto ce
	}
	goto aT
jM:
	if l9 == 6 {
		goto j0
	}
	pl = float64(0)
j1:
	pm = pl
	goto jR
jO:
	Q8 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(ma+Q8)))
	if aI == 0 {
		hy = 0
		*(*int64)(unsafe.Add(a, uint32(H)+40)) = hy
		*(*int64)(unsafe.Add(a, uint32(H)+32)) = hy
		goto V
	}
	if !(18444492273895866367 < uint64(aI)) {
		*(*int64)(unsafe.Add(a, uint32(H)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(H)+32)) = aI
		goto V
	}
	if aI&4398046511104 != 0 {
		Fn2482(m, H+32, aI)
		a = m.M
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto V
jQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = 4665051914793123840
	goto cj
jP:
	De = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = De
	Df = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = Df
	Fn1283(m, H+32, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = 195
	Wr = *(*float64)(unsafe.Add(a, uint32(H)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wr))
	goto cj
j0:
	pl = float64(1)
	goto j1
jT:
	if mc == 6 {
		goto j2
	}
	pn = float64(0)
j3:
	po = pn
	goto jY
jV:
	Rh = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(md+Rh)))
	if aJ == 0 {
		hF = 0
		*(*int64)(unsafe.Add(a, uint32(I)+40)) = hF
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = hF
		goto W
	}
	if !(18444492273895866367 < uint64(aJ)) {
		*(*int64)(unsafe.Add(a, uint32(I)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = aJ
		goto W
	}
	if aJ&4398046511104 != 0 {
		Fn2482(m, I+32, aJ)
		a = m.M
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto W
jX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = 4665051914793123840
	goto ck
jW:
	Dz = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I))) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = DA
	Fn1283(m, I+32, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = 195
	Wu = *(*float64)(unsafe.Add(a, uint32(I)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wu))
	goto ck
j2:
	pn = float64(1)
	goto j3
jg:
	if mf == 6 {
		goto j4
	}
	pp = float64(0)
j5:
	pq = pp
	goto jl
ji:
	Rq = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(mg+Rq)))
	if aK == 0 {
		hM = 0
		*(*int64)(unsafe.Add(a, uint32(J)+40)) = hM
		*(*int64)(unsafe.Add(a, uint32(J)+32)) = hM
		goto R
	}
	if !(18444492273895866367 < uint64(aK)) {
		*(*int64)(unsafe.Add(a, uint32(J)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(J)+32)) = aK
		goto R
	}
	if aK&4398046511104 != 0 {
		Fn2482(m, J+32, aK)
		a = m.M
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto R
jk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 4665051914793123840
	goto cf
jj:
	DW = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = DX
	Fn1283(m, J+32, J)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = 195
	Wx = *(*float64)(unsafe.Add(a, uint32(J)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Wx))
	goto cf
j4:
	pp = float64(1)
	goto j5
jo:
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		mj = 0
		goto j6
	}
	pr = float64(4.294967296e+09)
	dC = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), pr)), aY)
	if base.F64_lt(dC, float64(0)) != 0 {
		goto j7
	}
	ps = dC
j8:
	mj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ps))
j6:
	mk = mj
	goto jp
j7:
	ps = base.F64_add(dC, pr)
	goto j8
jq:
	if ml == 6 {
		goto j9
	}
	pt = float64(0)
ka:
	pu = pt
	goto jv
js:
	RB = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(mm+RB)))
	if aL == 0 {
		hX = 0
		*(*int64)(unsafe.Add(a, uint32(K)+40)) = hX
		*(*int64)(unsafe.Add(a, uint32(K)+32)) = hX
		goto S
	}
	if !(18444492273895866367 < uint64(aL)) {
		*(*int64)(unsafe.Add(a, uint32(K)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(K)+32)) = aL
		goto S
	}
	if aL&4398046511104 != 0 {
		Fn2482(m, K+32, aL)
		a = m.M
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(K)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto S
ju:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 4665051914793123840
	goto cg
jt:
	Ef = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = Eg
	Fn1283(m, K+32, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 195
	WA = *(*float64)(unsafe.Add(a, uint32(K)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WA))
	goto cg
j9:
	pt = float64(1)
	goto ka
jx:
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		mq = 0
		goto kb
	}
	pv = float64(4.294967296e+09)
	dD = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), pv)), aZ)
	if base.F64_lt(dD, float64(0)) != 0 {
		goto kc
	}
	pw = dD
kd:
	mq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pw))
kb:
	mr = mq
	goto jy
kc:
	pw = base.F64_add(dD, pv)
	goto kd
dO:
	mv = base.B2i32(ms != 6)
	goto dT
dQ:
	R8 = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(mt+R8)))
	if aM == 0 {
		h6 = 0
		*(*int64)(unsafe.Add(a, uint32(L)+40)) = h6
		*(*int64)(unsafe.Add(a, uint32(L)+32)) = h6
		goto o
	}
	if !(18444492273895866367 < uint64(aM)) {
		*(*int64)(unsafe.Add(a, uint32(L)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(L)+32)) = aM
		goto o
	}
	if aM&4398046511104 != 0 {
		Fn2482(m, L+32, aM)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(L)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto o
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 4665051914793123840
	goto bd
dR:
	EG = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(L))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = EH
	Fn1283(m, L+32, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 195
	WD = *(*float64)(unsafe.Add(a, uint32(L)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WD))
	goto bd
dV:
	mw = base.I32_wrap_i64(cs)
	mx = base.I32_wrap_i64(h9)
	if mx&-129 != 67 {
		goto ke
	}
	if mw&-129 == 67 {
		EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = EQ
		ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = ER
		ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = ES
		ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = ET
		Sb = Fn2594(m, b+5008, b+4992)
		a = m.M
		bB = Sb
		goto be
	}
ke:
	if mx != mw {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
		goto bf
	}
	bB = base.B2i32(base.I32_trunc_sat_f64_u(py) == base.I32_trunc_sat_f64_u(pz))
	goto be
dW:
	my = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	mz = base.I32_wrap_i64(ic)
	if mz&-129 != 67 {
		goto kf
	}
	if my&-129 == 67 {
		E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = E1
		E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = E2
		E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
		*(*int64)(unsafe.Add(a, uint32(Y))) = E3
		E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = E4
		Se = Fn2594(m, Y+16, Y)
		a = m.M
		bC = Se
		goto ak
	}
kf:
	if mz != my {
		bC = 0
		goto ak
	}
	WG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	WH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	bC = base.B2i32(base.I32_trunc_sat_f64_u(WG) == base.I32_trunc_sat_f64_u(WH))
	goto ak
al:
	Sg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Sg == 0 {
		goto dN
	}
	id = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = id
	ie = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = ie
	Fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = Fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = ie
	Fn1139(m, b+9280, b+4912, b+4896, -1554927784)
	a = m.M
	Sh = m.ExcPending
	if Sh != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ig
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Fc
	if ig == 1 {
		mA = b + 8784
		goto kg
	}
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = Fe
	Fn1001(m, b+8496, b+4880)
	a = m.M
	Si = m.ExcPending
	if Si != 0 {
		goto a
	}
	mA = b + 8496
kg:
	a0 = *(*float64)(unsafe.Add(a, uint32(mA)))
	if base.F64_lt(base.F64_abs(a0), float64(9.223372036854776e+18)) == 0 {
		goto kh
	}
	mC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ki:
	ih = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = ih
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = base.F64_convert_i32_s(mC | 4)
	Ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = ih
	Fn1531(m, b+9280, b+4864, 32800, b+4848, 1437920, 1)
	a = m.M
	Sj = m.ExcPending
	if Sj != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ii
	goto bg
dX:
	if ct == 0 {
		goto al
	}
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = E9
	Sf = Fn2487(m, b+4928)
	a = m.M
	if Sf != 0 {
		goto bg
	}
	goto al
kh:
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		mB = 0
		goto kj
	}
	pC = float64(4.294967296e+09)
	dF = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), pC)), a0)
	if base.F64_lt(dF, float64(0)) != 0 {
		goto kk
	}
	pD = dF
kl:
	mB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pD))
kj:
	mC = mB
	goto ki
kk:
	pD = base.F64_add(dF, pC)
	goto kl
dY:
	mG = base.B2i32(mD != 6)
	goto d3
d0:
	Sp = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(mE+Sp)))
	if aN == 0 {
		im = 0
		*(*int64)(unsafe.Add(a, uint32(N)+40)) = im
		*(*int64)(unsafe.Add(a, uint32(N)+32)) = im
		goto p
	}
	if !(18444492273895866367 < uint64(aN)) {
		*(*int64)(unsafe.Add(a, uint32(N)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(N)+32)) = aN
		goto p
	}
	if aN&4398046511104 != 0 {
		Fn2482(m, N+32, aN)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(N)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto p
d2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 4665051914793123840
	goto bh
d1:
	Fo = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(N))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = Fp
	Fn1283(m, N+32, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = 195
	WJ = *(*float64)(unsafe.Add(a, uint32(N)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WJ))
	goto bh
d5:
	mH = base.I32_wrap_i64(cu)
	mI = base.I32_wrap_i64(ip)
	if mI&-129 != 67 {
		goto km
	}
	if mH&-129 == 67 {
		Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Fy
		Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Fz
		FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = FA
		FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = FB
		Ss = Fn2594(m, b+4768, b+4752)
		a = m.M
		bD = Ss
		goto bi
	}
km:
	if mI != mH {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 0
		goto bj
	}
	bD = base.B2i32(base.I32_trunc_sat_f64_u(pF) == base.I32_trunc_sat_f64_u(pG))
	goto bi
d6:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	mK = base.I32_wrap_i64(iq)
	if mK&-129 != 67 {
		goto kn
	}
	if mJ&-129 == 67 {
		FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = FL
		FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = FM
		FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
		*(*int64)(unsafe.Add(a, uint32(Z))) = FN
		FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = FO
		Sv = Fn2594(m, Z+16, Z)
		a = m.M
		bE = Sv
		goto am
	}
kn:
	if mK != mJ {
		bE = 0
		goto am
	}
	WM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	WN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	bE = base.B2i32(base.I32_trunc_sat_f64_u(WM) == base.I32_trunc_sat_f64_u(WN))
	goto am
an:
	Sx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Sx == 0 {
		goto dM
	}
	ir = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = ir
	is = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = is
	FU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = FV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = is
	Fn1139(m, b+9280, b+4672, b+4656, -1554927784)
	a = m.M
	Sy = m.ExcPending
	if Sy != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = it
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = FW
	if it == 1 {
		mL = b + 8784
		goto ko
	}
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = FY
	Fn1001(m, b+8496, b+4640)
	a = m.M
	Sz = m.ExcPending
	if Sz != 0 {
		goto a
	}
	mL = b + 8496
ko:
	a1 = *(*float64)(unsafe.Add(a, uint32(mL)))
	if base.F64_lt(base.F64_abs(a1), float64(9.223372036854776e+18)) == 0 {
		goto kp
	}
	mN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
kq:
	iu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = iu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = base.F64_convert_i32_s(mN | 1024)
	FZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = F1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = iu
	Fn1531(m, b+9280, b+4624, 32800, b+4608, 1438208, 1)
	a = m.M
	SA = m.ExcPending
	if SA != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = iv
	goto bk
d7:
	if cv == 0 {
		goto an
	}
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = FT
	Sw = Fn2487(m, b+4688)
	a = m.M
	if Sw != 0 {
		goto bk
	}
	goto an
kp:
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		mM = 0
		goto kr
	}
	pJ = float64(4.294967296e+09)
	dH = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), pJ)), a1)
	if base.F64_lt(dH, float64(0)) != 0 {
		goto ks
	}
	pK = dH
kt:
	mM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pK))
kr:
	mN = mM
	goto kq
ks:
	pK = base.F64_add(dH, pJ)
	goto kt
dl:
	mR = base.B2i32(mO != 6)
	goto dq
dn:
	SX = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(mP+SX)))
	if aO == 0 {
		iB = 0
		*(*int64)(unsafe.Add(a, uint32(O)+40)) = iB
		*(*int64)(unsafe.Add(a, uint32(O)+32)) = iB
		goto m
	}
	if !(18444492273895866367 < uint64(aO)) {
		*(*int64)(unsafe.Add(a, uint32(O)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(O)+32)) = aO
		goto m
	}
	if aO&4398046511104 != 0 {
		Fn2482(m, O+32, aO)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(O)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto m
dp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 4665051914793123840
	goto a9
do:
	GE = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = GF
	Fn1283(m, O+32, O)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 195
	WP = *(*float64)(unsafe.Add(a, uint32(O)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WP))
	goto a9
ds:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	mT = base.I32_wrap_i64(iG)
	if mT&-129 != 67 {
		goto ku
	}
	if mS&-129 == 67 {
		GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = GQ
		GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = GR
		GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
		*(*int64)(unsafe.Add(a, uint32(aa))) = GS
		GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = GT
		S1 = Fn2594(m, aa+16, aa)
		a = m.M
		a9 = S1
		goto ac
	}
ku:
	if mT != mS {
		a9 = 0
		goto ac
	}
	WS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	WT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(WS) == base.I32_trunc_sat_f64_u(WT))
	goto ac
du:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	mV = base.I32_wrap_i64(iJ)
	if mV&-129 != 67 {
		goto kv
	}
	if mU&-129 == 67 {
		G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = G2
		G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = G3
		G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
		*(*int64)(unsafe.Add(a, uint32(ab))) = G4
		G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = G5
		S4 = Fn2594(m, ab+16, ab)
		a = m.M
		bG = S4
		goto ad
	}
kv:
	if mV != mU {
		bG = 0
		goto ad
	}
	WW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	WX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	bG = base.B2i32(base.I32_trunc_sat_f64_u(WW) == base.I32_trunc_sat_f64_u(WX))
	goto ad
kw:
	Fn2501(m, 42, 67560)
	a = m.M
	Tt = m.ExcPending
	if Tt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kx:
	Fn2501(m, 42, 67560)
	a = m.M
	Ts = m.ExcPending
	if Ts != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	S6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S6 == 0 {
		goto kx
	}
	iK = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = iK
	iL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = iL
	Hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = Hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = iL
	Fn1139(m, b+9280, b+6400, b+6384, -1554927784)
	a = m.M
	S7 = m.ExcPending
	if S7 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = iM
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Hd
	if iM == 1 {
		mW = b + 8784
		goto ky
	}
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Hf
	Fn1001(m, b+8496, b+6368)
	a = m.M
	S8 = m.ExcPending
	if S8 != 0 {
		goto a
	}
	mW = b + 8496
ky:
	a2 = *(*float64)(unsafe.Add(a, uint32(mW)))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto kz
	}
	mY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
kA:
	iN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = iN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = base.F64_convert_i32_s(mY | 4)
	Hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Hh
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = iN
	Fn1531(m, b+9280, b+6352, 32800, b+6336, 1438856, 1)
	a = m.M
	S9 = m.ExcPending
	if S9 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iO
	goto ba
dv:
	if cw == 0 {
		goto ae
	}
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Ha
	S5 = Fn2487(m, b+6416)
	a = m.M
	if S5 != 0 {
		goto ba
	}
	goto ae
kz:
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		mX = 0
		goto kB
	}
	pO = float64(4.294967296e+09)
	dJ = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), pO)), a2)
	if base.F64_lt(dJ, float64(0)) != 0 {
		goto kC
	}
	pP = dJ
kD:
	mX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pP))
kB:
	mY = mX
	goto kA
kC:
	pP = base.F64_add(dJ, pO)
	goto kD
dw:
	m2 = base.B2i32(mZ != 6)
	goto dB
dy:
	Tf = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(m0+Tf)))
	if aP == 0 {
		iS = 0
		*(*int64)(unsafe.Add(a, uint32(P)+40)) = iS
		*(*int64)(unsafe.Add(a, uint32(P)+32)) = iS
		goto n
	}
	if !(18444492273895866367 < uint64(aP)) {
		*(*int64)(unsafe.Add(a, uint32(P)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(P)+32)) = aP
		goto n
	}
	if aP&4398046511104 != 0 {
		Fn2482(m, P+32, aP)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(P)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto n
dA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 4665051914793123840
	goto bb
dz:
	Hp = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(P))) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = Hq
	Fn1283(m, P+32, P)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 195
	WZ = *(*float64)(unsafe.Add(a, uint32(P)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(WZ))
	goto bb
dD:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	m4 = base.I32_wrap_i64(iX)
	if m4&-129 != 67 {
		goto kE
	}
	if m3&-129 == 67 {
		HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
		*(*int64)(unsafe.Add(a, uint32(ac)+24)) = HB
		HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = HC
		HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
		*(*int64)(unsafe.Add(a, uint32(ac))) = HD
		HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = HE
		Tj = Fn2594(m, ac+16, ac)
		a = m.M
		ba = Tj
		goto af
	}
kE:
	if m4 != m3 {
		ba = 0
		goto af
	}
	W2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	W3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(W2) == base.I32_trunc_sat_f64_u(W3))
	goto af
dF:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	m6 = base.I32_wrap_i64(i0)
	if m6&-129 != 67 {
		goto kF
	}
	if m5&-129 == 67 {
		HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = HM
		HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = HN
		HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
		*(*int64)(unsafe.Add(a, uint32(ad))) = HO
		HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = HP
		Tm = Fn2594(m, ad+16, ad)
		a = m.M
		bH = Tm
		goto ag
	}
kF:
	if m6 != m5 {
		bH = 0
		goto ag
	}
	W6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	W7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	bH = base.B2i32(base.I32_trunc_sat_f64_u(W6) == base.I32_trunc_sat_f64_u(W7))
	goto ag
ah:
	To = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if To == 0 {
		goto kw
	}
	i1 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = i1
	i2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = i2
	HV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = HW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = i2
	Fn1139(m, b+9280, b+6160, b+6144, -1554927784)
	a = m.M
	Tp = m.ExcPending
	if Tp != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i3
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = HX
	if i3 == 1 {
		m7 = b + 8784
		goto kG
	}
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = HZ
	Fn1001(m, b+8496, b+6128)
	a = m.M
	Tq = m.ExcPending
	if Tq != 0 {
		goto a
	}
	m7 = b + 8496
kG:
	a3 = *(*float64)(unsafe.Add(a, uint32(m7)))
	if base.F64_lt(base.F64_abs(a3), float64(9.223372036854776e+18)) == 0 {
		goto kH
	}
	m9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
kI:
	i4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = i4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = base.F64_convert_i32_s(m9 | 1024)
	H0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = H2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = i4
	Fn1531(m, b+9280, b+6112, 32800, b+6096, 1439144, 1)
	a = m.M
	Tr = m.ExcPending
	if Tr != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = i5
	goto bc
dG:
	if cx == 0 {
		goto ah
	}
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = HU
	Tn = Fn2487(m, b+6176)
	a = m.M
	if Tn != 0 {
		goto bc
	}
	goto ah
kH:
	if 9218868437227405311 < base.I64_reinterpret_f64(a3)&9223372036854775807 {
		m8 = 0
		goto kJ
	}
	pT = float64(4.294967296e+09)
	dL = base.F64_copysign(base.F64_sub(a3, base.F64_mul(base.F64_trunc(base.F64_mul(a3, float64(2.3283064365386963e-10))), pT)), a3)
	if base.F64_lt(dL, float64(0)) != 0 {
		goto kK
	}
	pU = dL
kL:
	m8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pU))
kJ:
	m9 = m8
	goto kI
kK:
	pU = base.F64_add(dL, pT)
	goto kL
db:
	if na == 6 {
		goto kM
	}
	pV = float64(0)
kN:
	pW = pV
	goto dg
dd:
	Tz = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(nb+Tz)))
	if aQ == 0 {
		jb = 0
		*(*int64)(unsafe.Add(a, uint32(Q)+40)) = jb
		*(*int64)(unsafe.Add(a, uint32(Q)+32)) = jb
		goto l
	}
	if !(18444492273895866367 < uint64(aQ)) {
		*(*int64)(unsafe.Add(a, uint32(Q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(Q)+32)) = aQ
		goto l
	}
	if aQ&4398046511104 != 0 {
		Fn2482(m, Q+32, aQ)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto l
df:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 4665051914793123840
	goto a8
de:
	H9 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = Ia
	Fn1283(m, Q+32, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 195
	W9 = *(*float64)(unsafe.Add(a, uint32(Q)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W9))
	goto a8
kM:
	pV = float64(1)
	goto kN
dj:
	if 9218868437227405311 < base.I64_reinterpret_f64(a4)&9223372036854775807 {
		ne = 0
		goto kO
	}
	pX = float64(4.294967296e+09)
	dM = base.F64_copysign(base.F64_sub(a4, base.F64_mul(base.F64_trunc(base.F64_mul(a4, float64(2.3283064365386963e-10))), pX)), a4)
	if base.F64_lt(dM, float64(0)) != 0 {
		goto kP
	}
	pY = dM
kQ:
	ne = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pY))
kO:
	nf = ne
	goto dk
kP:
	pY = base.F64_add(dM, pX)
	goto kQ
cV:
	if ng == 6 {
		goto kR
	}
	pZ = float64(0)
kS:
	p0 = pZ
	goto c0
cX:
	T0 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(nh+T0)))
	if aR == 0 {
		jo = 0
		*(*int64)(unsafe.Add(a, uint32(R)+40)) = jo
		*(*int64)(unsafe.Add(a, uint32(R)+32)) = jo
		goto k
	}
	if !(18444492273895866367 < uint64(aR)) {
		*(*int64)(unsafe.Add(a, uint32(R)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(R)+32)) = aR
		goto k
	}
	if aR&4398046511104 != 0 {
		Fn2482(m, R+32, aR)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(R)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto k
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 4665051914793123840
	goto a7
cY:
	IY = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(R))) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = IZ
	Fn1283(m, R+32, R)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 195
	Xc = *(*float64)(unsafe.Add(a, uint32(R)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Xc))
	goto a7
kR:
	pZ = float64(1)
	goto kS
c3:
	if 9218868437227405311 < base.I64_reinterpret_f64(a5)&9223372036854775807 {
		nk = 0
		goto kT
	}
	p1 = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(a5, base.F64_mul(base.F64_trunc(base.F64_mul(a5, float64(2.3283064365386963e-10))), p1)), a5)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto kU
	}
	p2 = dN
kV:
	nk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p2))
kT:
	nl = nk
	goto c4
kU:
	p2 = base.F64_add(dN, p1)
	goto kV
cG:
	Jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Jm
	Fn2612(m, b+9280, b+688, 32800, 1439576)
	a = m.M
	T9 = m.ExcPending
	if T9 != 0 {
		goto a
	}
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Jo
	goto cH
cJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(a6)&9223372036854775807 {
		nn = 0
		goto kW
	}
	p3 = float64(4.294967296e+09)
	dO = base.F64_copysign(base.F64_sub(a6, base.F64_mul(base.F64_trunc(base.F64_mul(a6, float64(2.3283064365386963e-10))), p3)), a6)
	if base.F64_lt(dO, float64(0)) != 0 {
		goto kX
	}
	p4 = dO
kY:
	nn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p4))
kW:
	no = nn
	goto cK
kX:
	p4 = base.F64_add(dO, p3)
	goto kY
cL:
	if jz == 0 {
		dq = np
		goto a4
	}
	Js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Jt
	Ub = Fn2487(m, b+640)
	a = m.M
	dq = base.B2i32(Ub == 0)
	goto a4
cN:
	JG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = JK
	JL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = JL
	Fn124(m, b+9280, l1, b+32, b+16, b)
	a = m.M
	Uj = m.ExcPending
	if Uj != 0 {
		goto a
	}
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = JM
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = JN
	goto a0
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 0
	goto a1
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	if dr != 6 {
		goto kZ
	}
	p8 = float64(0)
k0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = p8
	if dr == 6 {
		goto Y
	}
	goto a6
cQ:
	Ui = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(nq+Ui)))
	if aS == 0 {
		jE = 0
		*(*int64)(unsafe.Add(a, uint32(S)+40)) = jE
		*(*int64)(unsafe.Add(a, uint32(S)+32)) = jE
		goto j
	}
	if !(18444492273895866367 < uint64(aS)) {
		*(*int64)(unsafe.Add(a, uint32(S)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(S)+32)) = aS
		goto j
	}
	if aS&4398046511104 != 0 {
		Fn2482(m, S+32, aS)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(S)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto j
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 4665051914793123840
	goto a5
cR:
	JC = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(S))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = JD
	Fn1283(m, S+32, S)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 195
	Xf = *(*float64)(unsafe.Add(a, uint32(S)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Xf))
	goto a5
cT:
	p7 = float64(0)
	goto cU
kZ:
	p8 = float64(1)
	goto k0
cD:
	if 9218868437227405311 < base.I64_reinterpret_f64(a7)&9223372036854775807 {
		nu = 0
		goto k1
	}
	p9 = float64(4.294967296e+09)
	dP = base.F64_copysign(base.F64_sub(a7, base.F64_mul(base.F64_trunc(base.F64_mul(a7, float64(2.3283064365386963e-10))), p9)), a7)
	if base.F64_lt(dP, float64(0)) != 0 {
		goto k2
	}
	qa = dP
k3:
	nu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qa))
k1:
	nv = nu
	goto cE
k2:
	qa = base.F64_add(dP, p9)
	goto k3
a2:
	KA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = KH
	Fn121(m, b+9168, l1, b+432, b+416, b+400, b+384)
	a = m.M
	UA = m.ExcPending
	if UA != 0 {
		goto a
	}
	goto a3
	goto a3
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, B, C, D, E, j, F, G, H, I, J, k, K, L, N int64
	var O, P, Q, R, S, T, U, l, c, V, W, X, Y, n int64
	var Z, b, aa, o, p, q, ab, r, ac, s, t, u, ad, ae, af, ag int32
	var ah, ai, aj int32
	var e, v, f, w, ak, al, am, d, x, g, y, z, A float64
	_ = ah
	h = 0
	Z = m.G0
	b = Z - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if i == 1 {
		o = l4
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn1001(m, b+256, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = b + 256
d:
	e = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn2612(m, b+272, b+176, 88008, 1254248)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 1
	r = base.B2i32(i == j) & base.F64_eq(ak, base.F64_convert_i32_u(q&335544064))
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if F != j {
		goto g
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = al
h:
	if r != 0 {
		goto i
	}
	s = 10256
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	if s&u == 0 {
		goto m
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn2612(m, b+256, b+144, 87840, 1254320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = z
	if base.I32_wrap_i64(k) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto b
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn869(m, b+256, l1, b+128, b+112, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn2612(m, b+256, b+64, 87808, 1254392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l3))) = A
	if base.I32_wrap_i64(l) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto c
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 288
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto n
	}
	v = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), v)), e)
	if base.F64_lt(f, float64(0)) != 0 {
		goto o
	}
	w = f
p:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
n:
	q = p
	goto f
o:
	w = base.F64_add(f, v)
	goto p
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn1001(m, b+256, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = am
	goto h
i:
	s = 10262
	goto j
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto q
	}
	x = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	y = g
s:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
q:
	u = t
	goto l
r:
	y = base.F64_add(g, x)
	goto s
m:
	if r == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[656]))
	ah = Fn2579(m, ag+588, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn859(m, b+208, b+48, l1, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, gy, b, co, cp, c, e, f, h, i, g, l, j, d, aN, aO int32
	var gz, cq, gA, cr, by, cs, k, ct, gB, n, gC, gD, gE, gF, gG, gH int32
	var cu, gI, gJ, gK, gL, gM, aP, gN, gO, gP, gQ, be, gR, aQ, ai, gS int32
	var w, cv, cw, gT, bf, aR, aj, gU, x, cx, cy, gV, bg, aS, ak, gW int32
	var y, cz, cA, gX, bh, aT, al, gY, z, cB, cC, gZ, bi, aU, am, g0 int32
	var A, cD, cE, g1, bj, aV, an, g2, B, cF, cG, g3, bk, aW, ao, g4 int32
	var C, cH, cI, g5, bl, aX, ap, g6, D, cJ, cK, g7, bm, g8, aY, aq int32
	var g9, E, cL, cM, ha, aZ, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var bz, cN, cO, cP, hl, hm, hn, cQ, ho, hp, hq, a0, ar, hr, F, cR int32
	var cS, hs, bn, cT, ht, hu, hv, hw, hx, bA, bB, hy, hz, cU, hA, hB int32
	var hC, hD, hE, a1, as, hF, G, cV, cW, hG, a2, hH, hI, hJ, hK, hL int32
	var hM, hN, hO, bC, cX, q, cY, hP, a3, at, hQ, H, cZ, c0, hR, a4 int32
	var hS, hT, hU, hV, hW, a5, au, hX, I, c1, c2, hY, a6, hZ, h0, h1 int32
	var h2, c3, h3, h4, bD, c4, av, h5, h6, h7, c5, c6, h8, h9, c7, bE int32
	var bF, a7, c8, ia, ib, c9, ic, da, id, db, dc, dd, u, s, v, ie int32
	var ig, ih, de, ii, ij, p, df, bG, ik, il, im, dg, in, io, a8, aw int32
	var ip, J, dh, di, iq, bo, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, a9, ax, iF, K, dj, dk, iG, bp, iH, ba, ay, iI int32
	var L, dl, dm, iJ, bq, iK, iL, bb, az, iM, N, dn, do, iN, br, iO int32
	var iP, iQ, iR, iS, iT, iU, dp, bH, dq, aA, iV, iW, iX, iY, iZ, i0 int32
	var bc, aB, i1, O, dr, ds, i2, bs, i3, i4, bd, aC, i5, P, dt, du int32
	var i6, bt, i7, i8, i9, ja, jb, jc, jd, dv, bI, dw, r, je, jf, jg int32
	var jh, ji, dx, bJ, dy, Q, jj, jk, jl, dz, bK, dA, bu, jm, jn, jo int32
	var jp, aD, aE, aF, aG, jq, bL, dB, dC, dD, jr, js, jt, bM, dE, bN int32
	var dF, ju, jv, jw, jx, jy, dG, dH, bO, dI, dJ, jz, bP, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var o, dK, jM, jN, jO, jP, jQ, dL, jR, jS, bQ, jT, jU, jV, jW, jX int64
	var jY, jZ, bR, j0, j1, j2, dM, R, j3, j4, j5, j6, j7, j8, j9, ka int64
	var kb, Z, kc, kd, aa, bS, dN, ke, kf, dO, kg, kh, ki, kj, kk, bT int64
	var dP, kl, km, dQ, kn, ko, kp, kq, kr, bU, dR, ks, kt, dS, ku, kv int64
	var kw, kx, ky, bV, dT, kz, kA, dU, kB, kC, kD, kE, kF, bW, dV, kG int64
	var kH, dW, kI, kJ, kK, kL, kM, bX, dX, kN, kO, dY, kP, kQ, kR, kS int64
	var kT, bY, dZ, kU, kV, d0, kW, kX, kY, kZ, k0, bZ, d1, k1, k2, d2 int64
	var k3, k4, k5, k6, k7, k8, k9, d3, d4, d5, d6, d7, la, lb, lc, ld int64
	var le, lf, lg, lh, li, S, d8, d9, lj, lk, ll, lm, ln, lo, ea, eb int64
	var T, ec, ed, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int64
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int64
	var lS, lT, b0, lU, lV, lW, lX, lY, ee, ef, lZ, l6, eg, eh, b1, ei int64
	var ej, l7, l8, l9, ma, mb, mc, md, me, mf, ek, el, mg, mh, mi, mj int64
	var mk, ml, em, en, eo, ep, mm, mn, mo, mp, eq, mq, er, es, mr, ms int64
	var mt, mu, mv, mw, et, eu, ev, ew, ex, ey, ez, mx, my, mz, mA, mB int64
	var mC, mD, mE, mF, mG, mH, b2, mI, mJ, mK, mL, mM, eA, mN, eB, eC int64
	var mO, mP, mQ, mR, mS, mT, mU, mV, eD, eE, eF, eG, eH, mW, mX, mY int64
	var mZ, m0, m1, m2, eI, eJ, m3, m4, b3, b4, m5, m6, eK, eL, eM, eN int64
	var m7, m8, eO, m9, na, nb, nc, nd, ne, nf, eP, ng, nh, ni, nj, nk int64
	var nl, eQ, nm, nn, no, np, nq, nr, eR, ns, nt, nu, nv, nw, nx, ny int64
	var nz, nA, nB, nC, nD, nE, nF, eS, eT, nG, nH, b5, b6, eU, eV, nI int64
	var nJ, b7, eW, nK, nL, eX, ab, eY, eZ, nM, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, nW, e0, e1, e2, e3, e4, nX, nY, nZ, n0, n1, e5, n2 int64
	var n3, n4, b8, b9, bv, e6, e7, n5, n6, n7, n8, n9, oa, ob, oc, od int64
	var oe, of, og, e8, e9, oh, oi, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH int64
	var oI, oJ, oK, fa, fb, oL, oM, fc, fd, oN, oO, fe, ff, fg, fh, fi int64
	var oP, oQ, oR, oS, oT, fj, oU, oV, fk, fl, oW, oX, fm, oY, oZ, o0 int64
	var o1, o2, ca, o3, o4, o5, o6, o7, fn, fo, o8, o9, fp, pa, pb, pc int64
	var pd, pe, cb, pf, pg, ph, U, pi, pj, pk, pl, pm, pn, fq, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, V, pz, pA, pB, pC, pD, pE int64
	var fr, pF, pG, fs, ft, pH, pI, fu, pJ, pK, pL, pM, pN, cc, pO, pP int64
	var pQ, pR, pS, fv, fw, pT, pU, fx, pV, pW, pX, pY, pZ, cd, p0, p1 int64
	var p2, W, p3, p4, p5, p6, p7, p8, fy, p9, qa, qb, qc, qd, qe, qf int64
	var qg, qh, qi, qj, fz, fA, qk, ql, qm, qn, qo, fB, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, qy, qz, qA, X, qB, qC, qD, qE, qF, qG, qH int64
	var qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int64
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, fC, fD, q7, q8, q9, ra, rb int64
	var rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, fE int64
	var aH, fF, ce, fG, rq, Y, rr, bw, fH, rs, fI, fJ, rt, fK, fL, ru float64
	var rv, ac, aI, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI float64
	var rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY float64
	var rZ, r0, r1, fM, r2, r3, r4, r5, fN, r6, ad, fO, cf, fP, fQ, r7 float64
	var fR, fS, r8, r9, sa, sb, sc, sd, se, sf, fT, fU, fV, sg, ae, fW float64
	var cg, fX, sh, si, sj, sk, fY, sl, sm, sn, so, fZ, sp, sq, sr, af float64
	var f0, ch, f1, ss, st, f2, f3, su, sv, sw, sx, sy, f4, sz, sA, sB float64
	var sC, f5, f6, sD, sE, sF, sG, f7, f8, f9, sH, sI, sJ, sK, ga, gb float64
	var aJ, gc, ci, gd, ge, gf, sL, sM, sN, sO, gg, gh, gi, sP, sQ, sR float64
	var sS, gj, gk, gl, aK, gm, cj, gn, aL, gp, ck, gq, aM, gr, cl, gs float64
	var bx, gt, sT, ag, gu, cm, gv, sU, ah, gw, cn, gx float64
	_, _, _, _, _, _, _, _, _, _, _ = gR, hd, h7, h9, ia, it, iv, iQ, iX, i9, jn
	t = 0
	gy = m.G0
	b = gy - 5648
	m.G0 = b
	co = -1
	cp = t
	c = t
	e = t
	f = t
	h = t
	i = t
	g = t
	l = t
	j = t
	d = t
	aN = t
	aO = t
Z:
	if co == 1 {
		dd = cp
		u = l
		s = aN
		v = aO
		goto J
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = o
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gz = base.B2i32(dK == 1)
	if dK == 1 {
		cr = l4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = aO
	cq = b + 5184
	jM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jN
	Fn1001(m, cq, b+3496)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cr = cq
aa:
	aH = *(*float64)(unsafe.Add(a, uint32(cr)))
	if base.F64_lt(base.F64_abs(aH), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
	k = aO
ac:
	rq = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = gz & base.F64_eq(rq, base.F64_convert_i32_u(cs&335544064))
	Y = base.F64_convert_i32_u(ct)
	if ct != 1 {
		bw = Y
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jP
	Fn2612(m, b+5168, b+3480, 87824, 1250432)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = jQ
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = dL
	rr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	bw = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(dL) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(rr) == 0))
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = bw
	n = b + 5592
	fH = float64(0)
	if base.F64_gt(bw, fH)|base.F64_lt(bw, fH) != 1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jS
	Fn2612(m, b+5568, b+3464, 4488, 1250504)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	rs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = base.F64_convert_i32_u(base.B2i32(gD != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rs) != 0))
ae:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = bQ
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = jT
	if 1 < uint64(bQ+-1) {
		goto af
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	fJ = float64(0)
	if base.F64_gt(fI, fJ)|base.F64_lt(fI, fJ) == 1 {
		goto K
	}
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = bR
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = j0
	if 1 < uint64(bR+-1) {
		goto ag
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) == 1 {
		goto L
	}
	aP = 0
h:
	gN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gN != 9 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j7
	Fn1099(m, b+5104, b+3304)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	ac = ru
	Z = j8
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kd
	Fn2612(m, b+5072, b+3288, 87784, 1254176)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = aa
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = aI
	if aa != 1 {
		goto aj
	}
	if base.F64_eq(aI, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(aI, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(aI, float64(15)) != 0 {
		goto c
	}
	if base.F64_ne(aI, float64(1)) != 0 {
		goto i
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	rh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ro
	Fn868(m, b+4880, l1, b+456, b+440, b+424, b+408)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
b:
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(l0))) = fE
	m.G0 = b + 5648
	return
a:
	jy = int32(m.ExcTag)
	rp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jy == 0 {
		goto al
	}
	m.ExcPending = 1
am:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rg
	Fn868(m, b+3520, l1, b+520, b+504, b+488, b+472)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q2
	Fn868(m, b+3776, l1, b+984, b+968, b+952, b+936)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if Z == 1 {
		ah = ac
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q4
	Fn1001(m, b+3760, b+920)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	sU = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ah = sU
ap:
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
	bN = e
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 1
	dF = dE & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = base.F64_convert_i32_u(dF)
	if dF == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	q5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q6
	Fn2612(m, b+3744, b+904, 87824, 1260584)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fD
	q7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q8
	Fn867(m, b+3728, l1, b+888, b+872)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	oJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oK
	Fn2612(m, b+4208, b+2040, 87856, 1257056)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	oL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oM
	Fn2612(m, b+4192, b+2024, 87824, 1257128)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	oN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oO
	Fn2612(m, b+4176, b+2008, 87936, 1257200)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = ff
	fg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fg
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fe
	a9 = b + 1992
	ax = b + 1976
	iF = m.G0
	K = iF - 32
	m.G0 = K
	fi = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if fi != 1 {
		goto at
	}
	oP = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	sz = *(*float64)(unsafe.Add(a, uint32(a9)))
	sA = *(*float64)(unsafe.Add(a, uint32(ax)))
	bp = base.B2i32(oP == 1) & base.F64_eq(sz, sA)
j:
	m.G0 = K + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = Y
	if bp != 0 {
		goto au
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	if 1 < uint64(fj+-1) {
		goto av
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	f6 = float64(0)
	if base.F64_gt(f5, f6)|base.F64_lt(f5, f6) == 1 {
		goto M
	}
k:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = ca
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = o3
	if 1 < uint64(ca+-1) {
		goto aw
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	f9 = float64(0)
	if base.F64_gt(f8, f9)|base.F64_lt(f8, f9) == 1 {
		goto N
	}
l:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = cb
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = pf
	if 1 < uint64(cb+-1) {
		goto ax
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	gb = float64(0)
	if base.F64_gt(ga, gb)|base.F64_lt(ga, gb) == 1 {
		goto O
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pn
	Fn2612(m, b+4080, b+1240, 90656, 1257344)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = fq
	po = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = po
	if fq != 1 {
		goto ay
	}
	dp = b + 5456
az:
	aJ = *(*float64)(unsafe.Add(a, uint32(dp)))
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	dq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
	aA = g
aB:
	if dq&2 == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = py
	Fn868(m, b+5440, l1, b+1208, b+1192, b+1176, b+1160)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	aD = f
	aE = h
	aF = i
	aG = aA
n:
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = qO
	if Z == 1 {
		ag = ac
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qQ
	Fn1001(m, b+3808, b+1064)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	sT = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	ag = sT
aD:
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	dB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
	dC = c
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 1
	dD = dB & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = base.F64_convert_i32_u(dD)
	if dD == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qU
	Fn866(m, b+3792, l1, b+1048, b+1032)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	oB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = oI
	Fn868(m, b+4224, l1, b+2168, b+2152, b+2136, b+2120)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oA
	Fn868(m, b+4240, l1, b+2264, b+2248, b+2232, b+2216)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ol = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = os
	Fn868(m, b+4256, l1, b+2360, b+2344, b+2328, b+2312)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto b
J:
	if dd != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	nG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nH
	Fn2612(m, b+4448, b+232, 87976, 1256624)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	Fn2612(m, b+4432, b+216, 71056, 1256696)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nJ
	Fn2612(m, b+4416, b+200, 99792, 1256768)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = b7
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = b7
	de = base.I32_wrap_i64(b7)
	if de != 33 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nL
	ii = 0
	ij = m.G0
	p = ij - 48
	m.G0 = p
	df = *(*int32)(unsafe.Add(a, _consts[66]))
	ss = *(*float64)(unsafe.Add(a, uint32(b+184)))
	bG = df + base.I32_trunc_sat_f64_u(ss)
	ik = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ik == ii {
		goto aL
	}
	il = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if il != 0 {
		goto aM
	}
aL:
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eX
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eX
f:
	eZ = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eZ
	nM = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = nM
	dg = base.I32_wrap_i64(eZ)
	if dg == 33 {
		goto aN
	}
	if dg != 6 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 4665034322607079424
P:
	m.G0 = p + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nQ
	in = Fn2593(m, b+168, 7560, 8)
	a = m.M
	f3 = base.F64_convert_i32_s(in)
aP:
	*(*int64)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = f3
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = nS
	su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	if base.F64_eq(su, float64(0)) != 0 {
		goto aQ
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = nU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	nV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nW
	Fn2612(m, b+4384, b+152, 87824, 1256840)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = e1
	e2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = e2
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	a8 = b + 136
	aw = b + 120
	ip = m.G0
	J = ip - 32
	m.G0 = J
	e4 = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if e4 != 1 {
		goto aR
	}
	nX = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	sv = *(*float64)(unsafe.Add(a, uint32(a8)))
	sw = *(*float64)(unsafe.Add(a, uint32(aw)))
	bo = base.B2i32(nX == 1) & base.F64_eq(sv, sw)
o:
	m.G0 = J + 32
	if bo != 0 {
		goto aS
	}
	f4 = float64(98528)
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = f4
	e5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = e5
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n4
	Fn2612(m, b+4352, b+104, 99824, 1256912)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = b8
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = bv
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = e6
	e7 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	Fn2440(m, b+4304, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
aQ:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[663]))
	*(*int32)(unsafe.Add(a, _consts[663])) = iu + -1
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = aO
	if 9218868437227405311 < base.I64_reinterpret_f64(aH)&9223372036854775807 {
		by = 0
		goto aU
	}
	fF = float64(4.294967296e+09)
	ce = base.F64_copysign(base.F64_sub(aH, base.F64_mul(base.F64_trunc(base.F64_mul(aH, float64(2.3283064365386963e-10))), fF)), aH)
	if base.F64_lt(ce, float64(0)) != 0 {
		goto aV
	}
	fG = ce
aW:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fG))
aU:
	cs = by
	k = by
	goto ac
aV:
	fG = base.F64_add(ce, fF)
	goto aW
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jX
	Fn2612(m, b+5552, b+3432, 4488, 1250576)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jZ
	Fn2612(m, b+5536, b+3416, 87824, 1250648)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = 2
	gH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = base.F64_convert_i32_u(base.B2i32(gH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rt) != 0))
	goto g
af:
	if bQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jV
	gE = Fn2487(m, b+3448)
	a = m.M
	if gE == 0 {
		goto g
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	gJ = *(*int32)(unsafe.Add(a, _consts[656]))
	gK = Fn2579(m, gJ+587, l1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = dM
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dM
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = R
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j5
	Fn858(m, b+5120, b+3384, l1, b+3368, b+3352, b+3336)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	aP = 1
	goto h
ag:
	cu = 0
	if bR == 0 {
		aP = cu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = j2
	gI = Fn2487(m, b+3400)
	a = m.M
	if gI == 0 {
		aP = cu
		goto h
	}
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ka
	Fn2612(m, b+5088, b+3320, 32800, 1254104)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	rv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	ac = rv
	Z = kb
	goto ai
aX:
	if Z == 1 {
		af = ac
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nv
	Fn1001(m, b+4496, b+2456)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	sr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	af = sr
aY:
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
	av = l
a0:
	if c4&2048 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nD
	Fn868(m, b+4480, l1, b+2440, b+2424, b+2408, b+2392)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	nE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nF
	Fn2612(m, b+4464, b+2376, 87856, 1256552)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[663]))
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, _consts[663])) = c6
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = eS
	h8 = *(*int32)(unsafe.Add(a, _consts[664]))
	if c5 < h8 {
		da = c6
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	h9 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[663]))
	bE = *(*int32)(unsafe.Add(a, _consts[664]))
	if c7 <= bE {
		c8 = bE
		goto a1
	}
	bF = bE
a2:
	if bF != 0 {
		goto a3
	}
	a7 = 8
a4:
	if a7 < c7 {
		bF = a7
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[664])) = a7
	c8 = a7
a1:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[665]))
	c9 = Fn906(m, ib, c8*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[665])) = c9
	if c9 != 0 {
		goto a5
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lS
	Fn868(m, b+4864, l1, b+3240, b+3224, b+3208, b+3192)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Y
	fQ = float64(0)
	if base.F64_gt(Y, fQ)|base.F64_lt(Y, fQ) != 1 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = base.F64_convert_i32_u(l1)
	hn = *(*int32)(unsafe.Add(a, _consts[66]))
	cQ = hn + l1
	lT = int64(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[214]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = lT
	r7 = *(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[356])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = r7
a7:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = b0
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = lU
	if 1 < uint64(b0+-1) {
		goto a8
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto R
	}
d:
	if Z == 1 {
		ae = ac
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = mT
	Fn1001(m, b+4656, b+2744)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	sg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	ae = sg
a9:
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
	q = j
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 1
	cY = cX & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = base.F64_convert_i32_u(cY)
	if cY == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = mV
	Fn2612(m, b+4640, b+2728, 87824, 1255976)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = eE
	eF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = eF
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eD
	a3 = b + 2712
	at = b + 2696
	hQ = m.G0
	H = hQ - 32
	m.G0 = H
	eH = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if eH != 1 {
		goto bc
	}
	mW = *(*int64)(unsafe.Add(a, uint32(at)+8))
	sh = *(*float64)(unsafe.Add(a, uint32(a3)))
	si = *(*float64)(unsafe.Add(a, uint32(at)))
	a4 = base.B2i32(mW == 1) & base.F64_eq(sh, si)
p:
	m.G0 = H + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 2
	if a4 != 0 {
		goto bd
	}
	fY = float64(1)
be:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = fY
	if a4 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = m2
	Fn2612(m, b+4608, b+2680, 87824, 1256048)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eJ
	Fn2612(m, b+5472, b+2664, 87936, 1256120)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = m4
	Fn2612(m, b+4592, b+2648, 69344, 1256192)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = b3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	m5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = m6
	Fn2612(m, b+4576, b+2632, 87936, 1256264)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eL
	Fn2612(m, b+4560, b+2616, 69344, 1256336)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eN
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = m8
	a5 = b + 2600
	au = b + 2584
	hX = m.G0
	I = hX - 32
	m.G0 = I
	eO = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if eO != 1 {
		goto bg
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	sl = *(*float64)(unsafe.Add(a, uint32(a5)))
	sm = *(*float64)(unsafe.Add(a, uint32(au)))
	a6 = base.B2i32(m9 == 1) & base.F64_eq(sl, sm)
q:
	m.G0 = I + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = 2
	if a6 != 0 {
		goto bh
	}
	fZ = float64(1)
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = fZ
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = nf
	Fn2612(m, b+4544, b+2568, 99432, 1256408)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = eP
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = ng
	if base.I32_wrap_i64(eP) != 1 {
		goto bj
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = ni
bk:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = nl
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = 1
	sp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = base.F64_add(sp, float64(1))
	if base.I32_wrap_i64(eQ) != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	Fn2501(m, 42, 67560)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lG
	Fn868(m, b+4928, l1, b+392, b+376, b+360, b+344)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if Z == 1 {
		ad = ac
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lI
	Fn1001(m, b+4912, b+328)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	ad = r6
bm:
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	cN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
	cO = d
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 1
	cP = cN & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = base.F64_convert_i32_u(cP)
	if cP == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lK
	Fn828(m, b+4896, l1, float64(9), b+312)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto b
i:
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = bS
	dN = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bS
	aQ = b + 3272
	ai = b + 3256
	gS = m.G0
	w = gS - 32
	m.G0 = w
	dO = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if dO != bS {
		goto bp
	}
	kg = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	rw = *(*float64)(unsafe.Add(a, uint32(aQ)))
	rx = *(*float64)(unsafe.Add(a, uint32(ai)))
	bf = base.B2i32(kg == 1) & base.F64_eq(rw, rx)
r:
	m.G0 = w + 32
	if bf != 0 {
		goto a6
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = bT
	dP = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bT
	aR = b + 2488
	aj = b + 2472
	gU = m.G0
	x = gU - 32
	m.G0 = x
	dQ = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if dQ != bT {
		goto bq
	}
	kn = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	rA = *(*float64)(unsafe.Add(a, uint32(aR)))
	rB = *(*float64)(unsafe.Add(a, uint32(aj)))
	bg = base.B2i32(kn == 1) & base.F64_eq(rA, rB)
s:
	m.G0 = x + 32
	if bg != 0 {
		goto aX
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = bU
	dR = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bU
	aS = b + 2296
	ak = b + 2280
	gW = m.G0
	y = gW - 32
	m.G0 = y
	dS = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if dS != bU {
		goto br
	}
	ku = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	rE = *(*float64)(unsafe.Add(a, uint32(aS)))
	rF = *(*float64)(unsafe.Add(a, uint32(ak)))
	bh = base.B2i32(ku == 1) & base.F64_eq(rE, rF)
t:
	m.G0 = y + 32
	if bh != 0 {
		goto aH
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = bV
	dT = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bV
	aT = b + 2200
	al = b + 2184
	gY = m.G0
	z = gY - 32
	m.G0 = z
	dU = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if dU != bV {
		goto bs
	}
	kB = *(*int64)(unsafe.Add(a, uint32(al)+8))
	rI = *(*float64)(unsafe.Add(a, uint32(aT)))
	rJ = *(*float64)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(kB == 1) & base.F64_eq(rI, rJ)
u:
	m.G0 = z + 32
	if bi != 0 {
		goto aG
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = bW
	dV = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bW
	aU = b + 2104
	am = b + 2088
	g0 = m.G0
	A = g0 - 32
	m.G0 = A
	dW = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if dW != bW {
		goto bt
	}
	kI = *(*int64)(unsafe.Add(a, uint32(am)+8))
	rM = *(*float64)(unsafe.Add(a, uint32(aU)))
	rN = *(*float64)(unsafe.Add(a, uint32(am)))
	bj = base.B2i32(kI == 1) & base.F64_eq(rM, rN)
v:
	m.G0 = A + 32
	if bj != 0 {
		goto b
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = bX
	dX = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bX
	aV = b + 2072
	an = b + 2056
	g2 = m.G0
	B = g2 - 32
	m.G0 = B
	dY = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if dY != bX {
		goto bu
	}
	kP = *(*int64)(unsafe.Add(a, uint32(an)+8))
	rQ = *(*float64)(unsafe.Add(a, uint32(aV)))
	rR = *(*float64)(unsafe.Add(a, uint32(an)))
	bk = base.B2i32(kP == 1) & base.F64_eq(rQ, rR)
w:
	m.G0 = B + 32
	if bk != 0 {
		goto as
	}
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = bY
	dZ = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bY
	aW = b + 1016
	ao = b + 1000
	g4 = m.G0
	C = g4 - 32
	m.G0 = C
	d0 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if d0 != bY {
		goto bv
	}
	kW = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	rU = *(*float64)(unsafe.Add(a, uint32(aW)))
	rV = *(*float64)(unsafe.Add(a, uint32(ao)))
	bl = base.B2i32(kW == 1) & base.F64_eq(rU, rV)
x:
	m.G0 = C + 32
	if bl != 0 {
		goto ao
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bZ
	d1 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bZ
	aX = b + 856
	ap = b + 840
	g6 = m.G0
	D = g6 - 32
	m.G0 = D
	d2 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if d2 != bZ {
		goto bw
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	rY = *(*float64)(unsafe.Add(a, uint32(aX)))
	rZ = *(*float64)(unsafe.Add(a, uint32(ap)))
	bm = base.B2i32(k3 == 1) & base.F64_eq(rY, rZ)
y:
	m.G0 = D + 32
	if bm == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Y
	fM = float64(0)
	if base.F64_gt(Y, fM)|base.F64_lt(Y, fM) != 1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k9
	Fn2612(m, b+3712, b+824, 87824, 1260656)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = d4
	d5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d5
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d3
	aY = b + 808
	aq = b + 792
	g9 = m.G0
	E = g9 - 32
	m.G0 = E
	d7 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if d7 != 1 {
		goto bx
	}
	la = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	r2 = *(*float64)(unsafe.Add(a, uint32(aY)))
	r3 = *(*float64)(unsafe.Add(a, uint32(aq)))
	aZ = base.B2i32(la == 1) & base.F64_eq(r2, r3)
z:
	m.G0 = E + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 2
	if aZ != 0 {
		goto by
	}
	fN = float64(1)
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = fN
	if aZ != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lg
	Fn2612(m, b+3680, b+776, 87840, 1260728)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = li
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	hc = *(*int32)(unsafe.Add(a, _consts[656]))
	hd = Fn2579(m, hc+580, l1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = S
	d8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d8
	d9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d9
	Fn851(m, b+3616, b+760, l1, b+744, b+728, b+712, b+696)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lo
	Fn2612(m, b+3600, b+680, 87840, 1260800)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = eb
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = T
	ec = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ec
	ed = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ed
	Fn851(m, b+5552, b+664, l1, b+648, b+632, b+616, b+600)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ly
	Fn868(m, b+3536, l1, b+584, b+568, b+552, b+536)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto b
aj:
	be = base.I32_trunc_sat_f64_u(aI)
	gR = base.B2i32(base.I32_wrap_i64(aa) != 1)
	if base.I32_wrap_i64(aa) != 1 {
		goto bA
	}
	if be == 0 {
		goto c
	}
bA:
	if base.I32_wrap_i64(aa) != 1 {
		goto bB
	}
	if be == 11 {
		goto c
	}
bB:
	if base.I32_wrap_i64(aa) != 1 {
		goto bC
	}
	if be == 15 {
		goto c
	}
bC:
	if base.I32_wrap_i64(aa) != 1 {
		goto i
	}
	if be == 1 {
		goto ak
	}
	goto i
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cw = base.I32_wrap_i64(dO)
	if cw&-129 != 67 {
		goto bD
	}
	if cv&-129 == 67 {
		kh = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = kh
		ki = *(*int64)(unsafe.Add(a, uint32(aQ)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = ki
		kj = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(w))) = kj
		kk = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = kk
		gT = Fn2594(m, w+16, w)
		a = m.M
		bf = gT
		goto r
	}
bD:
	if cw != cv {
		bf = 0
		goto r
	}
	ry = *(*float64)(unsafe.Add(a, uint32(aQ)))
	rz = *(*float64)(unsafe.Add(a, uint32(ai)))
	bf = base.B2i32(base.I32_trunc_sat_f64_u(ry) == base.I32_trunc_sat_f64_u(rz))
	goto r
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cy = base.I32_wrap_i64(dQ)
	if cy&-129 != 67 {
		goto bE
	}
	if cx&-129 == 67 {
		ko = *(*int64)(unsafe.Add(a, uint32(aR)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = ko
		kp = *(*int64)(unsafe.Add(a, uint32(aR)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = kp
		kq = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(x))) = kq
		kr = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = kr
		gV = Fn2594(m, x+16, x)
		a = m.M
		bg = gV
		goto s
	}
bE:
	if cy != cx {
		bg = 0
		goto s
	}
	rC = *(*float64)(unsafe.Add(a, uint32(aR)))
	rD = *(*float64)(unsafe.Add(a, uint32(aj)))
	bg = base.B2i32(base.I32_trunc_sat_f64_u(rC) == base.I32_trunc_sat_f64_u(rD))
	goto s
br:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cA = base.I32_wrap_i64(dS)
	if cA&-129 != 67 {
		goto bF
	}
	if cz&-129 == 67 {
		kv = *(*int64)(unsafe.Add(a, uint32(aS)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(aS)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = kw
		kx = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(y))) = kx
		ky = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = ky
		gX = Fn2594(m, y+16, y)
		a = m.M
		bh = gX
		goto t
	}
bF:
	if cA != cz {
		bh = 0
		goto t
	}
	rG = *(*float64)(unsafe.Add(a, uint32(aS)))
	rH = *(*float64)(unsafe.Add(a, uint32(ak)))
	bh = base.B2i32(base.I32_trunc_sat_f64_u(rG) == base.I32_trunc_sat_f64_u(rH))
	goto t
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cC = base.I32_wrap_i64(dU)
	if cC&-129 != 67 {
		goto bG
	}
	if cB&-129 == 67 {
		kC = *(*int64)(unsafe.Add(a, uint32(aT)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = kC
		kD = *(*int64)(unsafe.Add(a, uint32(aT)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = kD
		kE = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(z))) = kE
		kF = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = kF
		gZ = Fn2594(m, z+16, z)
		a = m.M
		bi = gZ
		goto u
	}
bG:
	if cC != cB {
		bi = 0
		goto u
	}
	rK = *(*float64)(unsafe.Add(a, uint32(aT)))
	rL = *(*float64)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(base.I32_trunc_sat_f64_u(rK) == base.I32_trunc_sat_f64_u(rL))
	goto u
bt:
	cD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cE = base.I32_wrap_i64(dW)
	if cE&-129 != 67 {
		goto bH
	}
	if cD&-129 == 67 {
		kJ = *(*int64)(unsafe.Add(a, uint32(aU)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = kJ
		kK = *(*int64)(unsafe.Add(a, uint32(aU)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = kK
		kL = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(A))) = kL
		kM = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = kM
		g1 = Fn2594(m, A+16, A)
		a = m.M
		bj = g1
		goto v
	}
bH:
	if cE != cD {
		bj = 0
		goto v
	}
	rO = *(*float64)(unsafe.Add(a, uint32(aU)))
	rP = *(*float64)(unsafe.Add(a, uint32(am)))
	bj = base.B2i32(base.I32_trunc_sat_f64_u(rO) == base.I32_trunc_sat_f64_u(rP))
	goto v
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cG = base.I32_wrap_i64(dY)
	if cG&-129 != 67 {
		goto bI
	}
	if cF&-129 == 67 {
		kQ = *(*int64)(unsafe.Add(a, uint32(aV)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = kQ
		kR = *(*int64)(unsafe.Add(a, uint32(aV)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = kR
		kS = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(B))) = kS
		kT = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = kT
		g3 = Fn2594(m, B+16, B)
		a = m.M
		bk = g3
		goto w
	}
bI:
	if cG != cF {
		bk = 0
		goto w
	}
	rS = *(*float64)(unsafe.Add(a, uint32(aV)))
	rT = *(*float64)(unsafe.Add(a, uint32(an)))
	bk = base.B2i32(base.I32_trunc_sat_f64_u(rS) == base.I32_trunc_sat_f64_u(rT))
	goto w
bv:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cI = base.I32_wrap_i64(d0)
	if cI&-129 != 67 {
		goto bJ
	}
	if cH&-129 == 67 {
		kX = *(*int64)(unsafe.Add(a, uint32(aW)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = kX
		kY = *(*int64)(unsafe.Add(a, uint32(aW)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = kY
		kZ = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(C))) = kZ
		k0 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = k0
		g5 = Fn2594(m, C+16, C)
		a = m.M
		bl = g5
		goto x
	}
bJ:
	if cI != cH {
		bl = 0
		goto x
	}
	rW = *(*float64)(unsafe.Add(a, uint32(aW)))
	rX = *(*float64)(unsafe.Add(a, uint32(ao)))
	bl = base.B2i32(base.I32_trunc_sat_f64_u(rW) == base.I32_trunc_sat_f64_u(rX))
	goto x
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cK = base.I32_wrap_i64(d2)
	if cK&-129 != 67 {
		goto bK
	}
	if cJ&-129 == 67 {
		k4 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = k4
		k5 = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = k5
		k6 = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(D))) = k6
		k7 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = k7
		g7 = Fn2594(m, D+16, D)
		a = m.M
		bm = g7
		goto y
	}
bK:
	if cK != cJ {
		bm = 0
		goto y
	}
	r0 = *(*float64)(unsafe.Add(a, uint32(aX)))
	r1 = *(*float64)(unsafe.Add(a, uint32(ap)))
	bm = base.B2i32(base.I32_trunc_sat_f64_u(r0) == base.I32_trunc_sat_f64_u(r1))
	goto y
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cM = base.I32_wrap_i64(d7)
	if cM&-129 != 67 {
		goto bL
	}
	if cL&-129 == 67 {
		lb = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = lb
		lc = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = lc
		ld = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(E))) = ld
		le = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = le
		ha = Fn2594(m, E+16, E)
		a = m.M
		aZ = ha
		goto z
	}
bL:
	if cM != cL {
		aZ = 0
		goto z
	}
	r4 = *(*float64)(unsafe.Add(a, uint32(aY)))
	r5 = *(*float64)(unsafe.Add(a, uint32(aq)))
	aZ = base.B2i32(base.I32_trunc_sat_f64_u(r4) == base.I32_trunc_sat_f64_u(r5))
	goto z
by:
	fN = float64(0)
	goto bz
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		bz = 0
		goto bM
	}
	fO = float64(4.294967296e+09)
	cf = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), fO)), ad)
	if base.F64_lt(cf, float64(0)) != 0 {
		goto bN
	}
	fP = cf
bO:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fP))
bM:
	cN = bz
	cO = bz
	goto bo
bN:
	fP = base.F64_add(cf, fO)
	goto bO
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lY
	Fn2612(m, b+4848, b+3160, 72688, 1254824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = ef
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(l2))) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = l6
	Fn2612(m, b+4832, b+3144, 72672, 1254896)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = eh
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = b1
	ei = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eg
	a0 = b + 3128
	ar = b + 3112
	hr = m.G0
	F = hr - 32
	m.G0 = F
	ej = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if ej != b1 {
		goto bP
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	r8 = *(*float64)(unsafe.Add(a, uint32(a0)))
	r9 = *(*float64)(unsafe.Add(a, uint32(ar)))
	bn = base.B2i32(l7 == 1) & base.F64_eq(r8, r9)
A:
	m.G0 = F + 32
	if bn == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	cT = b + 5456
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = md
	Fn2612(m, cT, b+3096, 88272, 1254968)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bB = cT
bR:
	em = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = en
	Fn2612(m, b+4784, b+3016, 72952, 1255256)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ep
	Fn2612(m, b+5440, b+3000, 99576, 1255328)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mn
	cU = Fn2593(m, b+2984, 99784, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = base.F64_convert_i32_s(cU)
	if cU == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mp
	Fn2612(m, b+4768, b+2968, 72952, 1255400)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = eq
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = mq
	if base.I32_wrap_i64(eq) != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	Fn2501(m, 42, 67560)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto e
a8:
	if b0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lW
	ho = Fn2487(m, b+3176)
	a = m.M
	if ho == 0 {
		goto d
	}
	goto R
bP:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cS = base.I32_wrap_i64(ej)
	if cS&-129 != 67 {
		goto bT
	}
	if cR&-129 == 67 {
		l8 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = l8
		l9 = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = l9
		ma = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(F))) = ma
		mb = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = mb
		hs = Fn2594(m, F+16, F)
		a = m.M
		bn = hs
		goto A
	}
bT:
	if cS != cR {
		bn = 0
		goto A
	}
	sa = *(*float64)(unsafe.Add(a, uint32(a0)))
	sb = *(*float64)(unsafe.Add(a, uint32(ar)))
	bn = base.B2i32(base.I32_trunc_sat_f64_u(sa) == base.I32_trunc_sat_f64_u(sb))
	goto A
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mf
	Fn2612(m, b+4800, b+3080, 94288, 1255040)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = el
	hv = Fn2593(m, b+3064, 97000, 4)
	a = m.M
	if hv != 0 {
		goto bU
	}
	bA = b + 5552
bV:
	mk = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = ml
	bB = b + 5440
	goto bR
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = mh
	Fn2612(m, b+5424, b+3048, 94816, 1255112)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = mj
	Fn2612(m, b+5408, b+3032, 88272, 1255184)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bA = b + 5408
	goto bV
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mw
	Fn2612(m, b+4736, b+2920, 94816, 1255544)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eu
	Fn2612(m, b+4720, b+2904, 97168, 1255616)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = ew
	ex = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ex
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ev
	a1 = b + 2888
	as = b + 2872
	hF = m.G0
	G = hF - 32
	m.G0 = G
	ez = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if ez != 1 {
		goto bW
	}
	mx = *(*int64)(unsafe.Add(a, uint32(as)+8))
	sc = *(*float64)(unsafe.Add(a, uint32(a1)))
	sd = *(*float64)(unsafe.Add(a, uint32(as)))
	a2 = base.B2i32(mx == 1) & base.F64_eq(sc, sd)
B:
	m.G0 = G + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = 2
	if a2 != 0 {
		goto bX
	}
	fT = float64(1)
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = fT
	if a2 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mD
	Fn2612(m, b+5360, b+2856, 72952, 1255688)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = mF
	Fn2612(m, b+5344, b+2840, 99576, 1255760)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mH
	hJ = Fn2593(m, b+2824, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = base.F64_convert_i32_s(hJ)
bZ:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = b2
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = mI
	if 1 < uint64(b2+-1) {
		goto b0
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) == 1 {
		goto U
	}
	goto d
bS:
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = er
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = er
	Fn1531(m, b+5392, b+2952, 99576, b+2936, 1255472, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = mu
	goto T
bW:
	cV = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cW = base.I32_wrap_i64(ez)
	if cW&-129 != 67 {
		goto b1
	}
	if cV&-129 == 67 {
		my = *(*int64)(unsafe.Add(a, uint32(a1)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = my
		mz = *(*int64)(unsafe.Add(a, uint32(a1)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = mz
		mA = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(G))) = mA
		mB = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = mB
		hG = Fn2594(m, G+16, G)
		a = m.M
		a2 = hG
		goto B
	}
b1:
	if cW != cV {
		a2 = 0
		goto B
	}
	se = *(*float64)(unsafe.Add(a, uint32(a1)))
	sf = *(*float64)(unsafe.Add(a, uint32(as)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(se) == base.I32_trunc_sat_f64_u(sf))
	goto B
bX:
	fT = float64(0)
	goto bY
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = mM
	Fn2612(m, b+4688, b+2792, 72952, 1255832)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = eA
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = mN
	if base.I32_wrap_i64(eA) != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	Fn2501(m, 42, 67560)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto e
b0:
	if b2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = mK
	hK = Fn2487(m, b+2808)
	a = m.M
	if hK == 0 {
		goto d
	}
	goto U
b2:
	eB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = eB
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eB
	Fn1531(m, b+5328, b+2776, 99576, b+2760, 1255904, 1)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = mR
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		bC = 0
		goto b3
	}
	fW = float64(4.294967296e+09)
	cg = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), fW)), ae)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto b4
	}
	fX = cg
b5:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fX))
b3:
	cX = bC
	q = bC
	goto bb
b4:
	fX = base.F64_add(cg, fW)
	goto b5
bc:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	c0 = base.I32_wrap_i64(eH)
	if c0&-129 != 67 {
		goto b6
	}
	if cZ&-129 == 67 {
		mX = *(*int64)(unsafe.Add(a, uint32(a3)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(a3)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = mY
		mZ = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(H))) = mZ
		m0 = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = m0
		hR = Fn2594(m, H+16, H)
		a = m.M
		a4 = hR
		goto p
	}
b6:
	if c0 != cZ {
		a4 = 0
		goto p
	}
	sj = *(*float64)(unsafe.Add(a, uint32(a3)))
	sk = *(*float64)(unsafe.Add(a, uint32(at)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(sj) == base.I32_trunc_sat_f64_u(sk))
	goto p
bd:
	fY = float64(0)
	goto be
bg:
	c1 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c2 = base.I32_wrap_i64(eO)
	if c2&-129 != 67 {
		goto b7
	}
	if c1&-129 == 67 {
		na = *(*int64)(unsafe.Add(a, uint32(a5)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = na
		nb = *(*int64)(unsafe.Add(a, uint32(a5)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = nb
		nc = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(I))) = nc
		nd = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = nd
		hY = Fn2594(m, I+16, I)
		a = m.M
		a6 = hY
		goto q
	}
b7:
	if c2 != c1 {
		a6 = 0
		goto q
	}
	sn = *(*float64)(unsafe.Add(a, uint32(a5)))
	so = *(*float64)(unsafe.Add(a, uint32(au)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(sn) == base.I32_trunc_sat_f64_u(so))
	goto q
bh:
	fZ = float64(0)
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nk
	Fn989(m, b+4528, b+2552)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = np
	Fn1531(m, b+4512, b+2536, 99432, b+2520, 1256480, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = nr
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	if eR == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = 2
	sq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	c3 = base.B2i32(eR != 7) | base.B2i32(base.I32_trunc_sat_f64_u(sq) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = base.F64_convert_i32_u(c3)
	if c3 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nt
	Fn850(m, b+5424, l1, b+2504)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		bD = 0
		goto b8
	}
	f0 = float64(4.294967296e+09)
	ch = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), f0)), af)
	if base.F64_lt(ch, float64(0)) != 0 {
		goto b9
	}
	f1 = ch
ca:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f1))
b8:
	c4 = bD
	av = bD
	goto a0
b9:
	f1 = base.F64_add(ch, f0)
	goto ca
Q:
	id = *(*int32)(unsafe.Add(a, _consts[665]))
	db = id + da*164 + -164
	dc = b + 3516
	if dc == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = 0
	u = av
	s = n
	v = k
	goto J
a5:
	ic = *(*int32)(unsafe.Add(a, _consts[663]))
	da = ic
	goto Q
a3:
	a7 = bF << 1
	goto a4
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[663]))
	*(*int32)(unsafe.Add(a, _consts[663])) = iw + -1
	ob = *(*int64)(unsafe.Add(a, _consts[666]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = ob
	oc = *(*int64)(unsafe.Add(a, _consts[667]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	of = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = og
	Fn2612(m, b+4288, b+296, 4488, 1256984)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = v
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e8
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ok
	Fn711(m, b+4272, l1, b+280, b+264, b+248)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto b
aK:
	if de == 6 {
		goto cc
	}
	f2 = float64(0)
cd:
	f3 = f2
	goto aP
aM:
	im = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(df+im)))
	if ab == 0 {
		eY = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = eY
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = eY
		goto f
	}
	if !(18444492273895866367 < uint64(ab)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = ab
		goto f
	}
	if ab&4398046511104 != 0 {
		Fn2482(m, p+32, ab)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto f
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 4665051914793123840
	goto P
aN:
	nN = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = nO
	Fn1283(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 195
	st = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(st))
	goto P
cc:
	f2 = float64(1)
	goto cd
aR:
	dh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	di = base.I32_wrap_i64(e4)
	if di&-129 != 67 {
		goto ce
	}
	if dh&-129 == 67 {
		nY = *(*int64)(unsafe.Add(a, uint32(a8)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = nY
		nZ = *(*int64)(unsafe.Add(a, uint32(a8)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = nZ
		n0 = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(J))) = n0
		n1 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = n1
		iq = Fn2594(m, J+16, J)
		a = m.M
		bo = iq
		goto o
	}
ce:
	if di != dh {
		bo = 0
		goto o
	}
	sx = *(*float64)(unsafe.Add(a, uint32(a8)))
	sy = *(*float64)(unsafe.Add(a, uint32(aw)))
	bo = base.B2i32(base.I32_trunc_sat_f64_u(sx) == base.I32_trunc_sat_f64_u(sy))
	goto o
aS:
	f4 = float64(99808)
	goto aT
at:
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dk = base.I32_wrap_i64(fi)
	if dk&-129 != 67 {
		goto cf
	}
	if dj&-129 == 67 {
		oQ = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = oQ
		oR = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = oR
		oS = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(K))) = oS
		oT = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = oT
		iG = Fn2594(m, K+16, K)
		a = m.M
		bp = iG
		goto j
	}
cf:
	if dk != dj {
		bp = 0
		goto j
	}
	sB = *(*float64)(unsafe.Add(a, uint32(a9)))
	sC = *(*float64)(unsafe.Add(a, uint32(ax)))
	bp = base.B2i32(base.I32_trunc_sat_f64_u(sB) == base.I32_trunc_sat_f64_u(sC))
	goto j
au:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	if 1 < uint64(fr+-1) {
		goto cg
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	gf = float64(0)
	if base.F64_gt(ge, gf)|base.F64_lt(ge, gf) == 1 {
		goto V
	}
C:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = cc
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = pO
	if 1 < uint64(cc+-1) {
		goto ch
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	gi = float64(0)
	if base.F64_gt(gh, gi)|base.F64_lt(gh, gi) == 1 {
		goto W
	}
D:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = cd
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = p0
	if 1 < uint64(cd+-1) {
		goto ci
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	gl = float64(0)
	if base.F64_gt(gk, gl)|base.F64_lt(gk, gl) == 1 {
		goto X
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = p8
	Fn2612(m, b+3952, b+1768, 90656, 1259576)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = fy
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = p9
	if fy != 1 {
		goto cj
	}
	dv = b + 5456
ck:
	aK = *(*float64)(unsafe.Add(a, uint32(dv)))
	if base.F64_lt(base.F64_abs(aK), float64(9.223372036854776e+18)) == 0 {
		goto cl
	}
	dw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
	r = i
cm:
	if dw&2 == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qj
	Fn868(m, b+5440, l1, b+1736, b+1720, b+1704, b+1688)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	aD = f
	aE = h
	aF = r
	aG = g
	goto n
M:
	fk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = fk
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fl
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = oX
	ba = b + 1416
	ay = b + 1400
	iI = m.G0
	L = iI - 32
	m.G0 = L
	fm = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if fm != 1 {
		goto co
	}
	oY = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	sD = *(*float64)(unsafe.Add(a, uint32(ba)))
	sE = *(*float64)(unsafe.Add(a, uint32(ay)))
	bq = base.B2i32(oY == 1) & base.F64_eq(sD, sE)
F:
	m.G0 = L + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 2
	if bq != 0 {
		goto cp
	}
	f7 = float64(1)
cq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = f7
	goto k
av:
	if fj == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oV
	iH = Fn2487(m, b+1432)
	a = m.M
	if iH == 0 {
		goto k
	}
	goto M
co:
	dl = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dm = base.I32_wrap_i64(fm)
	if dm&-129 != 67 {
		goto cr
	}
	if dl&-129 == 67 {
		oZ = *(*int64)(unsafe.Add(a, uint32(ba)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = oZ
		o0 = *(*int64)(unsafe.Add(a, uint32(ba)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = o0
		o1 = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(L))) = o1
		o2 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = o2
		iJ = Fn2594(m, L+16, L)
		a = m.M
		bq = iJ
		goto F
	}
cr:
	if dm != dl {
		bq = 0
		goto F
	}
	sF = *(*float64)(unsafe.Add(a, uint32(ba)))
	sG = *(*float64)(unsafe.Add(a, uint32(ay)))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(sF) == base.I32_trunc_sat_f64_u(sG))
	goto F
cp:
	f7 = float64(0)
	goto cq
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o7
	Fn2612(m, b+5472, b+1368, 87936, 1257272)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	fn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = fn
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fo
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o9
	bb = b + 1352
	az = b + 1336
	iM = m.G0
	N = iM - 32
	m.G0 = N
	fp = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if fp != 1 {
		goto cs
	}
	pa = *(*int64)(unsafe.Add(a, uint32(az)+8))
	sH = *(*float64)(unsafe.Add(a, uint32(bb)))
	sI = *(*float64)(unsafe.Add(a, uint32(az)))
	br = base.B2i32(pa == 1) & base.F64_eq(sH, sI)
G:
	m.G0 = N + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = base.F64_convert_i32_s(br)
	goto l
aw:
	if ca == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o5
	iK = Fn2487(m, b+1384)
	a = m.M
	if iK == 0 {
		goto l
	}
	goto N
cs:
	dn = *(*int32)(unsafe.Add(a, uint32(az)+8))
	do = base.I32_wrap_i64(fp)
	if do&-129 != 67 {
		goto ct
	}
	if dn&-129 == 67 {
		pb = *(*int64)(unsafe.Add(a, uint32(bb)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = pb
		pc = *(*int64)(unsafe.Add(a, uint32(bb)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = pc
		pd = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(N))) = pd
		pe = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = pe
		iN = Fn2594(m, N+16, N)
		a = m.M
		br = iN
		goto G
	}
ct:
	if do != dn {
		br = 0
		goto G
	}
	sJ = *(*float64)(unsafe.Add(a, uint32(bb)))
	sK = *(*float64)(unsafe.Add(a, uint32(az)))
	br = base.B2i32(base.I32_trunc_sat_f64_u(sJ) == base.I32_trunc_sat_f64_u(sK))
	goto G
O:
	if aP != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	iP = *(*int32)(unsafe.Add(a, _consts[656]))
	iQ = Fn2579(m, iP+587, l1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
cu:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pl
	Fn858(m, b+5472, b+1304, l1, b+1288, b+1272, b+1256)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto m
ax:
	if cb == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ph
	iO = Fn2487(m, b+1320)
	a = m.M
	if iO == 0 {
		goto m
	}
	goto O
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pq
	Fn1001(m, b+4064, b+1224)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	dp = b + 4064
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		bH = 0
		goto cv
	}
	gc = float64(4.294967296e+09)
	ci = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), gc)), aJ)
	if base.F64_lt(ci, float64(0)) != 0 {
		goto cw
	}
	gd = ci
cx:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gd))
cv:
	dq = bH
	aA = bH
	goto aB
cw:
	gd = base.F64_add(ci, gc)
	goto cx
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	iW = *(*int32)(unsafe.Add(a, _consts[656]))
	iX = Fn2579(m, iW+619, l1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = V
	pB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pE
	Fn870(m, b+5440, b+1144, l1, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	aD = f
	aE = h
	aF = i
	aG = aA
	goto n
V:
	fs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fs
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ft
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pI
	bc = b + 1944
	aB = b + 1928
	i1 = m.G0
	O = i1 - 32
	m.G0 = O
	fu = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if fu != 1 {
		goto cy
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	sL = *(*float64)(unsafe.Add(a, uint32(bc)))
	sM = *(*float64)(unsafe.Add(a, uint32(aB)))
	bs = base.B2i32(pJ == 1) & base.F64_eq(sL, sM)
H:
	m.G0 = O + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = 2
	if bs != 0 {
		goto cz
	}
	gg = float64(1)
cA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = gg
	goto C
cg:
	if fr == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pG
	i0 = Fn2487(m, b+1960)
	a = m.M
	if i0 == 0 {
		goto C
	}
	goto V
cy:
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ds = base.I32_wrap_i64(fu)
	if ds&-129 != 67 {
		goto cB
	}
	if dr&-129 == 67 {
		pK = *(*int64)(unsafe.Add(a, uint32(bc)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = pK
		pL = *(*int64)(unsafe.Add(a, uint32(bc)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = pL
		pM = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(O))) = pM
		pN = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = pN
		i2 = Fn2594(m, O+16, O)
		a = m.M
		bs = i2
		goto H
	}
cB:
	if ds != dr {
		bs = 0
		goto H
	}
	sN = *(*float64)(unsafe.Add(a, uint32(bc)))
	sO = *(*float64)(unsafe.Add(a, uint32(aB)))
	bs = base.B2i32(base.I32_trunc_sat_f64_u(sN) == base.I32_trunc_sat_f64_u(sO))
	goto H
cz:
	gg = float64(0)
	goto cA
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pS
	Fn2612(m, b+5472, b+1896, 87936, 1259504)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	fv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fv
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fw
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pU
	bd = b + 1880
	aC = b + 1864
	i5 = m.G0
	P = i5 - 32
	m.G0 = P
	fx = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if fx != 1 {
		goto cC
	}
	pV = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	sP = *(*float64)(unsafe.Add(a, uint32(bd)))
	sQ = *(*float64)(unsafe.Add(a, uint32(aC)))
	bt = base.B2i32(pV == 1) & base.F64_eq(sP, sQ)
I:
	m.G0 = P + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = 2
	if bt != 0 {
		goto cD
	}
	gj = float64(1)
cE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = gj
	goto D
ch:
	if cc == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pQ
	i3 = Fn2487(m, b+1912)
	a = m.M
	if i3 == 0 {
		goto D
	}
	goto W
cC:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	du = base.I32_wrap_i64(fx)
	if du&-129 != 67 {
		goto cF
	}
	if dt&-129 == 67 {
		pW = *(*int64)(unsafe.Add(a, uint32(bd)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = pW
		pX = *(*int64)(unsafe.Add(a, uint32(bd)))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = pX
		pY = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(P))) = pY
		pZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = pZ
		i6 = Fn2594(m, P+16, P)
		a = m.M
		bt = i6
		goto I
	}
cF:
	if du != dt {
		bt = 0
		goto I
	}
	sR = *(*float64)(unsafe.Add(a, uint32(bd)))
	sS = *(*float64)(unsafe.Add(a, uint32(aC)))
	bt = base.B2i32(base.I32_trunc_sat_f64_u(sR) == base.I32_trunc_sat_f64_u(sS))
	goto I
cD:
	gj = float64(0)
	goto cE
X:
	if aP != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	i8 = *(*int32)(unsafe.Add(a, _consts[656]))
	i9 = Fn2579(m, i8+587, l1)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
cG:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = W
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = W
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = p6
	Fn858(m, b+5472, b+1832, l1, b+1816, b+1800, b+1784)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto E
ci:
	if cd == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p2
	i7 = Fn2487(m, b+1848)
	a = m.M
	if i7 == 0 {
		goto E
	}
	goto X
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qb
	Fn1001(m, b+3936, b+1752)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	dv = b + 3936
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		bI = 0
		goto cH
	}
	gm = float64(4.294967296e+09)
	cj = base.F64_copysign(base.F64_sub(aK, base.F64_mul(base.F64_trunc(base.F64_mul(aK, float64(2.3283064365386963e-10))), gm)), aK)
	if base.F64_lt(cj, float64(0)) != 0 {
		goto cI
	}
	gn = cj
cJ:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gn))
cH:
	dw = bI
	r = bI
	goto cm
cI:
	gn = base.F64_add(cj, gm)
	goto cJ
cn:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	if jf != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	Fn2501(m, 42, 67560)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto e
cK:
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fz
	fA = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fz
	Fn1139(m, b+5200, b+1672, b+1656, 1683317157)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	if qm != 1 {
		goto cL
	}
	dx = b + 5200
cM:
	aL = *(*float64)(unsafe.Add(a, uint32(dx)))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto cN
	}
	dy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
	Q = h
cO:
	fB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_s(dy | 2)
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fB
	Fn1531(m, b+3904, b+1624, 90656, b+1608, 1259648, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = qt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	qu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qx
	Fn2612(m, b+5344, b+1592, 88008, 1260512)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	if qy != 1 {
		goto cP
	}
	dz = b + 5344
cQ:
	aM = *(*float64)(unsafe.Add(a, uint32(dz)))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto cR
	}
	dA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
	bu = f
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 2
	if dA&10256 != 0 {
		goto cT
	}
	bx = float64(0)
cU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = bx
	gt = float64(0)
	if base.F64_gt(bx, gt)|base.F64_lt(bx, gt) != 0 {
		goto cV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	jm = *(*int32)(unsafe.Add(a, _consts[656]))
	jn = Fn2579(m, jm+618, l1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = X
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = qM
	Fn871(m, b+5440, b+1560, l1, b+1544, b+1528, b+1512, b+1496, b+1480, b+1464, b+1448)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	aD = bu
	aE = Q
	aF = r
	aG = g
	goto n
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qo
	Fn1001(m, b+3872, b+1640)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	dx = b + 3872
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		bJ = 0
		goto cW
	}
	gp = float64(4.294967296e+09)
	ck = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), gp)), aL)
	if base.F64_lt(ck, float64(0)) != 0 {
		goto cX
	}
	gq = ck
cY:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gq))
cW:
	dy = bJ
	Q = bJ
	goto cO
cX:
	gq = base.F64_add(ck, gp)
	goto cY
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qA
	Fn1001(m, b+3856, b+1576)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	dz = b + 3856
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		bK = 0
		goto cZ
	}
	gr = float64(4.294967296e+09)
	cl = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), gr)), aM)
	if base.F64_lt(cl, float64(0)) != 0 {
		goto c0
	}
	gs = cl
c1:
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gs))
cZ:
	dA = bK
	bu = bK
	goto cS
c0:
	gs = base.F64_add(cl, gr)
	goto c1
cT:
	bx = float64(1)
	goto cU
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		bL = 0
		goto c2
	}
	gu = float64(4.294967296e+09)
	cm = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), gu)), ag)
	if base.F64_lt(cm, float64(0)) != 0 {
		goto c3
	}
	gv = cm
c4:
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gv))
c2:
	dB = bL
	dC = bL
	goto aF
c3:
	gv = base.F64_add(cm, gu)
	goto c4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		bM = 0
		goto c5
	}
	gw = float64(4.294967296e+09)
	cn = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), gw)), ah)
	if base.F64_lt(cn, float64(0)) != 0 {
		goto c6
	}
	gx = cn
c7:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gx))
c5:
	dE = bM
	bN = bM
	goto ar
c6:
	gx = base.F64_add(cn, gw)
	goto c7
al:
	dG = int32(rp)
	m.G0 = b
	dH = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = b + 3516
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dJ == 0 {
		goto Y
	}
	if dI == 0 {
		goto Y
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if jz == dI {
		goto c8
	}
	bP = 0
c9:
	if bP != 0 {
		jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
		jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
		jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
		jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[583])))
		jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
		jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
		jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
		jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
		jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
		co = bP
		cp = dH
		c = jJ
		e = jK
		f = jI
		h = jH
		i = jG
		g = jF
		l = jE
		j = jD
		d = jC
		aN = jB
		aO = jA
		goto Z
	}
	Fn20(m, bO, dH)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	bP = dJ
	goto c9
}
